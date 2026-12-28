package score

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"yovoice/internal/msg"
	"yovoice/internal/platform"
	"yovoice/internal/schema"
)

// 乐谱排版交给用户自己装的 MuseScore 4（做法与 MuScriptor 相同）：先把 MIDI 导入成 MuseScore 工程，
// 再从工程写出 MusicXML、总谱 PDF、各声部 PDF，吉他和贝斯另出一份六线谱 PDF。MuseScore 有时什么都没写也返回 0，
// 所以每一步都检查文件真的写出来了。MuseScore 3 的工程里没有乐器的弦数，排不出六线谱，不支持。

// MuseScoreEnv 指定 MuseScore 可执行文件，装在不常见的位置时用。
const MuseScoreEnv = "YOVOICE_MUSESCORE"

// museScoreRunTimeout 是单次调用 MuseScore 的上限：一首歌通常一两秒，卡住时不至于一直等。
const museScoreRunTimeout = 2 * time.Minute

var museScoreNames = []string{"mscore", "musescore", "mscore4portable", "MuseScore4", "musescore4"}

// museScoreLocations 是各系统安装包放 MuseScore 的位置；~ 为用户目录。
func museScoreLocations() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"/Applications/MuseScore 4.app/Contents/MacOS/mscore", "~/Applications/MuseScore 4.app/Contents/MacOS/mscore"}
	case "windows":
		var out []string
		for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramW6432"), `C:\Program Files`} {
			if root != "" {
				out = append(out, filepath.Join(root, "MuseScore 4", "bin", "MuseScore4.exe"))
			}
		}
		return out
	}
	return []string{"~/MuseScore.AppImage", "~/Applications/MuseScore.AppImage"}
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)`)

// museScoreMajor 是 binary 的主版本号；答不上来时为 0。
func museScoreMajor(ctx context.Context, binary string) int {
	out, _ := runMuseScore(ctx, binary, "--version")
	m := versionPattern.FindStringSubmatch(out)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// FindMuseScore 找 MuseScore 4 或更新的版本：先看环境变量，再看 PATH，再看安装包的默认位置。
func FindMuseScore(ctx context.Context) (string, error) {
	if override := os.Getenv(MuseScoreEnv); override != "" {
		if museScoreMajor(ctx, expandHome(override)) >= 4 {
			return expandHome(override), nil
		}
		return "", msg.Err(msg.ErrMuseScoreMissing, nil)
	}
	candidates := []string{}
	for _, name := range museScoreNames {
		if path, e := exec.LookPath(name); e == nil {
			candidates = append(candidates, path)
		}
	}
	for _, path := range museScoreLocations() {
		if info, e := os.Stat(expandHome(path)); e == nil && !info.IsDir() {
			candidates = append(candidates, expandHome(path))
		}
	}
	for _, path := range candidates {
		if museScoreMajor(ctx, path) >= 4 {
			return path, nil
		}
	}
	return "", msg.Err(msg.ErrMuseScoreMissing, nil)
}

func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~"); ok {
		if home, e := os.UserHomeDir(); e == nil {
			return filepath.Join(home, rest)
		}
	}
	return path
}

// runMuseScore 无界面地运行 MuseScore，返回标准输出和最后几行输出（出错时给用户看）。退出码不可信，不看。
func runMuseScore(ctx context.Context, binary string, args ...string) (string, string) {
	ctx, cancel := context.WithTimeout(ctx, museScoreRunTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	if runtime.GOOS == "linux" {
		// 没有显示器时 MuseScore 4 按 MU_QT_QPA_PLATFORM 用离屏模式，不然起不来；有显示器时也无妨。
		cmd.Env = append(os.Environ(), "QT_QPA_PLATFORM=offscreen", "MU_QT_QPA_PLATFORM=offscreen")
	}
	platform.ConfigureProcess(cmd)
	cmd.Cancel = func() error {
		platform.KillProcess(cmd)
		return nil
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	tail := strings.TrimSpace(stderr.String())
	if tail == "" {
		tail = strings.TrimSpace(stdout.String())
	}
	if tail == "" && err != nil {
		tail = err.Error()
	}
	lines := strings.Split(tail, "\n")
	tail = strings.Join(lines[max(0, len(lines)-3):], "\n")
	if runes := []rune(tail); len(runes) > 500 {
		tail = string(runes[len(runes)-500:])
	}
	return stdout.String(), tail
}

// museScoreImport 是 MIDI 导入设置（-M）：按十六分音符取整，只在谱里有三连音时找三连音。
// 当作真人演奏（HumanPerformance）时，MuseScore 会把松散的音整理得好读，但不看文件里的调号、自己猜一个，
// 五声音阶和音符稀疏的曲子常猜错；所以对齐过的谱不当作真人演奏，没对齐的才当。
const museScoreImport = `<?xml version="1.0" encoding="UTF-8"?>
<MidiOptions>
  <QuantValue>2</QuantValue>
  <HumanPerformance>%t</HumanPerformance>
  <Duplets>false</Duplets>
  <Triplets>%t</Triplets>
  <Quadruplets>false</Quadruplets>
  <Quintuplets>false</Quintuplets>
  <Septuplets>false</Septuplets>
  <Nonuplets>false</Nonuplets>
  <SimplifyDurations>true</SimplifyDurations>
  <DottedNotes>true</DottedNotes>
