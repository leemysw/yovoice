package score

import (
	"bytes"
	"strings"
	"testing"
	"yovoice/internal/schema"
	"yovoice/internal/testkit"
)

func TestParseKey(t *testing.T) {
	for text, want := range map[string]string{
		"D minor": "Dm", "D 小调": "Dm", "D 小調": "Dm", "D小调": "Dm", "Dm": "Dm", "d min": "Dm",
		"Eb major": "Eb", "E♭ major": "Eb", "E flat major": "Eb", "E-flat major": "Eb", "降E大调": "Eb", "降 E 大调": "Eb", "Eb": "Eb",
		"F# minor": "F#m", "升F小调": "F#m", "F#m": "F#m", "Bbm": "Bbm", "b minor": "Bm", "bb minor": "Bbm", "CM": "C", "C# major": "C#",
		// 没有对应调号的写法换成同音的调。
		"G# major": "Ab", "Db minor": "C#m",
	} {
		if key, ok := parseKey(text); !ok || key != want {
			t.Errorf("%q = %q, %v; want %q", text, key, ok, want)
		}
	}
	// 德语的 B-Dur 是降 B 大调：认不出的写法不猜，免得写错调号。
	for _, text := range []string{"", "D dorian", "B-Dur", "h-Moll", "H minor", "re menor", "D minor, ends in F", "升Eb大调"} {
		if key, ok := parseKey(text); ok {
			t.Errorf("%q 不应认出：%q", text, key)
		}
	}
}

// 调性经 MIDI 的调号来回不丢；认不出的调性不写调号。
func TestMIDIKeySignature(t *testing.T) {
	for text, want := range map[string]string{"Eb major": "Eb major", "升F小调": "F# minor", "Cb major": "Cb major", "C# major": "C# major", "D dorian": ""} {
		s := sample()
		s.Key = text
		data, err := MIDI(s)
		testkit.Must(t, err)
		if written := bytes.Contains(data, []byte{0xFF, 0x59, 2}); written != (want != "") {
			t.Errorf("%q 写了调号：%v", text, written)
		}
		back, err := FromMIDI(data)
		testkit.Must(t, err)
		if back.Key != want {
			t.Errorf("%q 导回后是 %q，应为 %q", text, back.Key, want)
		}
	}
}

// 文件里默认写的 C 大调只在音符也听着没有升降号时采信。
func TestMIDIDefaultKeySignature(t *testing.T) {
	scale := func(key string, tonic int) schema.Score {
		s := schema.Score{Tempo: 120, TimeSignature: []int{4, 4}, Key: "C major", Tracks: []schema.ScoreTrack{{ID: "p", Name: "Piano"}}}
		for bar := 1; bar <= 8; bar++ {
			for i, step := range []int{0, 4, 7, 5, 11, 2, 9, 0} {
				s.Tracks[0].Notes = append(s.Tracks[0].Notes, schema.ScoreNote{Bar: bar, Beat: 1 + float64(i)/2, Pitch: tonic + step, Length: []float64{1, .5}[i%2], Velocity: 80})
			}
		}
		if heard := DetectKey(s); heard != key {
			t.Fatalf("测试音符应听成 %s，得到 %s", key, heard)
		}
		return s
	}
	for want, s := range map[string]schema.Score{"C major": scale("C major", 60), "": scale("Eb major", 63)} {
		data, err := MIDI(s)
		testkit.Must(t, err)
		if back, err := FromMIDI(data); err != nil || back.Key != want {
			t.Errorf("得到 %q，应为 %q（%v）", back.Key, want, err)
		}
	}
}

func TestPitchName(t *testing.T) {
	for key, want := range map[string]string{
		"C": "C4 A#4 B3", "Eb": "C4 Bb4 B3", "B": "C4 A#4 B3", "Fm": "C4 Bb4 B3",
		// 八度跟着写法走：Cb 大调的 B3 写作 Cb4，C# 大调的 C4 写作 B#3。
		"Cb": "C4 Bb4 Cb4", "C#": "B#3 A#4 B3",
	} {
		s := &ABCScore{Key: key}
		if got := strings.Join([]string{s.PitchName(60), s.PitchName(70), s.PitchName(59)}, " "); got != want {
			t.Errorf("%s：%q，应为 %q", key, got, want)
		}
	}
}
