package score

import (
	"slices"
	"strings"
	"testing"
)

// 人声移八度：人声每个音移 12 个半音，伴奏、和弦、调不变；中位音随之移动。
func TestShiftVocalABC(t *testing.T) {
	before, _ := ParseABC(sampleABC)
	middle, ok := before.VocalMiddle()
	if !ok || middle != 73 {
		t.Fatalf("中位音 = %d %v", middle, ok)
	}
	out, e := ShiftVocalABC(sampleABC, 1)
	if e != nil {
		t.Fatal(e)
	}
	after, e := ParseABC(out)
	if e != nil {
		t.Fatalf("%v\n%s", e, out)
	}
	for i, n := range before.Vocal().Notes {
		if after.Vocal().Notes[i] != (ABCNote{Start: n.Start, Length: n.Length, Pitch: n.Pitch + 12}) {
			t.Fatalf("第 %d 个人声音 %+v → %+v", i, n, after.Vocal().Notes[i])
		}
	}
	if !slices.Equal(after.Ins().Notes, before.Ins().Notes) || !slices.Equal(after.Vocal().Chords, before.Vocal().Chords) || after.Key != "D" {
		t.Fatalf("伴奏、和弦或调变了：\n%s", out)
	}
	back, e := ShiftVocalABC(out, -1)
	if e != nil || back != sampleABC {
		t.Fatalf("降回一个八度应还原：%v\n%s", e, back)
	}
	if _, e := ShiftVocalABC(sampleABC, 3); e == nil {
		t.Fatal("超过两个八度应拒绝")
	}
}

// 整首移调：所有音、和弦与调一起移，新调取升降号少的写法，六个升降号时用降号。
func TestTransposeABC(t *testing.T) {
	before, _ := ParseABC(sampleABC)
	out, e := TransposeABC(sampleABC, -2)
	if e != nil {
		t.Fatal(e)
	}
	after, e := ParseABC(out)
	if e != nil {
		t.Fatalf("%v\n%s", e, out)
	}
	if after.Key != "C" || !strings.Contains(out, "\nK:C\n") {
		t.Fatalf("D 降一个全音应为 C：\n%s", out)
	}
	for vi := range before.Voices {
		for i, n := range before.Voices[vi].Notes {
			if after.Voices[vi].Notes[i].Pitch != n.Pitch-2 || after.Voices[vi].Notes[i].Start != n.Start {
				t.Fatalf("声部 %d 第 %d 个音没有整体下移：\n%s", vi, i, out)
			}
		}
	}
	var chords []string
	for _, c := range after.Vocal().Chords {
		chords = append(chords, c.Name)
	}
	if strings.Join(chords, " ") != "C G C F F G C" {
		t.Fatalf("和弦 = %v", chords)
	}
	up, e := TransposeABC(sampleABC, 4)
	if e != nil {
		t.Fatal(e)
	}
	if s, _ := ParseABC(up); s.Key != "Gb" {
		t.Fatalf("D 升四个半音应写成 Gb 而不是 F#：\n%s", up)
	}
	minor := strings.Replace(sampleABC, "K:D", "K:Gm", 1)
	moved, e := TransposeABC(minor, 3)
	if e != nil {
		t.Fatal(e)
	}
	if s, _ := ParseABC(moved); s.Key != "Bbm" {
		t.Fatalf("Gm 升小三度应为 Bbm（不是 A#m）：\n%s", moved)
	}
}

// 换调选项：同调式的其他 11 个调，方向让人声中位音落在 C4–A#5。
func TestKeyOptions(t *testing.T) {
	s, _ := ParseABC(sampleABC) // D 大调，人声中位音 73（C#5）
	options := s.KeyOptions()
	if len(options) != 11 {
		t.Fatalf("应有 11 个调：%+v", options)
	}
	byName := map[string]int{}
	for _, o := range options {
		byName[o.Name] = o.Shift
		if registerDistance(73+o.Shift) != 0 {
			t.Fatalf("%s 移 %d 会让人声离开常用音区", o.Name, o.Shift)
		}
	}
	// 两个方向都在音区内时取移得少的：C 大调往下一个全音而不是往上十个，A 大调往下纯四度而不是往上纯五度。
	if byName["C major"] != -2 || byName["A major"] != -5 || byName["Eb major"] != 1 {
		t.Fatalf("方向不对：%+v", byName)
	}
	high, _ := ParseABC(strings.Replace(sampleABC, "\"D\"D8F8A8F8|\"G\"G8B8d16-|\"G\"d16\"A\"c16|\"D\"d32|", "\"D\"d8f8a8f8|\"G\"g8b8d'16-|\"G\"d'16\"A\"c'16|\"D\"d'32|", 1))
	for _, o := range high.KeyOptions() {
		if o.Name == "E major" && o.Shift != -10 {
			t.Fatalf("人声已偏高（中位音 C#6）时应往下移：%+v", o)
		}
	}
}
