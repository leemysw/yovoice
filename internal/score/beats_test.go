package score

import (
	"math"
	"testing"
	"yovoice/internal/schema"
)

// rawNote 是模型给出的一个音：起止秒数。
type rawNote struct {
	track      int
	start, end float64
	pitch      int
}

// rawScore 按模型写 MIDI 的方式（固定 120 BPM、4/4）把秒数排成乐谱，和 FromTranscribedMIDI 的输出一样。
func rawScore(notes []rawNote) schema.Score {
	s := schema.Score{Tempo: 120, TimeSignature: []int{4, 4}, Tracks: []schema.ScoreTrack{
		{ID: "drums", Name: "Drums", Role: "drums", Drums: true},
		{ID: "bass", Name: "Bass", Role: "bass", Program: 33},
		{ID: "piano", Name: "Piano", Role: "piano"},
	}}
	for _, n := range notes {
		beats := n.start * 2
		bar := int(beats/4) + 1
		s.Tracks[n.track].Notes = append(s.Tracks[n.track].Notes, schema.ScoreNote{
			Bar: bar, Beat: beats - float64(bar-1)*4 + 1, Pitch: n.pitch, Length: (n.end - n.start) * 2, Velocity: 90,
		})
	}
	return s
}

// popSong 是一段 4/4 流行编配：底鼓在一、三拍，军鼓在二、四拍，八分音符踩镲，每小节换一个和弦，贝斯在每小节第一拍。
// beatAt 给出第 i 拍的秒数，可以是匀速的也可以渐快。
func popSong(bars int, beatAt func(i int) float64) []rawNote {
	chords := [][]int{{57, 60, 64}, {53, 57, 60}, {48, 52, 55}, {55, 59, 62}}
	roots := []int{45, 41, 36, 43}
	notes := []rawNote{}
	for bar := range bars {
		for beat := range 4 {
			i := bar*4 + beat
			t, next := beatAt(i), beatAt(i+1)
			if beat == 0 || beat == 2 {
				notes = append(notes, rawNote{0, t, t + 0.1, 36})
			} else {
				notes = append(notes, rawNote{0, t, t + 0.1, 38})
			}
			notes = append(notes, rawNote{0, t, t + 0.05, 42}, rawNote{0, (t + next) / 2, (t+next)/2 + 0.05, 42})
		}
		t, end := beatAt(bar*4), beatAt(bar*4+4)
		notes = append(notes, rawNote{1, t, beatAt(bar*4 + 2), roots[bar%4]})
		for _, p := range chords[bar%4] {
			notes = append(notes, rawNote{2, t, end - 0.05, p})
		}
	}
	return notes
}

// checkSync 检查重排后的每个音仍在原曲的同一时刻响起。
func checkSync(t *testing.T, raw, out schema.Score, tolerance float64) {
	t.Helper()
	before, after := timedNotes(raw), timedNotes(out)
	if len(before) != len(after) {
		t.Fatalf("音符数从 %d 变成 %d", len(before), len(after))
	}
	worst := 0.0
	for i := range before {
		worst = max(worst, math.Abs(before[i].start-after[i].start))
	}
	if worst > tolerance {
		t.Fatalf("重排后音符最多偏了 %.3f 秒", worst)
	}
}

func TestRebarSteadyPopWithPickup(t *testing.T) {
	// 100 BPM，第一拍在 0.37 秒（前面是一段空白或弱起）。
	raw := rawScore(popSong(24, func(i int) float64 { return 0.37 + float64(i)*0.6 }))
	out, grid, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{})
	if e != nil {
		t.Fatal(e)
	}
	if !grid.Steady || grid.Meter != 4 {
		t.Fatalf("应检测为匀速 4/4，得到 %+v", grid)
	}
	if math.Abs(out.Tempo-100) > 0.5 || out.TimeSignature[0] != 4 {
		t.Fatalf("速度应约为 100、拍号 4/4，得到 %g %v", out.Tempo, out.TimeSignature)
	}
	// 贝斯每小节一个音，都在第一拍。
	for _, n := range out.Tracks[1].Notes[1:] {
		if math.Abs(n.Beat-1) > 0.02 {
			t.Fatalf("贝斯应落在第一拍，第 %d 小节在 %g 拍", n.Bar, n.Beat)
		}
	}
	checkSync(t, raw, out, 0.01)
	if out.Key != "A minor" && out.Key != "C major" {
		t.Fatalf("调性应为 A minor 或 C major，得到 %q", out.Key)
	}
}

