package score

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"yovoice/internal/schema"
)

// 转为 MIDI 的模型只给出每个音的起止秒数，写进 MIDI 时用的是固定的 120 BPM，小节线和歌曲的拍子对不上。
// 这里从音符本身找出节拍：起音包络求速度，动态规划跟拍，用底鼓、贝斯起音和和声变化定小节线与拍号，
// 再按小节重排音符。每小节用自己的速度（段落变速），渲染出来的每个音仍落在原曲的同一时刻，
// 和原曲对照试听时严丝合缝。

// envelopeRate 是起音包络的帧率（每秒帧数）。
const envelopeRate = 100.0

// timedNote 是按秒计的一个音，track 是所在声部的下标。
type timedNote struct {
	track      int
	start, end float64
	pitch      int
	velocity   int
	drums      bool
	bass       bool
}

// timedNotes 按乐谱自己的速度（含段落变速）把音符换回秒数。
func timedNotes(s schema.Score) []timedNote {
	notes := []timedNote{}
	per := s.BeatsPerBar()
	for i, t := range s.Tracks {
		bass := t.Role == "bass"
		for _, n := range t.Notes {
			start := s.Seconds(n.Bar, n.Beat)
			position := float64(n.Bar-1)*per + n.Beat - 1 + n.Length
			bar := int(position/per) + 1
			end := s.Seconds(bar, position-float64(bar-1)*per+1)
			notes = append(notes, timedNote{track: i, start: start, end: max(end, start+0.01), pitch: n.Pitch, velocity: n.Velocity, drums: t.Drums, bass: bass || (!t.Drums && n.Pitch < 48)})
		}
	}
	sort.SliceStable(notes, func(a, b int) bool { return notes[a].start < notes[b].start })
	return notes
}

// onsetWeight 是一个音对起音包络的贡献：底鼓、军鼓最能说明拍子，贝斯次之，和弦里的每个音只算一点。
func onsetWeight(n timedNote) float64 {
	if n.drums {
		switch n.pitch {
		case 35, 36:
			return 1
		case 37, 38, 39, 40:
			return 0.8
		case 42, 44, 46:
			return 0.45
		}
		return 0.35
	}
	if n.bass {
		return 0.7
	}
	return 0.35
}

// envelope 把音符起点叠成每 10 毫秒一帧的起音强度，再用小高斯核抹平，长度覆盖到最后一个音结束。
func envelope(notes []timedNote) []float64 {
	end := 0.0
	for _, n := range notes {
		end = max(end, n.end)
	}
	frames := int(end*envelopeRate) + 2
	raw := make([]float64, frames)
	for _, n := range notes {
		raw[min(frames-1, int(math.Round(n.start*envelopeRate)))] += onsetWeight(n)
	}
	// 同一时刻的和弦音很多，压一下，免得一个大和弦盖过整段鼓点。
	for i, v := range raw {
		raw[i] = math.Sqrt(v)
	}
	env := make([]float64, frames)
	for i := range raw {
		if raw[i] == 0 {
			continue
		}
		for d := -4; d <= 4; d++ {
			if j := i + d; j >= 0 && j < frames {
				env[j] += raw[i] * math.Exp(-0.5*float64(d*d)/4)
			}
		}
	}
	return env
}

