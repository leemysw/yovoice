package score

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// passageABC 是 YuE2 写的一段：副歌中间夹一小节 7/8，有跨组的连音线，第 6 小节沿用前面的和弦。
const passageABC = `X:1
T:
M:4/4
L:1/32
Q:1/4=74
V: Vocal clef=treble name="Vocal Melody" snm="Vocal"
V: Ins clef=treble name="Ins Melody" snm="Inst."
K:F
% verse
V: Vocal
"Bb"d4F4F4d4"F"c8z4A2c2|"Gm7"B4c4A6G2-"C"G2G6f4g4-|
V: Ins
Z|z24f2e2c2G2|
% chorus
V: Vocal
"Bbmaj7"g4d2d4a4g2"A#dim7"g4z4e4f4|"Am7"g4c2c4g4f2"Dm7"f8z4d2c2|"Gm7"d4f2f4a4g2"C"g6z2e2f2e2d2|z8c2A2c6A2c4z4f4-|
V: Ins
Z4|
V: Vocal
M:7/8
"C"f8c2c2a4b8a4|
V: Ins
M:7/8
Z|
V: Vocal
M:4/4
"C"a4f8f16z4|
V: Ins
M:4/4
z24z4g'4|
`

func passage(t *testing.T, text string, from, to int) *Passage {
	t.Helper()
	p, e := NextPassage(text, from, to)
	if e != nil {
		t.Fatal(e)
	}
	return p
}

func TestPassagePrompt(t *testing.T) {
	head, _, _ := strings.Cut(passageABC, "% verse")
	if p := passage(t, passageABC, 1, 2); p.Prompt != head+"% verse\nV: Vocal" || p.To != 2 {
		t.Fatal(p.Prompt, p.To)
	}
	// 段落开头：带上段落标记，连进副歌的 g 在边界收住；段落和拍号改变的地方先停下。
	if p := passage(t, passageABC, 3, 8); p.To != 6 || !strings.HasSuffix(p.Prompt, `G2G6f4g4|`+"\nV: Ins\nZ|z24f2e2c2G2|\n% chorus\nV: Vocal") {
		t.Fatal(p.Prompt, p.To)
	}
	if p := passage(t, passageABC, 1, 8); p.To != 2 {
		t.Fatal(p.To)
	}
	// 一组的中间：在那里另起一组并写明拍号，休止按剩下的小节数写。
	if p := passage(t, passageABC, 5, 5); p.To != 5 || !strings.HasSuffix(p.Prompt, `f8z4d2c2|`+"\nV: Ins\nZ2|\nV: Vocal\nM:4/4") {
		t.Fatal(p.Prompt, p.To)
	}
	// 换拍号的小节：M: 行留在提示里。
	if p := passage(t, passageABC, 7, 8); p.To != 7 || !strings.HasSuffix(p.Prompt, "z4f4|\nV: Ins\nZ4|\nV: Vocal\nM:7/8") {
		t.Fatal(p.Prompt, p.To)
	}
	for _, bars := range [][2]int{{0, 1}, {2, 1}, {8, 9}} {
		if _, e := NextPassage(passageABC, bars[0], bars[1]); e == nil {
			t.Fatal(bars, "超出小节数应报错")
		}
	}
}

// introABC 是带前奏的开头：前四小节没有人声，第五小节末尾人声弱起。
const introABC = `X:1
T:
M:4/4
L:1/32
Q:1/4=74
V: Vocal clef=treble name="Vocal Melody" snm="Vocal"
V: Ins clef=treble name="Ins Melody" snm="Inst."
K:F
% intro
V: Vocal
Z|"Bb"z16"A#dim7"z16|"Am7"z32|"Gm7"z32|
V: Ins
z12f'8g'8z4|a'8d'4a'4g'16|g'32|b32|
V: Vocal
"C7sus4"z24A4B4|
V: Ins
g32|
`

// 没有人声的地方只重写伴奏：人声的休止与和弦写在提示里照旧，模型接着写伴奏那一行。
func TestPassageWithoutVocal(t *testing.T) {
	p := passage(t, introABC, 1, 5)
	if p.To != 4 || !strings.HasSuffix(p.Prompt, "% intro\nV: Vocal\n"+`Z|"Bb"z16"A#dim7"z16|"Am7"z32|"Gm7"z32|`+"\nV: Ins") {
		t.Fatal(p.Prompt, p.To)
	}
	out, count, e := p.Graft("X:1\nz16c16|d32|e32|f32|\n% verse\nV: Vocal\n\"F\"c32|\nV: Ins\nZ|\n")
	if e != nil || count != 4 || out != strings.Replace(introABC, `z12f'8g'8z4|a'8d'4a'4g'16|g'32|b32|`, "z16c16|d32|e32|f32|", 1) {
		t.Fatal(count, e, out)
	}
	// 整段写成休止不算写好；从中间开始也只动伴奏。
	if _, count, _ = p.Graft("X:1\nZ4|\n"); count != 0 {
		t.Fatal(count)
	}
	p = passage(t, introABC, 3, 4)
	out, count, e = p.Graft("M:4/4\na32|g32|")
	if e != nil || count != 2 || !strings.Contains(out, `z12f'8g'8z4|a'8d'4a'4g'16|a32|g32|`) || !strings.Contains(out, `"Am7"z32|"Gm7"z32|`) {
		t.Fatal(count, e, out)
	}
	// 人声弱起的那一小节仍由模型写人声。
	if p = passage(t, introABC, 5, 5); !strings.HasSuffix(p.Prompt, "|\nV: Vocal") {
		t.Fatal(p.Prompt)
	}
}

