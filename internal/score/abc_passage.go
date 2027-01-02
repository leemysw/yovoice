package score

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// 重写选中的小节：YuE2 写谱是从前往后接着写的，把选区之前的谱交给它，它会沿着已有的调、和弦和动机往下写。
// 这里负责两头：截出选区之前的谱作提示（NextPassage），再把新写的小节嵌回原谱（Graft），选区之外的音不动。

// abcOpenEnd 是一行音符末尾跨小节的连音线。
var abcOpenEnd = regexp.MustCompile(`-\s*\|\s*$`)

// Passage 是一次能接着写完的几小节。
type Passage struct {
	// Prompt 是交给模型的谱：选区之前的部分，停在该写音符的位置。
	Prompt string
	// From、To 是这次要写的小节（1 起，含两端）。
	From, To int

	text  string
	score *ABCScore
	// fields 是这一组开头的 M:、K: 行，人声与器乐两行都要写；vocal 是照旧的人声行，只重写伴奏时才有。
	fields, vocal string
	// instrumental 表示原谱没有人声：写的时候旋律放在人声行，嵌回去后再转给乐器。
	instrumental bool
}

// NextPassage 取出从第 from 小节起、不超过 to 的下一次写作。段落、拍号或调改变的地方先停下，下一次带着新的标记接着写。
// 原来连着两小节以上没有人声的地方（前奏、间奏、尾奏）只重写伴奏，人声的休止与和弦照旧：
// 让模型自由写，它会把歌词提前唱进来，后面就全错位了。
// 纯音乐的谱整首都没有人声。YuE2 写纯音乐时也是先把旋律写在人声行、再交给乐器，这里照同样的顺序来。
func NextPassage(text string, from, to int) (*Passage, error) {
	s, e := ParseABC(text)
	if e != nil {
		return nil, e
	}
	if from < 1 || to < from || to > s.Bars() {
		return nil, fmt.Errorf("bars %d-%d are outside the score (1-%d)", from, to, s.Bars())
	}
	if len(s.Vocal().Notes) == 0 && len(s.Ins().Notes) > 0 {
		if text, e = s.rewrite(text, [2][]ABCNote{s.Ins().Notes, nil}); e != nil {
			return nil, e
		}
		p, e := NextPassage(text, from, to)
		if e != nil {
			return nil, e
		}
		p.instrumental = true
		return p, nil
	}
	p := &Passage{From: from, text: text, score: s}
	quiet := s.quietBars()
	p.To = s.passageEnd(from, to, quiet)
	head, fields := s.before(text, from)
	p.fields = fields
	p.Prompt = head + "V: Vocal\n" + fields
	if quiet[from-1] {
		// 一组最多 4 小节。
		p.To = min(p.To, from+3)
		bars := voiceBars(text, s, "Vocal")[from-1 : p.To]
		// 行内换调已经写成 fields 里的 K: 行。
		key, _ := keyAt(s.Vocal().keys, s.Vocal().Bars[from-1].Start)
		bars[0] = strings.TrimPrefix(bars[0], "[K:"+key+"]")
		p.vocal = joinBars(bars)
		p.Prompt += p.vocal + "\nV: Ins\n" + fields
	}
	p.Prompt = strings.TrimSuffix(p.Prompt, "\n")
	return p, nil
}

// quietBars 标出连着两小节以上没有人声的小节。
func (s *ABCScore) quietBars() []bool {
	bars := s.Vocal().Bars
	quiet := make([]bool, len(bars))
	for i, b := range bars {
		quiet[i] = !slices.ContainsFunc(s.Vocal().Notes, func(n ABCNote) bool {
			return n.Start < b.Start+b.Length && n.Start+n.Length > b.Start
		})
	}
	for i := range quiet {
		if quiet[i] && (i == 0 || !quiet[i-1]) && (i+1 == len(quiet) || !quiet[i+1]) {
			quiet[i] = false
		}
	}
	return quiet
}