// estimatePeriod 用自相关找拍长（帧），乘上以 120 BPM（或歌曲给出的速度）为中心的先验，避免挑到半速、倍速。
func estimatePeriod(env []float64, hint float64) float64 {
	mean := 0.0
	for _, v := range env {
		mean += v
	}
	mean /= float64(len(env))
	centered := make([]float64, len(env))
	for i, v := range env {
		centered[i] = v - mean
	}
	low, high := int(math.Floor(envelopeRate*60/220)), int(math.Ceil(envelopeRate*60/45))
	// 先验宽 0.6 个八度：常见的 70–200 BPM 都不压，但八分音符踩镲不会把速度带到两倍。
	center, spread := 120.0, 0.6
	if hint >= 40 && hint <= 240 {
		center, spread = hint, 0.15
	}
	score := make([]float64, high+2)
	best, bestLag := math.Inf(-1), 0
	for lag := low; lag <= high+1 && lag < len(env); lag++ {
		sum := 0.0
		for i := lag; i < len(centered); i++ {
			sum += centered[i] * centered[i-lag]
		}
		score[lag] = sum / float64(len(centered)-lag)
		if lag > high {
			continue
		}
		bpm := 60 * envelopeRate / float64(lag)
		weighted := score[lag] * math.Exp(-0.5*math.Pow(math.Log2(bpm/center)/spread, 2))
		if weighted > best {
			best, bestLag = weighted, lag
		}
	}
	if bestLag == 0 {
		return envelopeRate * 60 / center
	}
	// 抛物线插值，拍长精确到帧以下。
	if bestLag > low && bestLag+1 < len(score) {
		a, b, c := score[bestLag-1], score[bestLag], score[bestLag+1]
		if d := a - 2*b + c; d < 0 {
			return float64(bestLag) + 0.5*(a-c)/d
		}
	}
	return float64(bestLag)
}

// trackBeats 用动态规划跟拍（Ellis 2007）：每一拍取起音强、且和上一拍间隔接近拍长的位置，返回拍点秒数。
func trackBeats(env []float64, period float64) []float64 {
	n := len(env)
	if n < 2 || period < 2 {
		return nil
	}
	std, mean := 0.0, 0.0
	for _, v := range env {
		mean += v
	}
	mean /= float64(n)
	for _, v := range env {
		std += (v - mean) * (v - mean)
	}
	std = math.Sqrt(std / float64(n))
	if std == 0 {
		return nil
	}
	local := make([]float64, n)
	span := int(math.Round(period))
	for i := range env {
		sum := 0.0
		for d := -span; d <= span; d++ {
			if j := i + d; j >= 0 && j < n {
				x := float64(d) * 32 / period
				sum += env[j] / std * math.Exp(-0.5*x*x)
			}
		}
		local[i] = sum
	}
	const tightness = 100.0
	cumulative, back := make([]float64, n), make([]int, n)
	for i := range local {
		back[i] = -1
		best := math.Inf(-1)
		for j := i - int(math.Round(2*period)); j <= i-int(math.Round(period/2)); j++ {
			if j < 0 {
				continue
			}
			v := cumulative[j] - tightness*math.Pow(math.Log(float64(i-j)/period), 2)
			if v > best {
				best, back[i] = v, j
			}
		}
		// 前面接不上好的拍子时从这里重新起拍，不背着罚分。
		cumulative[i] = local[i]
		if back[i] >= 0 && best > 0 {
			cumulative[i] += best
		} else {
			back[i] = -1
		}
	}
	// 最后一拍：最后一个起音附近一拍之内累计分最高的位置；再往后没有音，跟出来的拍子不可信。
	lastOnset := n - 1
	for lastOnset > 0 && env[lastOnset] < 0.1*std {
		lastOnset--
	}
	last := lastOnset
	for i := max(0, lastOnset-int(period)); i <= min(n-1, lastOnset+int(period/4)); i++ {
		if cumulative[i] > cumulative[last] {
			last = i
		}
	}
	beats := []float64{}
	for i := last; i >= 0; i = back[i] {
		beats = append(beats, float64(i)/envelopeRate)
	}
	slices.Reverse(beats)
	return beats
}

// regularize 判断拍点是否匀速：拟合直线后残差小于拍长的 5% 时换成直线上的等距拍点（AI 生成的歌和跟节拍器录的歌都这样），
// 否则保留跟出来的拍点，让小节线跟着演奏的快慢走。fixed 为真时不匀速也换成直线（一个平均速度），返回的匀速标记仍是检测结果。
func regularize(beats []float64, fixed bool) ([]float64, bool) {
	n := float64(len(beats))
	if len(beats) < 8 {
		return beats, true
	}
	sx, sy, sxx, sxy := 0.0, 0.0, 0.0, 0.0
	for i, b := range beats {
		x := float64(i)
		sx, sy, sxx, sxy = sx+x, sy+b, sxx+x*x, sxy+x*b
	}
	slope := (n*sxy - sx*sy) / (n*sxx - sx*sx)
	offset := (sy - slope*sx) / n
	residual := 0.0
	for i, b := range beats {
		d := b - (offset + slope*float64(i))
		residual += d * d
	}
	steady := math.Sqrt(residual/n) <= 0.05*slope
	if !steady && !fixed {
		return beats, false
	}
	out := make([]float64, len(beats))
	for i := range out {
		out[i] = offset + slope*float64(i)
	}
	return out, steady
}