func TestGraftPassage(t *testing.T) {
	// 模型先重复 X:1，写够之后还往下写；只取选中的两小节，其余小节的音与和弦不变。
	written := "X:1\n" + `"F"a4c4c2a4g2"C/E"g4z4e4f4|"Dm7"g4A4A2f6"Am7"e4z4e4c4-|"Bb"c4d4f2d'4c'2"Am7"c'6z2a4a4|` + "\nV: Ins\nZ3|\nV: Vocal\n"
	out, count, e := passage(t, passageABC, 3, 4).Graft(written)
	if e != nil || count != 2 {
		t.Fatal(count, e)
	}
	before, _ := ParseABC(passageABC)
	after, e := ParseABC(out)
	if e != nil {
		t.Fatal(e)
	}
	changes := CompareABC(before, after)
	// 第 2 小节末尾连进副歌的 g 在边界收住，所以它也算改动（只短了选区里的那部分）。
	if !slices.Equal(changes.Vocal, []int{2, 3, 4}) || changes.Ins != nil || !slices.Equal(changes.Chords, []int{3, 4}) || changes.Key || changes.Tempo {
		t.Fatalf("%+v\n%s", changes, out)
	}
	if !strings.Contains(out, `"F"a4c4c2a4g2"C/E"g4z4e4f4|"Dm7"g4A4A2f6"Am7"e4z4e4c4|"Gm7"d4`) || !strings.Contains(out, "% chorus\n") {
		t.Fatal(out)
	}

	// 后面一小节沿用选区里的和弦时，在边界补写；从选区连出来的音留下选区外的部分。
	out, count, e = passage(t, passageABC, 5, 5).Graft(`"Bb"d16"Am7"c16|` + "\nV: Ins\nZ|\n")
	if e != nil || count != 1 || !strings.Contains(out, `"Bb"d16"Am7"c16|"C"z8c2A2`) {
		t.Fatal(count, e, out)
	}
	out, count, e = passage(t, passageABC, 6, 6).Graft(`"Bb"d16"C"c16|` + "\nV: Ins\nZ|\n")
	if e != nil || count != 1 || !strings.Contains(out, "\"Bb\"d16\"C\"c16|\nV: Ins\nZ4|\nV: Vocal\nM:7/8\n\"C\"f8c2") {
		t.Fatal(count, e, out)
	}

	// 7/8 的那一小节：器乐行没写 M: 也照原谱补上。
	out, count, e = passage(t, passageABC, 7, 7).Graft(`"C"c8c4g8a8|` + "\nV: Ins\nZ|\n% outro\n")
	if e != nil || count != 1 || !strings.Contains(out, `"C"c8c4g8a8|`) {
		t.Fatal(count, e, out)
	}

	for name, c := range map[string]struct {
		text  string
		count int
	}{
		"第二小节时值不够，只取第一小节":   {`"F"c32|"F"c16|` + "\nV: Ins\nZ2|\n", 1},
		"写到下一个段落就停":         {`"F"c32|` + "\nV: Ins\nZ|\n% outro\nV: Vocal\n\"F\"d32|\nV: Ins\nZ|\n", 1},
		"换了调就停":             {"K:G\n" + `"F"c32|` + "\nV: Ins\nZ|\n", 0},
		"换了拍号就停":            {"M:3/4\n" + `"F"c24|` + "\nV: Ins\nZ|\n", 0},
		"器乐行被截断":            {`"F"c32|"F"c32|` + "\nV: Ins\nz16c'", 0},
		"从头重写整份谱":           {passageABC, 0},
		"什么都没写":             {"X:1\n", 0},
		"第一组之后接着写，仍只取到选区末尾": {`"F"c32|` + "\nV: Ins\nZ|\nV: Vocal\n" + `"F"d32|"F"e32|` + "\nV: Ins\nZ2|\n", 2},
	} {
		out, count, e := passage(t, passageABC, 3, 4).Graft(c.text)
		if e != nil || count != c.count || (count == 0) != (out == passageABC) {
			t.Errorf("%s：%d %v", name, count, e)
		}
	}
}

