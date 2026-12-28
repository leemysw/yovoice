package score

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// fakeMuseScore 是一个假的 mscore：--version 报 version；导入时写出带钢琴（无弦）和贝斯（四弦）的工程；
// 导出时写一个字节；--score-parts-pdf 把工程里有没有六线谱写进每个声部的“PDF”。silent 为真时什么都不写，退出码仍为 0。
func fakeMuseScore(t *testing.T, version string, silent bool) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("假的 MuseScore 是 shell 脚本")
	}
	project := `<?xml version="1.0" encoding="UTF-8"?>
<museScore version="4.40">
  <Score>
    <Part id="1">
      <Staff id="1">
        <StaffType group="pitched">
          <name>stdNormal</name>
        </StaffType>
      </Staff>
      <Instrument id="piano"><longName>Piano</longName></Instrument>
    </Part>
    <Part id="2">
      <Staff id="2">
        <StaffType group="pitched">
          <name>stdNormal</name>
        </StaffType>
      </Staff>
      <Instrument id="electric-bass"><StringData><frets>24</frets><string>28</string><string>33</string><string>38</string><string>43</string></StringData></Instrument>
    </Part>
  </Score>
</museScore>`
	script := `#!/bin/sh
[ "$MU_QT_QPA_PLATFORM" = offscreen ] || { echo "no display" >&2; exit 1; }
if [ "$1" = --version ]; then echo "MuseScore4 ` + version + `"; exit 0; fi
if [ -n "` + map[bool]string{true: "1"}[silent] + `" ]; then echo "something went wrong" >&2; exit 0; fi
case "$1" in
  -M) cat > "$4" <<'XML'
` + project + `
XML
  ;;
  -o) printf x > "$2" ;;
  --score-parts-pdf)
    kind=bm90ZXM=; grep -q tablature "$2" && kind=dGFi
    echo "loading..."
    printf '{"parts":["Piano","Electric Bass, Bass"],"partsBin":["%s","%s"]}' "$kind" "$kind" ;;
esac
`
	path := filepath.Join(t.TempDir(), "mscore")
	if e := os.WriteFile(path, []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	return path
}

func sheetScore() schema.Score {
	return schema.Score{Tempo: 100, TimeSignature: []int{4, 4}, Tracks: []schema.ScoreTrack{
		{ID: "piano", Name: "Piano", Notes: []schema.ScoreNote{{Bar: 1, Beat: 1, Pitch: 60, Length: 1, Velocity: 90}}},
		{ID: "bass", Name: "Bass", Program: 33, Notes: []schema.ScoreNote{{Bar: 1, Beat: 1, Pitch: 40, Length: 2, Velocity: 90}}},
	}}
}

func TestWriteSheets(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("离屏环境变量只在 Linux 上设置")
	}
	t.Setenv(MuseScoreEnv, fakeMuseScore(t, "4.4.2", false))
	binary, e := FindMuseScore(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	sheets, e := WriteSheets(context.Background(), binary, sheetScore(), dir, "Song", false)
	if e != nil {
		t.Fatal(e)
	}
	names := []string{}
	for _, path := range sheets.Files {
		names = append(names, filepath.Base(path))
	}
	want := "Song.mid|Song.musicxml|Song - Full Score.pdf|Song - 01 Piano.pdf|Song - 02 Electric Bass.pdf|Song - 02 Electric Bass Tab.pdf"
	if strings.Join(names, "|") != want {
		t.Fatalf("文件应为 %s，得到 %s", want, strings.Join(names, "|"))
	}
	// 六线谱那份来自改过谱表的工程，五线谱那份不是。
	for name, content := range map[string]string{"Song - 02 Electric Bass Tab.pdf": "tab", "Song - 02 Electric Bass.pdf": "notes"} {
		if got, _ := os.ReadFile(filepath.Join(dir, name)); string(got) != content {
			t.Fatalf("%s 应为 %q，得到 %q", name, content, got)
		}
	}
}

func TestWriteSheetsFailures(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("离屏环境变量只在 Linux 上设置")
	}
	// 只有 MuseScore 3：当作没装。
	t.Setenv(MuseScoreEnv, fakeMuseScore(t, "3.6.2", false))
	if _, e := FindMuseScore(context.Background()); !hasCode(e, msg.ErrMuseScoreMissing) {
		t.Fatalf("MuseScore 3 应当作没装：%v", e)
	}
	// 退出码是 0 但没写出文件：报错并带上它的输出。
	_, e := WriteSheets(context.Background(), fakeMuseScore(t, "4.4.2", true), sheetScore(), t.TempDir(), "Song", false)
	var ce *msg.CallError
	if !errors.As(e, &ce) || ce.Code != msg.ErrSheetExport || !strings.Contains(ce.Params["detail"].(string), "something went wrong") {
		t.Fatalf("没写出文件应报错并带上输出：%v", e)
	}
}

// 对齐过的谱才让 MuseScore 用文件里的调号，其中有三连音时让它去找；没对齐的仍按真人演奏整理。
func TestNoteGrid(t *testing.T) {
	for _, c := range []struct {
		beats             []float64
		aligned, triplets bool
	}{
		{[]float64{1, 1.5, 2.25, 3.125}, true, false},
		{[]float64{1, 1.333, 1.67, 2.167}, true, true},
		{[]float64{1.44, 2, 2.5, 3, 3.5, 4}, true, false},
		{[]float64{1, 1.67, 2.04, 2.46}, false, false},
	} {
		s := sheetScore()
		s.Tracks = s.Tracks[:1]
		s.Tracks[0].Notes = nil
		for _, beat := range c.beats {
			s.Tracks[0].Notes = append(s.Tracks[0].Notes, schema.ScoreNote{Bar: 1, Beat: beat, Pitch: 60, Length: .5, Velocity: 90})
		}
		if aligned, triplets := noteGrid(s); aligned != c.aligned || triplets != c.triplets {
			t.Errorf("%v：%v %v，应为 %v %v", c.beats, aligned, triplets, c.aligned, c.triplets)
		}
	}
}

func hasCode(e error, code msg.Code) bool {
	var ce *msg.CallError
	return errors.As(e, &ce) && ce.Code == code
}

func TestTabProjectAndPartName(t *testing.T) {
	project := []byte(`<Score><Part id="1"><Staff id="1"></Staff><Instrument><StringData><string>40</string><string>45</string><string>50</string><string>55</string><string>59</string><string>64</string></StringData></Instrument></Part><Part id="2"><Staff id="2"><StaffType group="pitched"><name>stdNormal</name></StaffType></Staff><Instrument><StringData><string>40</string></StringData></Instrument></Part></Score>`)
	out, fretted := TabProject(project)
	if len(fretted) != 1 || fretted[0] != 0 || !strings.Contains(string(out), "<lines>6</lines>") || strings.Count(string(out), "tablature") != 1 {
		t.Fatalf("只有六弦的声部应改成六线谱：%v\n%s", fretted, out)
	}
	for in, want := range map[string]string{"Electric Bass, Bass": "Electric Bass", "Drumset, drums": "Drumset drums", "Piano, Piano": "Piano", "": "Part"} {
		if got := partName(in); got != want {
			t.Fatalf("%q 应为 %q，得到 %q", in, want, got)
		}
	}
}