// extend 用两头的拍长把拍点往前补到 0 秒之前、往后补过 end，小节线要覆盖每一个音。
func extend(beats []float64, end float64) []float64 {
	head, tail := beatStep(beats[:min(len(beats), 5)]), beatStep(beats[max(0, len(beats)-5):])
	for beats[0] > -head {
		beats = append([]float64{beats[0] - head}, beats...)
	}
	for beats[len(beats)-1] < end+tail {
		beats = append(beats, beats[len(beats)-1]+tail)
	}
	return beats
}

// beatStep 是一段拍点的中位拍长，只有一拍时按 120 BPM。
func beatStep(beats []float64) float64 {
	d := []float64{}
	for i := 1; i < len(beats); i++ {
		d = append(d, beats[i]-beats[i-1])
	}
	if len(d) == 0 {
		return 0.5
	}
	slices.Sort(d)
	return max(0.05, d[len(d)/2])
}

// downbeatEvidence 给每一拍打分：底鼓、贝斯起音和前后和声变化说明这里是小节的第一拍，军鼓多在二、四拍，扣分。
func downbeatEvidence(beats []float64, notes []timedNote) []float64 {
	n := len(beats)
	kick, snare, bass, change := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	chroma := make([][12]float64, n)
	near := func(t float64, i int) bool {
		window := 0.07
		if i+1 < n {
			window = min(window, (beats[i+1]-beats[i])/4)
		}
		return math.Abs(t-beats[i]) <= window
	}
	for _, note := range notes {
		i := sort.SearchFloat64s(beats, note.start)
		for _, k := range []int{i - 1, i} {
			if k < 0 || k >= n || !near(note.start, k) {
				continue
			}
			switch {
			case note.drums && (note.pitch == 35 || note.pitch == 36):
				kick[k]++
			case note.drums && note.pitch >= 37 && note.pitch <= 40:
				snare[k]++
			case !note.drums && note.bass:
				bass[k]++
			}
		}
		if note.drums {
			continue
		}
		// 和声：每拍里响着的音按时长计入音级。
		for k := max(0, sort.SearchFloat64s(beats, note.start)-1); k+1 < n && beats[k] < note.end; k++ {
			overlap := min(note.end, beats[k+1]) - max(note.start, beats[k])
			if overlap > 0 {
				chroma[k][note.pitch%12] += overlap
			}
		}
	}
	for k := 1; k < n; k++ {
		before, after := chroma[k-1], chroma[k]
		dot, a, b := 0.0, 0.0, 0.0
		for p := range 12 {
			dot, a, b = dot+before[p]*after[p], a+before[p]*before[p], b+after[p]*after[p]
		}
		switch {
		case a > 0 && b > 0:
			// 舍入误差不算变化，否则只有它一项时会被归一化放得很大。
			if c := 1 - dot/math.Sqrt(a*b); c > 1e-6 {
				change[k] = c
			}
		case b > 0:
			change[k] = 1 // 休止之后重新进来的和声
		}
	}
	normalize := func(values []float64) {
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		if sum < 1e-9 {
			return
		}
		for i := range values {
			values[i] /= sum / float64(len(values))
		}
	}
	for _, values := range [][]float64{kick, snare, bass, change} {
		normalize(values)
	}
	evidence := make([]float64, n)
	for k := range evidence {
		evidence[k] = kick[k] + bass[k]*0.7 + change[k] - snare[k]*0.6
	}
	return evidence
}