</MidiOptions>
`

// noteGrid 看音符从拍的哪里开始。aligned 表示乐谱对齐过：八成以上的音落在拍的八等分或六等分上，容许 1.33、1.67
// 这样的约数；不要求全部，因为扒出来的谱对齐之后，开头第一小节仍可能差一点，没对齐的谱大多不到一半。
// triplets 表示对齐过的谱里有只落在六等分上的音（三连音、摇摆的后半拍）。
func noteGrid(s schema.Score) (aligned, triplets bool) {
	near := func(beat, parts float64) bool { return math.Abs(beat-math.Round(beat*parts)/parts) <= 0.01 }
	straight, thirds, total := 0, 0, 0
	for _, t := range s.Tracks {
		for _, n := range t.Notes {
			total++
			if near(n.Beat, 8) {
				straight++
			} else if near(n.Beat, 6) {
				thirds++
			}
		}
	}
	aligned = (straight+thirds)*5 >= total*4
	return aligned, aligned && thirds > 0
}

// Sheets 是写出的文件，路径都在目标文件夹里。
type Sheets struct {
	Files []string `json:"files"`
}

// WriteSheets 用 binary（MuseScore 4）把乐谱排成乐谱文件写进 dir：“<title>.mid”“<title>.musicxml”
// “<title> - Full Score.pdf”，每个声部一份“<title> - 01 <声部>.pdf”，吉他、贝斯再加“… Tab.pdf”。
// triplets 表示转录时对齐到了三连音网格，MuseScore 去找三连音；对齐过的谱里有三连音时也会找。
func WriteSheets(ctx context.Context, binary string, s schema.Score, dir, title string, triplets bool) (Sheets, error) {
	midi, e := MIDI(s)
	if e != nil {
		return Sheets{}, e
	}
	work, e := os.MkdirTemp("", "yovoice-sheets-")
	if e != nil {
		return Sheets{}, e
	}
	defer os.RemoveAll(work)
	out := Sheets{}
	write := func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		if e := platform.WriteFileAtomic(path, data, 0644); e != nil {
			return e
		}
		out.Files = append(out.Files, path)
		return nil
	}
	if e = write(title+".mid", midi); e != nil {
		return out, e
	}
	aligned, found := noteGrid(s)
	options := filepath.Join(work, "import.xml")
	if e = os.WriteFile(options, []byte(fmt.Sprintf(museScoreImport, !aligned, triplets || found)), 0600); e != nil {
		return out, e
	}
	// 先导入成 MuseScore 工程，六线谱要在工程上改谱表类型。
	mscx := filepath.Join(work, "score.mscx")
	if _, tail := runMuseScore(ctx, binary, "-M", options, "-o", mscx, filepath.Join(dir, title+".mid")); !isFile(mscx) {
		return out, sheetError(ctx, tail)
	}
	for _, target := range []string{title + ".musicxml", title + " - Full Score.pdf"} {
		path := filepath.Join(dir, target)
		if _, tail := runMuseScore(ctx, binary, "-o", path, mscx); !isFile(path) {
			return out, sheetError(ctx, tail)
		}
		out.Files = append(out.Files, path)
	}
	project, e := os.ReadFile(mscx)
	if e != nil {
		return out, e
	}
	parts, e := partPDFs(ctx, binary, mscx)
	if e != nil {
		return out, e
	}
	for i, part := range parts {
		if e = write(fmt.Sprintf("%s - %02d %s.pdf", title, i+1, part.name), part.pdf); e != nil {
			return out, e
		}
	}
	// 吉他、贝斯：复制一份工程，把它们的谱表改成六线谱，再出一遍声部 PDF，只留这几份。
	tab, fretted := TabProject(project)
	if len(fretted) == 0 {
		return out, nil
	}
	tabPath := filepath.Join(work, "tab.mscx")
	if e = os.WriteFile(tabPath, tab, 0600); e != nil {
		return out, e
	}
	tabs, e := partPDFs(ctx, binary, tabPath)
	if e != nil {
		return out, e
	}
	for i, part := range tabs {
		if slices.Contains(fretted, i) {
			if e = write(fmt.Sprintf("%s - %02d %s Tab.pdf", title, i+1, part.name), part.pdf); e != nil {
				return out, e
			}
		}
	}
	return out, nil
}

func isFile(path string) bool {
	info, e := os.Stat(path)
	return e == nil && !info.IsDir() && info.Size() > 0
}

func sheetError(ctx context.Context, tail string) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	return msg.Err(msg.ErrSheetExport, msg.Params{"detail": tail})
}

type partPDF struct {
	name string
	pdf  []byte
}

// partPDFs 出各声部的 PDF：MIDI 导入的工程没有现成的声部，--score-parts-pdf 现场生成，以 JSON 里的 base64 交回。
func partPDFs(ctx context.Context, binary, mscx string) ([]partPDF, error) {
	stdout, tail := runMuseScore(ctx, binary, "--score-parts-pdf", mscx)
	var payload struct {
		Parts    []string `json:"parts"`
		PartsBin []string `json:"partsBin"`
	}
	// 输出前面可能夹着别的日志，从第一个 { 读起。
	if i := strings.IndexByte(stdout, '{'); i >= 0 {
		stdout = stdout[i:]
	}
	if json.Unmarshal([]byte(stdout), &payload) != nil || len(payload.Parts) == 0 || len(payload.Parts) != len(payload.PartsBin) {
		return nil, sheetError(ctx, tail)
	}
	out := make([]partPDF, len(payload.Parts))
	for i, name := range payload.Parts {
		pdf, e := base64.StdEncoding.DecodeString(payload.PartsBin[i])
		if e != nil || len(pdf) == 0 {
			return nil, sheetError(ctx, tail)
		}
		out[i] = partPDF{partName(name), pdf}
	}
	return out, nil
}

// partName 是声部文件名里的名字。MuseScore 用匹配到的乐器名再接上 MIDI 里的轨道名，常常重复
// （“Electric Bass, Bass”）：一段的词都包含在另一段里时去掉这段。只留字母、数字和空格。
func partName(name string) string {
	segments, words := []string{}, [][]string{}
	for _, segment := range strings.Split(name, ",") {
		fields := strings.FieldsFunc(segment, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
		if len(fields) > 0 {
			segments = append(segments, strings.Join(fields, " "))
			lower := make([]string, len(fields))
			for i, f := range fields {
				lower[i] = strings.ToLower(f)
			}
			words = append(words, lower)
		}
	}
	covered := func(a, b []string) bool {
		for _, w := range a {
			if !slices.Contains(b, w) {
				return false
			}
		}
		return true
	}
	kept := []string{}
	for i, segment := range segments {
		redundant := false
		for j := range segments {
			// 被别的段完全包含时去掉；两段一样时只留前一个。
			if j != i && covered(words[i], words[j]) && (!covered(words[j], words[i]) || j < i) {
				redundant = true
				break
			}
		}
		if !redundant {
			kept = append(kept, segment)
		}
	}
	out := strings.Join(kept, " ")
	if runes := []rune(out); len(runes) > 40 {
		out = strings.TrimSpace(string(runes[:40]))
	}
	if out == "" {
		return "Part"
	}
	return out
}

var (
	partBlock       = regexp.MustCompile(`(?s)<Part\b[^>]*>.*?</Part>`)
	stringDataBlock = regexp.MustCompile(`(?s)<StringData>.*?</StringData>`)
	stringTag       = regexp.MustCompile(`<string\b`)
	staffTypeBlock  = regexp.MustCompile(`(?s)<StaffType\b[^>]*>.*?</StaffType>`)
	staffOpen       = regexp.MustCompile(`<Staff\b[^>]*>`)
)

// TabProject 把工程里有 4–9 根弦的乐器（吉他、贝斯等，不按名字猜）的谱表改成同样线数的六线谱，
// 返回改好的工程和改了的声部序号。MuseScore 读谱表时不查预设名，线数和线距要写明，不然仍是五线。
func TabProject(project []byte) ([]byte, []int) {
	fretted := []int{}
	index := 0
	out := partBlock.ReplaceAllFunc(project, func(part []byte) []byte {
		i := index
		index++
		data := stringDataBlock.Find(part)
		count := len(stringTag.FindAll(data, -1))
		if count < 4 || count > 9 {
			return part
		}
		tab := fmt.Sprintf("<StaffType group=\"tablature\">\n        <name>tab%dStrCommon</name>\n        <lines>%d</lines>\n        <lineDistance>1.5</lineDistance>\n        </StaffType>", count, count)
		changed := false
		if loc := staffTypeBlock.FindIndex(part); loc != nil {
			part = slices.Concat(part[:loc[0]], []byte(tab), part[loc[1]:])
			changed = true
		} else if loc := staffOpen.FindIndex(part); loc != nil {
			part = slices.Concat(part[:loc[1]], []byte("\n        "+tab), part[loc[1]:])
			changed = true
		}
		if changed {
			fretted = append(fretted, i)
		}
		return part
	})
	return out, fretted
}