// 模型数错拍子的小节：差一拍以内时把最长的音补齐或缩短，弱起的短音仍贴着下一小节；差得更多的不收。伴奏行里的和弦记号去掉。
func TestPassageEvensBars(t *testing.T) {
	for _, c := range []struct {
		written, want string
		count         int
	}{
		{"z8f8g8z4|a4d4d4a2g8z2e2f2|g4c4c4g2f8d2e2f2|b4a2b4f'12z2f2g2|", "z12f8g8z4|a4d4d4a2g12z2e2f2|g4c4c4g2f12d2e2f2|b4a2b4f'16z2f2g2|", 4},
		{"a32|a4b24c16|Z2|", "", 1},
		{"a24|Z3|", "a32|Z3|", 4},
		{"a16|Z3|", "", 0},
		{`"Dbmaj7"a16b16|Z3|`, "a16b16|Z3|", 4},
		{"a32|a24b16|Z2|", "a32|a16b16|Z2|", 4},
	} {
		out, count, e := passage(t, introABC, 1, 4).Graft("X:1\n" + c.written + "\n")
		if e != nil || count != c.count {
			t.Fatal(c.written, count, e)
		}
		if line := strings.Split(strings.Split(out, "V: Ins\n")[1], "\n")[0]; count == 4 && line != c.want {
			t.Fatal(line)
		}
	}
}

// 纯音乐的谱：写的时候旋律放在人声行，嵌回去后仍全在器乐行，选区以外不变。
func TestInstrumentalPassage(t *testing.T) {
	text, _, e := InstrumentalABC(passageABC)
	if e != nil {
		t.Fatal(e)
	}
	p := passage(t, text, 4, 5)
	if !strings.HasSuffix(p.Prompt, `g4z4e4f4|`+"\nV: Ins\nZ|\nV: Vocal\nM:4/4") {
		t.Fatal(p.Prompt)
	}
	out, count, e := p.Graft("X:1\n\"F\"c16a16|\"G\"B32|\nV: Ins\nZ2|\n")
	if e != nil || count != 2 {
		t.Fatal(count, e)
	}
	before, _ := ParseABC(text)
	after, e := ParseABC(out)
	if e != nil || len(after.Vocal().Notes) != 0 {
		t.Fatal(e, out)
	}
	if c := CompareABC(before, after); len(c.Vocal) != 0 || !slices.Equal(c.Ins, []int{4, 5}) {
		t.Fatalf("%+v\n%s", c, out)
	}
}

// 没有和弦的谱（翻唱、哼唱）不写入和弦。
func TestGraftPassageWithoutChords(t *testing.T) {
	written := `"F"c16d16|` + "\nV: Ins\nZ|\n"
	plain, _ := StripABCChords(passageABC)
	out, count, e := passage(t, plain, 4, 4).Graft(written)
	s, _ := ParseABC(out)
	if e != nil || count != 1 || s.HasChords() || !strings.Contains(out, "c16d16|") {
		t.Fatal(count, e, out)
	}
}

// 组中间换调的小节单独重写时，行内 [K:] 改写成 K: 行，调保持不变。
func TestPassageInlineKey(t *testing.T) {
	text := strings.Replace(passageABC, `|"Gm7"d4f2f4a4`, `|[K:G]"G"d4f2f4a4`, 1)
	text = strings.Replace(text, "V: Ins\nZ4|\nV: Vocal\nM:7/8", "V: Ins\nZ2|\nV: Vocal\nM:7/8", 1)
	text = strings.Replace(text, "V: Ins\nZ2|\nV: Vocal\nM:7/8", "V: Ins\nZ|z32|[K:G]z32|Z|\nV: Vocal\nM:7/8", 1)
	if p := passage(t, text, 5, 5); !strings.HasSuffix(p.Prompt, "V: Vocal\nM:4/4\nK:G") {
		t.Fatal(p.Prompt)
	}
	out, count, e := passage(t, text, 5, 5).Graft(`"G"f16g16|` + "\nV: Ins\nZ|\n")
	s, _ := ParseABC(out)
	if e != nil || count != 1 || s == nil || s.Vocal().Notes == nil || !strings.Contains(out, `[K:G]"G"f16g16|`) {
		t.Fatal(count, e, out)
	}
}

// 中途换拍号的谱换成轨道后，音符的时间和谱面一致：7/8 那一小节之后不会多停半拍。
func TestScoreKeepsTimeAcrossMeters(t *testing.T) {
	s, e := ParseABC(passageABC)
	if e != nil {
		t.Fatal(e)
	}
	out := s.Score()
	notes, want := out.Tracks[0].Notes, s.VocalSeconds()
	for i, n := range notes {
		at := (float64((n.Bar-1)*4) + n.Beat - 1) * 60 / out.Tempo
		if math.Abs(at-want[i][0]) > 0.001 {
			t.Fatalf("第 %d 个音在 %.3f 秒，应在 %.3f 秒", i+1, at, want[i][0])
		}
	}
}