// phaseScore 返回按 meter 拍一小节时最像第一拍的相位，以及它比其他相位高出多少。
func phaseScore(evidence []float64, meter int) (int, float64) {
	sums, counts := make([]float64, meter), make([]float64, meter)
	for i, v := range evidence {
		sums[i%meter] += v
		counts[i%meter]++
	}
	best, total := 0, 0.0
	for p := range meter {
		if counts[p] > 0 {
			sums[p] /= counts[p]
		}
		total += sums[p]
		if sums[p] > sums[best] {
			best = p
		}
	}
	rest := (total - sums[best]) / float64(meter-1)
	return best, sums[best] - rest
}

// BeatGrid 是检测（并按用户修正）后的节拍：Beats 为拍点秒数，Phase 是第一条小节线所在的拍下标，
// Steady 表示按匀速排（检测到匀速，或用户要求固定速度、指定了速度），Rubato 表示检测到演奏忽快忽慢（与修正无关）；
// Grid 是重排时实际对齐到的每拍等分数（0 为不对齐），Offset 是去掉开头空小节后乐谱起点对应原曲的秒数，由 Rebar 填写。
type BeatGrid struct {
	Beats  []float64
	Meter  int
	Phase  int
	Steady bool
	Rubato bool
	Grid   int
	Offset float64
}

// MinHeardBeats 是采用听出的拍点所需的最少拍数，再少就按音符推算。
const MinHeardBeats = 8

// fillBeats 补上听漏的拍：两拍相隔明显超过中位拍长时，中间按拍长等分，后面才能按拍数排小节。
func fillBeats(beats []float64) []float64 {
	if len(beats) < 2 {
		return nil
	}
	step := beatStep(beats)
	out := []float64{beats[0]}
	for _, b := range beats[1:] {
		last := out[len(out)-1]
		if b-last < step*0.5 {
			continue
		}
		parts := max(1, math.Round((b-last)/step))
		for i := 1.0; i <= parts; i++ {
			out = append(out, last+(b-last)*i/parts)
		}
	}
	return out
}

// heardBars 用听出的小节第一拍定拍号与小节线：拍号取相邻两个第一拍之间最常见的拍数（meter 不为 0 时用指定的），
// 小节线取多数第一拍落在的位置。
func heardBars(beats, downbeats []float64, meter int) (int, int, bool) {
	index := make([]int, 0, len(downbeats))
	for _, d := range downbeats {
		i, _ := slices.BinarySearch(beats, d)
		if i == len(beats) || i > 0 && d-beats[i-1] < beats[i]-d {
			i--
		}
		index = append(index, i)
	}
	if len(index) < 2 {
		return 0, 0, false
	}
	if meter == 0 {
		votes := map[int]int{}
		for i := 1; i < len(index); i++ {
			if n := index[i] - index[i-1]; n >= 2 && n <= 7 {
				votes[n]++
				if votes[n] > votes[meter] {
					meter = n
				}
			}
		}
		if meter == 0 {
			return 0, 0, false
		}
	}
	votes, phase := make([]int, meter), 0
	for _, i := range index {
		if votes[i%meter]++; votes[i%meter] > votes[phase] {
			phase = i % meter
		}
	}
	return meter, phase, true
}