func (s *ABCScore) passageEnd(from, to int, quiet []bool) int {
	bars := s.Vocal().Bars
	key, _ := keyAt(s.Vocal().keys, bars[from-1].Start)
	for bar := from + 1; bar <= to; bar++ {
		next, _ := keyAt(s.Vocal().keys, bars[bar-1].Start)
		if next != key || bars[bar-1].Meter != bars[from-1].Meter || quiet[bar-1] != quiet[from-1] ||
			slices.ContainsFunc(s.Sections, func(section ABCSection) bool { return section.Bar == bar }) {
			return bar - 1
		}
	}
	return to
}

// before 截出第 from 小节之前的谱，和 from 这一组开头要写的 M:、K: 行。连到选区里的音在边界处收住。
// from 在一组小节中间时从那里另起一组；谱里提前断组通常是要换拍号，这时写明拍号不变，模型就不会改拍子。
func (s *ABCScore) before(text string, from int) (head, fields string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	bar := 1
	for i := range lines {
		count := 0
		if s.musicLines[i] == "Vocal" {
			count = lineBars(lines[i])
		}
		if from < bar+count {
			if keep := from - bar; keep > 0 {
				out = append(out, firstBars(lines[i], keep))
				for i++; s.musicLines[i] != "Ins"; i++ {
					out = append(out, lines[i])
				}
				out = append(out, firstBars(lines[i], keep), "V: Vocal")
				meter := s.Vocal().Bars[from-1].Meter
				out = append(out, fmt.Sprintf("M:%d/%d", meter[0], meter[1]))
				// 组中间换调写成行内 [K:]，另起一组后要写成 K: 行。
				if key, changed := keyAt(s.Vocal().keys, s.Vocal().Bars[from-1].Start); changed {
					out = append(out, "K:"+key)
				}
			}
			break
		}
		bar += count
		out = append(out, lines[i])
	}
	// 每组两行音符，边界前的连音线只会在最后两行的末尾。
	for i, closed := len(out)-1, 0; i >= 0 && closed < 2; i-- {
		if line := strings.TrimSpace(out[i]); strings.HasSuffix(line, "|") && !strings.HasPrefix(line, "%") {
			out[i] = abcOpenEnd.ReplaceAllString(line, "|")
			closed++
		}
	}
	const voice = "\nV: Vocal\n"
	all := strings.Join(out, "\n") + "\n"
	at := strings.LastIndex(all, voice) + 1
	return all[:at], all[at+len(voice)-1:]
}

// voiceBars 是一个声部逐小节的写法，Z2–Z4 展开。
func voiceBars(text string, s *ABCScore, voice string) []string {
	var bars []string
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if s.musicLines[i] == voice {
			bars = append(bars, splitBars(line)...)
		}
	}
	return bars
}

func splitBars(line string) []string {
	var bars []string
	for _, bar := range strings.Split(strings.TrimSuffix(strings.TrimSpace(line), "|"), "|") {
		bar = strings.TrimSpace(bar)
		if m := abcRests.FindStringSubmatch(bar); m != nil && m[1] != "" {
			count, _ := strconv.Atoi(m[1])
			for range count {
				bars = append(bars, "Z")
			}
			continue
		}
		bars = append(bars, bar)
	}
	return bars
}

// firstBars 取一行音符的前 n 个小节。
func firstBars(line string, n int) string {
	bars := splitBars(line)
	return joinBars(bars[:min(n, len(bars))])
}

// Graft 把模型接着 Prompt 写出的谱嵌进第 From 小节起的位置，返回新谱和嵌进去的小节数。
// 只取开头连续写对的小节（时值、拍号、调与原来一致，不是整段休止），一个都没有时返回 0，由调用方从断处再写。
// 选区之外不动：连进选区的音在边界收住，从选区连出来的音留下选区外的部分，后面沿用的和弦在边界补写一次。
func (p *Passage) Graft(continuation string) (string, int, error) {
	out, count, e := p.splice(continuation)
	if e == nil && p.instrumental {
		out, _, e = InstrumentalABC(out)
	}
	return out, count, e
}