func TestRebarWaltz(t *testing.T) {
	// 3/4 圆舞曲：第一拍底鼓加低音，二、三拍是和弦与军鼓。
	notes := []rawNote{}
	beat := 60.0 / 150
	for bar := range 32 {
		t0 := 0.2 + float64(bar*3)*beat
		root := []int{43, 48, 50, 43}[bar%4]
		notes = append(notes, rawNote{0, t0, t0 + 0.1, 36}, rawNote{1, t0, t0 + beat, root})
		for k := 1; k < 3; k++ {
			at := t0 + float64(k)*beat
			notes = append(notes, rawNote{0, at, at + 0.05, 38})
			for _, p := range []int{root + 16, root + 19, root + 24} {
				notes = append(notes, rawNote{2, at, at + beat*0.8, p})
			}
		}
	}
	raw := rawScore(notes)
	out, grid, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{})
	if e != nil {
		t.Fatal(e)
	}
	if grid.Meter != 3 || out.TimeSignature[0] != 3 {
		t.Fatalf("应检测为 3/4，得到 %+v", grid)
	}
	if math.Abs(out.Tempo-150) > 0.5 {
		t.Fatalf("速度应约为 150，得到 %g", out.Tempo)
	}
	// 第一条小节线离开头太近时并进第 1 小节，第 1 小节里不是真实的拍子。
	for _, n := range out.Tracks[1].Notes[1:] {
		if math.Abs(n.Beat-1) > 0.02 {
			t.Fatalf("低音应落在第一拍，第 %d 小节在 %g 拍", n.Bar, n.Beat)
		}
	}
	checkSync(t, raw, out, 0.01)
}

func TestRebarFollowsTempoChanges(t *testing.T) {
	// 从 92 渐快到 112：小节速度跟着走，每个音仍和原曲同时响起。
	beats := []float64{0.5}
	for i := range 160 {
		bpm := 92 + 20*float64(i)/160
		beats = append(beats, beats[len(beats)-1]+60/bpm)
	}
	raw := rawScore(popSong(39, func(i int) float64 { return beats[i] }))
	out, grid, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{})
	if e != nil {
		t.Fatal(e)
	}
	if grid.Steady {
		t.Fatal("渐快的歌不应当作匀速")
	}
	if len(out.Sections) == 0 {
		t.Fatal("变速应写成段落速度")
	}
	checkSync(t, raw, out, 0.03)
	if first, last := out.BarTempo(3), out.BarTempo(37); first > 96 || last < 106 {
		t.Fatalf("小节速度应从约 93 升到约 110，得到 %g → %g", first, last)
	}
}

func TestRebarFixedTempo(t *testing.T) {
	// 渐快的歌选“一个固定速度”：整首一个速度，只有弱起小节可能单独写速度；仍记着检测到的是不匀速。
	beats := []float64{0.5}
	for i := range 160 {
		beats = append(beats, beats[len(beats)-1]+60/(92+20*float64(i)/160))
	}
	raw := rawScore(popSong(39, func(i int) float64 { return beats[i] }))
	out, grid, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{Fixed: true})
	if e != nil {
		t.Fatal(e)
	}
	if !grid.Steady || !grid.Rubato {
		t.Fatalf("应按匀速排、同时记着检测到不匀速，得到 %+v", grid)
	}
	for _, section := range out.Sections {
		if section.Start > 1 {
			t.Fatalf("固定速度不应再有变速段落，得到 %+v", out.Sections)
		}
	}
	if out.Tempo < 96 || out.Tempo > 108 {
		t.Fatalf("速度应在平均速度附近，得到 %g", out.Tempo)
	}
}