// DetectGrid 从乐谱里的音找出节拍网格。hint 是已知的歌曲速度（如生成时指定的 BPM），没有就给 0；
// heard 是节拍检测模型从音频里听出的拍点，拍子和小节线以它为准，没有时从音符推算；
// timing 里是用户的修正：速度翻倍或减半、指定速度、指定每小节拍数、把小节线前后挪几拍。
func DetectGrid(s schema.Score, hint float64, heard schema.HeardBeats, timing schema.ScoreTiming) (BeatGrid, bool) {
	notes := timedNotes(s)
	if len(notes) == 0 {
		return BeatGrid{}, false
	}
	end := 0.0
	for _, n := range notes {
		end = max(end, n.end)
	}
	tracked := fillBeats(heard.Beats)
	listened := len(tracked) >= MinHeardBeats
	period := 0.0
	if !listened {
		env := envelope(notes)
		period = estimatePeriod(env, hint)
		tracked = trackBeats(env, period)
	}
	steady, rubato := true, false
	if len(tracked) < 4 {
		// 音太少跟不出拍子：按估出的速度从第一个音开始等距排。
		tracked = []float64{notes[0].start, notes[0].start + period/envelopeRate}
	} else {
		tracked, steady = regularize(tracked, timing.Fixed)
		rubato, steady = !steady, steady || timing.Fixed
	}
	beats := extend(tracked, end)
	switch timing.Scale {
	case 2:
		doubled := make([]float64, 0, len(beats)*2)
		for i, b := range beats {
			doubled = append(doubled, b)
			if i+1 < len(beats) {
				doubled = append(doubled, (b+beats[i+1])/2)
			}
		}
		beats = extend(doubled, end)
	case 0.5:
		parity, _ := phaseScore(downbeatEvidence(beats, notes), 2)
		halved := []float64{}
		for i := parity; i < len(beats); i += 2 {
			halved = append(halved, beats[i])
		}
		beats = extend(halved, end)
	}
	meter := timing.Meter
	// 用户把拍子加倍、减半或改成别的速度后，听出的小节线不再对应拍数，回到按音符判断。
	follow := listened && timing.Scale == 0
	pick := func(beats []float64) int {
		if follow {
			if m, phase, ok := heardBars(beats, heard.Downbeats, timing.Meter); ok {
				meter = m
				return phase
			}
		}
		evidence := downbeatEvidence(beats, notes)
		if timing.Meter == 0 {
			four, fourScore := phaseScore(evidence, 4)
			three, threeScore := phaseScore(evidence, 3)
			// 拿不准时按 4/4：流行歌绝大多数是四拍，三拍要明显更像才换。
			if threeScore > fourScore*1.25 && threeScore > 0 {
				meter = 3
				return three
			}
			meter = 4
			return four
		}
		phase, _ := phaseScore(evidence, meter)
		return phase
	}
	phase := pick(beats)
	if timing.Tempo >= 30 && timing.Tempo <= 300 {
		// 指定速度：以检测到的第一条小节线为锚点，按这个速度等距排拍。
		anchor, step := beats[phase], 60/timing.Tempo
		for anchor-step > -step {
			anchor -= step
		}
		even := []float64{}
		for b := anchor; b < end+step; b += step {
			even = append(even, b)
		}
		follow = follow && math.Abs(step/beatStep(beats)-1) < 0.1
		beats, steady = extend(even, end), true
		phase = pick(beats)
	}
	phase = ((phase+timing.Shift)%meter + meter) % meter
	return BeatGrid{Beats: beats, Meter: meter, Phase: phase, Steady: steady, Rubato: rubato}, true
}

// barSpans 把网格切成小节：第 1 小节从 0 秒开始到第一条小节线（弱起），太短时并进下一小节；返回每条小节线的秒数。
func (g BeatGrid) barSpans(end float64) []float64 {
	// 拍点不够时按最后的拍长往后推，保证小节线越过最后一个音。
	last, step := len(g.Beats)-1, beatStep(g.Beats[max(0, len(g.Beats)-5):])
	at := func(i int) float64 {
		if i <= last {
			return g.Beats[i]
		}
		return g.Beats[last] + float64(i-last)*step
	}
	downbeats := []float64{}
	for i := g.Phase; len(downbeats) < 2 || downbeats[len(downbeats)-1] <= end; i += g.Meter {
		if at(i) > 0 {
			downbeats = append(downbeats, at(i))
		}
	}
	// 第 1 小节的速度不能超过 300：一小节至少 meter×0.2 秒。
	if len(downbeats) > 1 && downbeats[0] < float64(g.Meter)*0.2 {
		downbeats = downbeats[1:]
	}
	return append([]float64{0}, downbeats...)
}