func (p *Passage) splice(continuation string) (string, int, error) {
	s := p.score
	head := p.Prompt + "\n"
	beats := barUnits{want: s.Vocal().Bars[p.From-1].Length * s.Unit / ABCTicksPerWhole, beat: s.Unit / 4}
	var groups abcGroups
	if p.vocal == "" {
		groups = passageGroups(continuation, p.fields, beats)
	} else if ins := insLine(continuation, p.fields, beats); ins != "" {
		// 人声行已经写在提示里，续写的第一行就是伴奏。
		head = head[:len(head)-len(p.vocal+"\nV: Ins\n"+p.fields)]
		groups = abcGroups{{p.vocal, ins}}
	}
	for count := min(p.To-p.From+1, groups.bars()); count > 0; count-- {
		to := p.From + count - 1
		written, e := ParseABC(head + groups.text(count, p.fields))
		if e != nil || written.Bars() != to || !slices.Equal(written.Vocal().Bars, s.Vocal().Bars[:to]) || !sameKeys(s, written) {
			continue
		}
		if s.sounds(p.From, to) && !written.sounds(p.From, to) {
			break
		}
		out, e := s.graft(p.text, written, p.From, to)
		return out, count, e
	}
	return p.text, 0, nil
}

// sounds 表示第 from–to 小节里有音（人声或伴奏）开始。
func (s *ABCScore) sounds(from, to int) bool {
	start, end := s.spanTicks(sectionSpan{first: from - 1, last: to})
	return slices.ContainsFunc(s.Voices[:], func(v *ABCVoice) bool {
		return slices.ContainsFunc(v.Notes, func(n ABCNote) bool { return n.Start >= start && n.Start < end })
	})
}

// sameKeys 检查新写的谱每个小节开头的调都和原谱一致。
func sameKeys(s, written *ABCScore) bool {
	return !slices.ContainsFunc(written.Vocal().Bars, func(b ABCBar) bool {
		want, _ := keyAt(s.Vocal().keys, b.Start)
		got, _ := keyAt(written.Vocal().keys, b.Start)
		return want != got
	})
}

// insLine 是只重写伴奏时模型写的那一行；先写了别的拍号、调或段落就不取。
func insLine(text, fields string, beats barUnits) string {
	for _, line := range strings.Split(strings.TrimPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "X:1\n"), "\n") {
		switch line = strings.TrimSpace(line); {
		case line == "" || line == "V: Ins" || slices.Contains(strings.Split(fields, "\n"), line):
		case strings.HasSuffix(line, "|") && !strings.HasPrefix(line, "%"):
			return beats.ins(line)
		default:
			return ""
		}
	}
	return ""
}

// barUnits 是一小节该有的时值和一拍的时值，按谱里的单位长度计。
type barUnits struct{ want, beat int }

// even 补齐时值数错的小节。模型接着写时偶尔整行每小节都少半拍，音和走向并没有问题：差在一拍以内时
// 把小节里最长的音或休止加长、缩短到正好，弱起的短音仍贴着下一小节。差得更多的不改，由 Graft 判为没写对。
func (u barUnits) even(line string) string {
	bars := splitBars(line)
	for i, bar := range bars {
		if abcRests.MatchString(bar) {
			continue
		}
		cursor, total := 0, 0
		// 每个音或休止的时值，和时值数字在 bar 里的起止位置。
		var lengths [][3]int
		for cursor < len(bar) {
			m := abcToken.FindStringSubmatchIndex(bar[cursor:])
			if m == nil {
				break
			}
			// 第 4 组是音名或休止，第 6 组是时值，不写为 1。
			if m[8] >= 0 {
				length := 1
				if m[13] > m[12] {
					length, _ = strconv.Atoi(bar[cursor+m[12] : cursor+m[13]])
				}
				total += length
				lengths = append(lengths, [3]int{length, cursor + m[12], cursor + m[13]})
			}
			cursor += m[1]
		}
		off := u.want - total
		if cursor < len(bar) || off == 0 || max(off, -off) > u.beat {
			continue
		}
		var longest [3]int
		for _, l := range lengths {
			if l[0] > longest[0] && slices.Contains(abcDurations, l[0]+off) {
				longest = l
			}
		}
		if longest[0] > 0 {
			bars[i] = bar[:longest[1]] + strconv.Itoa(longest[0]+off) + bar[longest[2]:]
		}
	}
	return joinBars(bars)
}

// ins 整理伴奏行：除了补齐时值，还去掉写在这一行的和弦记号，和弦只写在人声行。
func (u barUnits) ins(line string) string {
	return u.even(abcQuoted.ReplaceAllString(line, ""))
}