func TestRebarHintAndCorrections(t *testing.T) {
	// 每拍都有底鼓、八分音符踩镲：70 和 140 都说得通，按生成时的速度定。
	notes := []rawNote{}
	step := 60.0 / 140
	for i := range 128 {
		at := 0.1 + float64(i)*step
		notes = append(notes, rawNote{0, at, at + 0.05, 42})
		if i%2 == 0 {
			notes = append(notes, rawNote{0, at, at + 0.1, 36})
		}
		if i%8 == 0 {
			notes = append(notes, rawNote{1, at, at + step*4, 40})
		}
	}
	raw := rawScore(notes)
	for _, hint := range []float64{70, 140} {
		out, _, e := Rebar(raw, hint, schema.HeardBeats{}, schema.ScoreTiming{})
		if e != nil {
			t.Fatal(e)
		}
		if math.Abs(out.Tempo-hint) > 0.5 {
			t.Fatalf("给出速度 %g 时应检测为 %g，得到 %g", hint, hint, out.Tempo)
		}
	}
	base, _, _ := Rebar(raw, 70, schema.HeardBeats{}, schema.ScoreTiming{})
	doubled, _, _ := Rebar(raw, 70, schema.HeardBeats{}, schema.ScoreTiming{Scale: 2})
	if math.Abs(doubled.Tempo-2*base.Tempo) > 1 {
		t.Fatalf("加倍后速度应为 %g，得到 %g", 2*base.Tempo, doubled.Tempo)
	}
	fixed, _, e := Rebar(raw, 70, schema.HeardBeats{}, schema.ScoreTiming{Tempo: 72})
	if e != nil || math.Abs(fixed.Tempo-72) > 0.01 {
		t.Fatalf("指定速度 72，得到 %g（%v）", fixed.Tempo, e)
	}
	// 小节线往后挪一拍：原来在第一拍的低音变到上一小节的最后一拍。
	shifted, _, _ := Rebar(raw, 70, schema.HeardBeats{}, schema.ScoreTiming{Shift: 1})
	for _, n := range shifted.Tracks[1].Notes[1:] {
		if math.Abs(n.Beat-4) > 0.02 {
			t.Fatalf("挪动小节线后低音应在第四拍，得到第 %d 小节 %g 拍", n.Bar, n.Beat)
		}
	}
	checkSync(t, raw, shifted, 0.01)
}

func TestRebarQuantize(t *testing.T) {
	// 演奏有一点前后：拍点上下差约 10 毫秒。
	at := func(i int) float64 { return 0.25 + float64(i)*0.5 + 0.01*math.Sin(float64(i)*1.7) }
	raw := rawScore(popSong(16, at))
	free, _, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{})
	if e != nil {
		t.Fatal(e)
	}
	full, grid, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{Quantize: 4})
	if e != nil || grid.Grid != 4 {
		t.Fatalf("应对齐到十六分，得到 %d（%v）", grid.Grid, e)
	}
	half, _, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{Quantize: 4, Strength: 0.5})
	if e != nil {
		t.Fatal(e)
	}
	position := func(n schema.ScoreNote) float64 { return float64(n.Bar-1)*4 + n.Beat - 1 }
	for k, track := range full.Tracks {
		for i, n := range track.Notes {
			if n.Bar == 1 {
				continue
			}
			if q := n.Beat * 4; math.Abs(q-math.Round(q)) > 1e-6 {
				t.Fatalf("量化到十六分音符后第 %d 小节有音在 %g 拍", n.Bar, n.Beat)
			}
			// 力度一半：落在原样位置和网格的正中间。
			middle := (position(free.Tracks[k].Notes[i]) + position(n)) / 2
			if got := position(half.Tracks[k].Notes[i]); math.Abs(got-middle) > 0.003 {
				t.Fatalf("力度 50%% 应挪一半：%g 与 %g 之间应为 %g，得到 %g", position(free.Tracks[k].Notes[i]), position(n), middle, got)
			}
		}
	}
}

func TestRebarAutoGrid(t *testing.T) {
	// 鼓和和弦落在拍上，踩镲是八分：应选每拍两等分。
	straight := rawScore(popSong(16, func(i int) float64 { return 0.25 + float64(i)*0.5 + 0.008*math.Sin(float64(i)) }))
	out, grid, e := Rebar(straight, 0, schema.HeardBeats{}, schema.ScoreTiming{Quantize: schema.QuantizeAuto})
	if e != nil || grid.Grid != 2 {
		t.Fatalf("八分节奏应选 2 等分，得到 %d（%v）", grid.Grid, e)
	}
	for _, n := range out.Tracks[0].Notes {
		if q := n.Beat * 2; n.Bar > 1 && math.Abs(q-math.Round(q)) > 1e-6 {
			t.Fatalf("第 %d 小节有鼓在 %g 拍", n.Bar, n.Beat)
		}
	}
	// 踩镲换成三连音：应选每拍三等分。
	notes := []rawNote{}
	for i := range 64 {
		beat := 0.25 + float64(i)*0.5
		notes = append(notes, rawNote{0, beat, beat + 0.1, 36})
		for k := range 3 {
			at := beat + float64(k)*0.5/3
			notes = append(notes, rawNote{0, at, at + 0.05, 42})
		}
		if i%4 == 0 {
			notes = append(notes, rawNote{1, beat, beat + 1, 40})
		}
	}
	if _, grid, e = Rebar(rawScore(notes), 0, schema.HeardBeats{}, schema.ScoreTiming{Quantize: schema.QuantizeAuto}); e != nil || grid.Grid != 3 {
		t.Fatalf("三连音应选 3 等分，得到 %d（%v）", grid.Grid, e)
	}
}