// Retime 按网格重排乐谱：拍号改成 meter/4，每小节用让它和原曲等长的速度，变化处写成名为“♩=速度”的段落；
// 声部和音色设置不变。t 里的音符整理（对齐网格及力度、补齐短休止、去掉开头空小节）在这里做，
// 返回的网格带上实际对齐到的等分数和去掉的开头秒数。
func Retime(s schema.Score, g BeatGrid, t schema.ScoreTiming) (schema.Score, BeatGrid, error) {
	notes := timedNotes(s)
	end := 0.0
	for _, n := range notes {
		end = max(end, n.end)
	}
	bounds := g.barSpans(end)
	meter := float64(g.Meter)
	// 每小节的速度：误差扩散取整（匀速取到 0.01 BPM，跟着演奏走时取到 0.5 BPM，免得每小节一个段落），
	// 累计的乐谱时间始终贴着原曲。
	unit := 0.01
	if !g.Steady {
		unit = 0.5
	}
	tempos := make([]float64, len(bounds)-1)
	scoreTime := 0.0
	for i := range tempos {
		tempo := math.Round(meter*60/(bounds[i+1]-scoreTime)/unit) * unit
		if i == 0 {
			tempo = math.Round(meter*60/bounds[1]*100) / 100
		}
		tempo = min(300, max(30, tempo))
		tempos[i] = tempo
		scoreTime += meter * 60 / tempo
	}
	main := tempoMedian(tempos[min(1, len(tempos)-1):])
	if g.Steady {
		// 匀速时除弱起小节外统一用一个速度，段落只留第 1 小节。
		for i := 1; i < len(tempos); i++ {
			tempos[i] = main
		}
	}
	// 秒数换成乐谱里的位置（从 0 起的拍数）：落在哪一小节，就在那一小节里按时间线性换算。
	position := func(t float64) float64 {
		k := sort.SearchFloat64s(bounds, t) - 1
		k = min(max(k, 0), len(bounds)-2)
		return float64(k)*meter + (t-bounds[k])/(bounds[k+1]-bounds[k])*meter
	}
	placed := make([]placedNote, len(notes))
	for i, n := range notes {
		placed[i] = placedNote{timedNote: n, start: position(n.start), stop: position(n.end)}
	}
	g.Grid = t.Quantize
	if g.Grid == schema.QuantizeAuto {
		g.Grid = bestGrid(placed, meter, main)
	}
	quantize(placed, meter, g.Grid, t.Strength)
	drums := make([]bool, len(s.Tracks))
	for i, track := range s.Tracks {
		drums[i] = track.Drums
	}
	fillGaps(placed, drums, t.FillGaps)
	trimOverlaps(placed)
	g.Offset = 0
	if t.TrimLeading && len(placed) > 0 {
		first := placed[0].start
		for _, n := range placed {
			first = min(first, n.start)
		}
		// 整小节地去掉第一个音之前的空小节，至少留一小节。
		if drop := min(int((first+1e-6)/meter), len(tempos)-1); drop > 0 {
			for i := range placed {
				placed[i].start -= float64(drop) * meter
				placed[i].stop -= float64(drop) * meter
			}
			tempos, g.Offset = tempos[drop:], bounds[drop]
		}
	}

	out := schema.Score{Tempo: main, TimeSignature: []int{g.Meter, 4}, Key: s.Key}
	for i := 0; i < len(tempos); {
		j := i
		for j+1 < len(tempos) && tempos[j+1] == tempos[i] {
			j++
		}
		if tempos[i] != main {
			out.Sections = append(out.Sections, schema.ScoreSection{Name: fmt.Sprintf("♩=%s", formatTempo(tempos[i])), Start: i + 1, End: j + 1, Tempo: tempos[i]})
		}
		i = j + 1
	}
	for _, track := range s.Tracks {
		track.Notes = nil
		out.Tracks = append(out.Tracks, track)
	}
	for _, n := range placed {
		start := math.Round(n.start*1000) / 1000
		length := math.Round(max(0.001, n.stop-n.start)*1000) / 1000
		bar := int(start/meter) + 1
		beat := math.Round((start-float64(bar-1)*meter+1)*1000) / 1000
		if beat >= meter+1 {
			bar, beat = bar+1, 1
		}
		out.Tracks[n.track].Notes = append(out.Tracks[n.track].Notes, schema.ScoreNote{Bar: bar, Beat: beat, Pitch: n.pitch, Length: min(64, length), Velocity: n.velocity})
	}
	for i := range out.Tracks {
		slices.SortStableFunc(out.Tracks[i].Notes, func(a, b schema.ScoreNote) int {
			if a.Bar != b.Bar {
				return a.Bar - b.Bar
			}
			switch {
			case a.Beat < b.Beat:
				return -1
			case a.Beat > b.Beat:
				return 1
			}
			return a.Pitch - b.Pitch
		})
	}
	if e := schema.ValidateScore(&out); e != nil {
		return schema.Score{}, g, e
	}
	return out, g, nil
}