// abcGroups 是接着写出来的音符行，人声与器乐成对。
type abcGroups [][2]string

// passageGroups 取出续写里成对完整的音符行。模型常先重复一行 X:1；写到下一个段落、换了拍号或调、
// 或重新写起谱头就停：这些地方由原谱决定，不跟着模型改。fields 是原谱里这一组的 M:、K: 行。
func passageGroups(text, fields string, beats barUnits) abcGroups {
	var groups abcGroups
	var vocal string
	for _, line := range strings.Split(strings.TrimPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "X:1\n"), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || line == "V: Vocal" || line == "V: Ins" || len(groups) == 0 && slices.Contains(strings.Split(fields, "\n"), line):
		case !strings.HasSuffix(line, "|") || strings.HasPrefix(line, "%"):
			return groups
		case vocal == "":
			vocal = line
		default:
			if lineBars(vocal) != lineBars(line) {
				return groups
			}
			groups, vocal = append(groups, [2]string{beats.even(vocal), beats.ins(line)}), ""
		}
	}
	return groups
}

func (g abcGroups) bars() (n int) {
	for _, group := range g {
		n += min(lineBars(group[0]), lineBars(group[1]))
	}
	return n
}

// text 写出前 count 个小节，接在以 "V: Vocal" 结尾的提示后面；fields 是第一组的 M:、K: 行。末尾的连音线收住。
func (g abcGroups) text(count int, fields string) string {
	var out strings.Builder
	for i, group := range g {
		n := min(count, lineBars(group[0]))
		count -= n
		vocal, ins := firstBars(group[0], n), firstBars(group[1], n)
		if count == 0 {
			vocal, ins = abcOpenEnd.ReplaceAllString(vocal, "|"), abcOpenEnd.ReplaceAllString(ins, "|")
		}
		if i > 0 {
			out.WriteString("V: Vocal\n")
		}
		out.WriteString(vocal + "\nV: Ins\n")
		if i == 0 {
			out.WriteString(fields)
		}
		out.WriteString(ins + "\n")
		if count == 0 {
			break
		}
	}
	return out.String()
}

// graft 用 written 第 from–to 小节的音与和弦换掉 s 的同一段。原谱没有和弦时不写入和弦。
func (s *ABCScore) graft(text string, written *ABCScore, from, to int) (string, error) {
	start, end := s.spanTicks(sectionSpan{first: from - 1, last: to})
	var notes [2][]ABCNote
	for vi, voice := range s.Voices {
		var after []ABCNote
		for _, n := range voice.Notes {
			stop := n.Start + n.Length
			if n.Start < start {
				notes[vi] = append(notes[vi], ABCNote{Start: n.Start, Length: min(stop, start) - n.Start, Pitch: n.Pitch})
			}
			if stop > end {
				begin := max(n.Start, end)
				after = append(after, ABCNote{Start: begin, Length: stop - begin, Pitch: n.Pitch})
			}
		}
		for _, n := range written.Voices[vi].Notes {
			if n.Start >= start {
				notes[vi] = append(notes[vi], n)
			}
		}
		notes[vi] = append(notes[vi], after...)
	}
	moved, vocal := *s, *s.Vocal()
	if s.HasChords() {
		vocal.Chords = spliceChords(s.Vocal().Chords, written.Vocal().Chords, start, end, vocal.time)
	}
	moved.Voices[0] = &vocal
	return moved.rewrite(text, notes)
}

// spliceChords 换掉 [start, end) 里的和弦。后面第一个小节沿用选区里的和弦时，在边界补写原来的和弦。
func spliceChords(old, fresh []ABCChord, start, end, total int) []ABCChord {
	var out, after []ABCChord
	held := ""
	for _, c := range old {
		switch {
		case c.At < start:
			out = append(out, c)
			held = c.Name
		case c.At < end:
			held = c.Name
		default:
			after = append(after, c)
		}
	}
	for _, c := range fresh {
		if c.At >= start {
			out = append(out, c)
		}
	}
	if end < total && held != "" && (len(after) == 0 || after[0].At > end) && (len(out) == 0 || out[len(out)-1].Name != held) {
		out = append(out, ABCChord{At: end, Name: held})
	}
	return append(out, after...)
}
