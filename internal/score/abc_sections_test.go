package score

import (
	"slices"
	"strings"
	"testing"
)

const repeatedABC = `X:1
T:
M:4/4
L:1/8
Q:1/4=90
V: Vocal clef=treble name="Vocal Melody" snm="Vocal"
V: Ins clef=treble name="Ins Melody" snm="Inst."
K:C
% chorus
V: Vocal
"C"c2e2g4|"F"f2a2"G"g4|
V: Ins
Z2|
% verse
V: Vocal
"Am"A8|"Em"E8|
V: Ins
Z2|
% chorus 2
V: Vocal
"Am"c2e2g4|"Dm"f2a2g4|
V: Ins
Z2|
% verse
V: Vocal
"Am"A8|"Em"E8|"Am"A8|
V: Ins
Z3|
`

func chordNames(s *ABCScore, fromBar, toBar int) []string {
	bars := s.Vocal().Bars
	var out []string
	for _, c := range s.Vocal().Chords {
		if c.At >= bars[fromBar-1].Start && c.At < bars[toBar-1].Start+bars[toBar-1].Length {
			out = append(out, c.Name)
		}
	}
	return out
}

// 重复段落的和弦同步：同类段落以第一次出现为准，旋律不变；小节数不同的段落不动。
func TestSyncChordsABC(t *testing.T) {
	before, _ := ParseABC(repeatedABC)
	if !before.HasRepeats() {
		t.Fatal("chorus 与 chorus 2 应算重复段落")
	}
	out, changed, e := SyncChordsABC(repeatedABC, 0)
	if e != nil {
		t.Fatal(e)
	}
	after, e := ParseABC(out)
	if e != nil {
		t.Fatalf("%v\n%s", e, out)
	}
	if changed != 1 || !slices.Equal(chordNames(after, 5, 6), []string{"C", "F", "G"}) {
		t.Fatalf("第二段副歌应换成第一段的和弦（改了 %d 段）：\n%s", changed, out)
	}
	if !slices.Equal(after.Vocal().Notes, before.Vocal().Notes) || !slices.Equal(chordNames(after, 7, 9), chordNames(before, 7, 9)) {
		t.Fatalf("旋律或小节数不同的主歌变了：\n%s", out)
	}
	// 以第二段副歌为准时，第一段副歌跟着它改。
	out, _, e = SyncChordsABC(repeatedABC, 5)
	if after, _ = ParseABC(out); e != nil || !slices.Equal(chordNames(after, 1, 2), []string{"Am", "Dm"}) {
		t.Fatalf("以第 5 小节的段落为准：%v\n%s", e, out)
	}
	if again, changed, _ := SyncChordsABC(out, 5); changed != 0 || again != out {
		t.Fatal("已经一致时应原样返回")
	}
	if _, _, e := SyncChordsABC(repeatedABC, 2); e == nil {
		t.Fatal("第 2 小节不是段落开头，应报错")
	}
	// 后一段转了调：和弦按调差移过去。
	modulated := strings.Replace(repeatedABC, "% chorus 2\nV: Vocal\n\"Am\"c2e2g4|\"Dm\"f2a2g4|\nV: Ins", "% chorus 2\nV: Vocal\nK:D\n\"Am\"c2e2g4|\"Dm\"f2a2g4|\nV: Ins\nK:D", 1)
	out, _, e = SyncChordsABC(modulated, 0)
	if after, _ = ParseABC(out); e != nil || !slices.Equal(chordNames(after, 5, 6), []string{"D", "G", "A"}) {
		t.Fatalf("转调段落的和弦应移到新调：%v\n%s", e, out)
	}
}