// placedNote 是排进小节后的一个音：start、stop 是从乐谱开头算的拍数。
type placedNote struct {
	timedNote
	start, stop float64
}

// gridChoices 是自动对齐时依次尝试的每拍等分数，简单的在前。
var gridChoices = []int{1, 2, 3, 4, 6, 8}

// bestGrid 找音符起点最贴合的网格（MuScriptor 的做法）：把每个起点在拍内的位置当成圆上的单位向量，
// 平均向量越长说明越整齐地落在这一等分上。差不多整齐时取简单的；格子比 ±40 毫秒还细、起点太少或哪种都不整齐时用十六分。
func bestGrid(notes []placedNote, meter, tempo float64) int {
	seen := map[float64]bool{}
	starts := []float64{}
	for _, n := range notes {
		// 弱起小节被压缩过，里面的拍不是真实的拍，不参与。
		if p := math.Round(n.start*1000) / 1000; p >= meter && !seen[p] {
			seen[p], starts = true, append(starts, p)
		}
	}
	if len(starts) < 24 {
		return 4
	}
	period := 60 / tempo
	scores := map[int]float64{}
	best := 0.0
	for _, grid := range gridChoices {
		if period/(2*float64(grid)) < 0.04 {
			continue
		}
		re, im := 0.0, 0.0
		for _, p := range starts {
			angle := 2 * math.Pi * p * float64(grid)
			re, im = re+math.Cos(angle), im+math.Sin(angle)
		}
		scores[grid] = math.Hypot(re, im) / float64(len(starts))
		best = max(best, scores[grid])
	}
	if best < 0.5 {
		return 4
	}
	for _, grid := range gridChoices {
		if score, ok := scores[grid]; ok && score >= best-0.02 {
			return grid
		}
	}
	return 4
}

// quantize 把起止挪向每拍 grid 等分的网格，strength 为挪动的比例（0 当作 1）；比一格还短的音补到一格，免得消失。
// 弱起小节被压缩过，里面的拍不是真实的拍，不对齐。
func quantize(notes []placedNote, meter float64, grid int, strength float64) {
	if grid <= 0 {
		return
	}
	if strength == 0 {
		strength = 1
	}
	step := 1 / float64(grid)
	snap := func(p float64) float64 { return math.Round(p/step) * step }
	for i, n := range notes {
		if n.start < meter {
			continue
		}
		start := snap(n.start)
		stop := max(snap(n.stop), start+step)
		notes[i].start += strength * (start - n.start)
		notes[i].stop += strength * (stop - n.stop)
	}
}

// fillGaps 把同一声部里离下一个起音不超过 gap 拍的音延长到那个起音，休止不再被记成零碎的空拍；鼓没有时值，不动。
func fillGaps(notes []placedNote, drums []bool, gap float64) {
	if gap <= 0 {
		return
	}
	onsets := map[int][]float64{}
	for _, n := range notes {
		onsets[n.track] = append(onsets[n.track], n.start)
	}
	for _, list := range onsets {
		slices.Sort(list)
	}
	for i, n := range notes {
		if drums[n.track] {
			continue
		}
		list := onsets[n.track]
		k, _ := slices.BinarySearch(list, n.start+1e-6)
		for k < len(list) && list[k] <= n.start+1e-6 {
			k++
		}
		if k < len(list) && list[k]-n.stop > 0 && list[k]-n.stop <= gap+1e-6 {
			notes[i].stop = list[k]
		}
	}
}