func TestRebarFillGapsAndTrim(t *testing.T) {
	// 前面空了两小节；和弦在下一个和弦前 50 毫秒松开，贝斯只弹半小节。
	at := func(i int) float64 { return 0.37 + float64(i+8)*0.6 }
	raw := rawScore(popSong(12, at))
	out, grid, e := Rebar(raw, 0, schema.HeardBeats{}, schema.ScoreTiming{FillGaps: 0.25, TrimLeading: true})
	if e != nil {
		t.Fatal(e)
	}
	piano := out.Tracks[2].Notes
	for _, n := range piano[:len(piano)-3] {
		if math.Abs(n.Length-4) > 0.01 {
			t.Fatalf("短休止应并进和弦，第 %d 小节和弦长 %g 拍", n.Bar, n.Length)
		}
	}
	for _, n := range out.Tracks[1].Notes {
		if math.Abs(n.Length-2) > 0.01 {
			t.Fatalf("两拍的休止不应补齐，贝斯长 %g 拍", n.Length)
		}
	}
	if first := out.Tracks[1].Notes[0]; first.Bar != 1 || math.Abs(first.Beat-1) > 0.01 {
		t.Fatalf("去掉开头空小节后第一个音应在第 1 小节第一拍，得到第 %d 小节 %g 拍", first.Bar, first.Beat)
	}
	if math.Abs(grid.Offset-at(0)) > 0.02 {
		t.Fatalf("乐谱起点应对应原曲 %.2f 秒，得到 %.2f", at(0), grid.Offset)
	}
}

func TestDetectKey(t *testing.T) {
	// D 大调音阶，主三和弦的音更长。
	notes := []rawNote{}
	at := 0.0
	for range 4 {
		for _, p := range []int{62, 64, 66, 67, 69, 71, 73, 74} {
			length := 0.25
			if p == 62 || p == 66 || p == 69 || p == 74 {
				length = 0.75
			}
			notes = append(notes, rawNote{2, at, at + length, p})
			at += length
		}
	}
	if key := DetectKey(rawScore(notes)); key != "D major" {
		t.Fatalf("应为 D major，得到 %q", key)
	}
}

// 有听出的拍点时以它为准：拍号和小节线取自第一拍，漏掉的拍补上；用户指定拍号仍有效。
func TestRebarHeardBeats(t *testing.T) {
	// 100 BPM 的三拍子，从 0.3 秒起；音符每拍一个、力度相同，单靠音符分不出小节线。
	const step = 0.6
	var notes []rawNote
	var heard schema.HeardBeats
	for i := range 48 {
		at := 0.3 + float64(i)*step
		notes = append(notes, rawNote{track: 2, start: at, end: at + 0.5, pitch: 60})
		if i != 10 {
			heard.Beats = append(heard.Beats, at)
		}
		if i%3 == 2 {
			heard.Downbeats = append(heard.Downbeats, at)
		}
	}
	out, grid, e := Rebar(rawScore(notes), 0, heard, schema.ScoreTiming{})
	if e != nil {
		t.Fatal(e)
	}
	if out.TimeSignature[0] != 3 || !grid.Steady || math.Abs(out.Tempo-100) > 0.5 {
		t.Fatalf("拍号 %v、速度 %v、匀速 %v", out.TimeSignature, out.Tempo, grid.Steady)
	}
	if bar := grid.Beats[grid.Phase]; math.Abs(math.Mod(bar-0.3-2*step+30*step, 3*step)) > 0.03 && math.Abs(math.Mod(bar-0.3-2*step+30*step, 3*step)-3*step) > 0.03 {
		t.Fatalf("小节线落在 %.2f 秒", bar)
	}
	// 指定一半速度时，三拍小节不能按听出的第一拍数成别的拍号，回到按音符判断（拿不准为 4/4）。
	if out, _, e = Rebar(rawScore(notes), 0, heard, schema.ScoreTiming{Tempo: 50}); e != nil || out.TimeSignature[0] == 2 {
		t.Fatal(e, out.TimeSignature)
	}
	if out, _, e = Rebar(rawScore(notes), 0, heard, schema.ScoreTiming{Meter: 4}); e != nil || out.TimeSignature[0] != 4 {
		t.Fatal(e, out.TimeSignature)
	}
}
