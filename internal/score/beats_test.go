package score

import (
	"math"
	"math/rand"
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
	out, grid, e := Rebar(raw, 0, schema.ScoreTiming{})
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
	out, grid, e := Rebar(raw, 0, schema.ScoreTiming{})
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
	out, grid, e := Rebar(raw, 0, schema.ScoreTiming{})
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
		out, _, e := Rebar(raw, hint, schema.ScoreTiming{})
		if e != nil {
			t.Fatal(e)
		}
		if math.Abs(out.Tempo-hint) > 0.5 {
			t.Fatalf("给出速度 %g 时应检测为 %g，得到 %g", hint, hint, out.Tempo)
		}
	}
	base, _, _ := Rebar(raw, 70, schema.ScoreTiming{})
	doubled, _, _ := Rebar(raw, 70, schema.ScoreTiming{Scale: 2})
	if math.Abs(doubled.Tempo-2*base.Tempo) > 1 {
		t.Fatalf("加倍后速度应为 %g，得到 %g", 2*base.Tempo, doubled.Tempo)
	}
	fixed, _, e := Rebar(raw, 70, schema.ScoreTiming{Tempo: 72})
	if e != nil || math.Abs(fixed.Tempo-72) > 0.01 {
		t.Fatalf("指定速度 72，得到 %g（%v）", fixed.Tempo, e)
	}
	// 小节线往后挪一拍：原来在第一拍的低音变到上一小节的最后一拍。
	shifted, _, _ := Rebar(raw, 70, schema.ScoreTiming{Shift: 1})
	for _, n := range shifted.Tracks[1].Notes[1:] {
		if math.Abs(n.Beat-4) > 0.02 {
			t.Fatalf("挪动小节线后低音应在第四拍，得到第 %d 小节 %g 拍", n.Bar, n.Beat)
		}
	}
	checkSync(t, raw, shifted, 0.01)
}

func TestRebarQuantize(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	raw := rawScore(popSong(16, func(i int) float64 { return 0.25 + float64(i)*0.5 + (random.Float64()-0.5)*0.03 }))
	out, _, e := Rebar(raw, 0, schema.ScoreTiming{Quantize: 4})
	if e != nil {
		t.Fatal(e)
	}
	for _, track := range out.Tracks {
		for _, n := range track.Notes {
			if n.Bar == 1 {
				continue
			}
			if q := n.Beat * 4; math.Abs(q-math.Round(q)) > 1e-6 {
				t.Fatalf("量化到十六分音符后第 %d 小节有音在 %g 拍", n.Bar, n.Beat)
			}
		}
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