// trimOverlaps 在同一声部同一音高上，前一个音延续到后一个音开始时截断，对齐或延长后不会叠成一个长音。
func trimOverlaps(notes []placedNote) {
	slices.SortStableFunc(notes, func(a, b placedNote) int {
		switch {
		case a.start < b.start:
			return -1
		case a.start > b.start:
			return 1
		}
		return 0
	})
	last := map[[2]int]int{}
	for i, n := range notes {
		key := [2]int{n.track, n.pitch}
		if j, ok := last[key]; ok && notes[j].stop > n.start {
			notes[j].stop = max(n.start, notes[j].start+0.001)
		}
		last[key] = i
	}
}

func tempoMedian(values []float64) float64 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	return sorted[len(sorted)/2]
}

func formatTempo(tempo float64) string {
	if tempo == math.Trunc(tempo) {
		return fmt.Sprintf("%d", int(tempo))
	}
	return fmt.Sprintf("%g", math.Round(tempo*10)/10)
}

// keyProfiles 是 Krumhansl–Kessler 大小调音级权重。
var keyProfiles = [2][12]float64{
	{6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88},
	{6.33, 2.68, 3.52, 5.38, 2.60, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17},
}

var keyNames = [12]string{"C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"}

// DetectKey 按音高（鼓除外）的时长分布和大小调模板求相关，返回如“A minor”的调名；音太少时返回空串。
func DetectKey(s schema.Score) string {
	var histogram [12]float64
	total := 0.0
	for _, n := range timedNotes(s) {
		if n.drums {
			continue
		}
		histogram[n.pitch%12] += n.end - n.start
		total += n.end - n.start
	}
	if total < 5 {
		return ""
	}
	correlate := func(profile [12]float64, root int) float64 {
		mx, my := 0.0, 0.0
		for i := range 12 {
			mx += histogram[(i+root)%12]
			my += profile[i]
		}
		mx, my = mx/12, my/12
		sxy, sxx, syy := 0.0, 0.0, 0.0
		for i := range 12 {
			x, y := histogram[(i+root)%12]-mx, profile[i]-my
			sxy, sxx, syy = sxy+x*y, sxx+x*x, syy+y*y
		}
		return sxy / math.Sqrt(sxx*syy)
	}
	best, name := math.Inf(-1), ""
	for mode, profile := range keyProfiles {
		for root := range 12 {
			if r := correlate(profile, root); r > best {
				best, name = r, keyNames[root]+[]string{" major", " minor"}[mode]
			}
		}
	}
	return name
}

// Rebar 是转为 MIDI 之后的整套整理：检测节拍（按 timing 修正）、重排小节、整理音符，再标上调性。
// raw 是模型原样给出的乐谱（固定速度、没有小节信息）；音符太少找不出拍子时原样返回。
func Rebar(raw schema.Score, hint float64, heard schema.HeardBeats, timing schema.ScoreTiming) (schema.Score, BeatGrid, error) {
	grid, ok := DetectGrid(raw, hint, heard, timing)
	if !ok {
		return raw, BeatGrid{}, nil
	}
	out, grid, e := Retime(raw, grid, timing)
	if e != nil && timing.Scale == 0 && timing.Tempo == 0 {
		// 很快的歌按拍数会超出小节上限：按半速再排一次。
		timing.Scale = 0.5
		if halved, ok := DetectGrid(raw, hint, heard, timing); ok {
			if retimed, halved, err := Retime(raw, halved, timing); err == nil {
				out, grid, e = retimed, halved, nil
			}
		}
	}
	if e != nil {
		return schema.Score{}, grid, e
	}
	if out.Key == "" {
		out.Key = DetectKey(raw)
	}
	return out, grid, nil
}
