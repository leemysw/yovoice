package score

import (
	"slices"
	"strings"
)

// 重复段落的和弦同步。YuE2 写的谱里，同一段副歌第二次出现时和弦常常和第一次不一样；
// 改好一段的和弦后，用它把其他同名段落对齐。

// sectionSpan 是一个段落占的小节，first 起、last 止（不含），均为 0 起的下标。
type sectionSpan struct {
	name        string
	first, last int
}

// sectionKind 是段落的类别：去掉大小写和结尾的编号，"Verse 2"、"verse2" 都算 verse。
func sectionKind(name string) string {
	return strings.TrimRight(strings.ToLower(name), "0123456789 -_")
}

func (s *ABCScore) sectionSpans() []sectionSpan {
	spans := make([]sectionSpan, len(s.Sections))
	for i, section := range s.Sections {
		last := s.Bars()
		if i+1 < len(s.Sections) {
			last = s.Sections[i+1].Bar - 1
		}
		spans[i] = sectionSpan{name: sectionKind(section.Name), first: section.Bar - 1, last: last}
	}
	return spans
}

// HasRepeats 表示有同类段落出现不止一次。
func (s *ABCScore) HasRepeats() bool {
	seen := map[string]bool{}
	for _, span := range s.sectionSpans() {
		if seen[span.name] {
			return true
		}
		seen[span.name] = true
	}
	return false
}

// SyncChordsABC 让同名的重复段落用同一套和弦。from 是作为准的段落开始的小节（1 起），
// 0 表示每类段落都以第一次出现为准。只改小节数与每小节长度都和准段落一样的段落；
// 调不同时把和弦按调差移过去，大小调不同的跳过。旋律不变。返回改了的段落数，为 0 时谱原样返回。
func SyncChordsABC(text string, from int) (string, int, error) {
	s, e := ParseABC(text)
	if e != nil {
		return "", 0, e
	}
	spans := s.sectionSpans()
	sources := map[string]sectionSpan{}
	for _, span := range spans {
		if _, seen := sources[span.name]; from == 0 && !seen || span.first+1 == from {
			sources[span.name] = span
		}
	}
	if len(spans) == 0 || from != 0 && len(sources) == 0 {
		return "", 0, issue("sections", 0, "no section starts at bar %d; sections come from %% comments such as %% chorus", from)
	}
	vocal := s.Vocal()
	chords, changed := slices.Clone(vocal.Chords), 0
	for _, span := range spans {
		source, ok := sources[span.name]
		if !ok || source.first == span.first || !s.sameBars(source, span) {
			continue
		}
		mirrored, ok := s.mirrorChords(source, span)
		if !ok {
			continue
		}
		start, end := s.spanTicks(span)
		inside := func(c ABCChord) bool { return c.At >= start && c.At < end }
		var current []ABCChord
		for _, c := range chords {
			if inside(c) {
				current = append(current, c)
			}
		}
		if slices.Equal(current, mirrored) {
			continue
		}
		chords = append(slices.DeleteFunc(chords, inside), mirrored...)
		changed++
	}
	if changed == 0 {
		return text, 0, nil
	}
	slices.SortStableFunc(chords, func(a, b ABCChord) int { return a.At - b.At })
	moved := *s
	v := *vocal
	v.Chords = chords
	moved.Voices[0] = &v
	out, e := moved.rewrite(text, [2][]ABCNote{vocal.Notes, s.Ins().Notes})
	return out, changed, e
}

func (s *ABCScore) spanTicks(span sectionSpan) (int, int) {
	bars := s.Vocal().Bars
	last := bars[span.last-1]
	return bars[span.first].Start, last.Start + last.Length
}

// sameBars 判断两个段落的小节数和每小节长度是否相同。
func (s *ABCScore) sameBars(a, b sectionSpan) bool {
	if a.last-a.first != b.last-b.first {
		return false
	}
	bars := s.Vocal().Bars
	for i := 0; i < a.last-a.first; i++ {
		if bars[a.first+i].Length != bars[b.first+i].Length {
			return false
		}
	}
	return true
}

// mirrorChords 把 source 段的和弦搬到 target 段的对应位置；两段调不同时按调差移和弦，大小调不同时不搬。
func (s *ABCScore) mirrorChords(source, target sectionSpan) ([]ABCChord, bool) {
	vocal := s.Vocal()
	from, end := s.spanTicks(source)
	to, _ := s.spanTicks(target)
	fromKey, _ := keyAt(vocal.keys, from)
	toKey, _ := keyAt(vocal.keys, to)
	if strings.HasSuffix(fromKey, "m") != strings.HasSuffix(toKey, "m") {
		return nil, false
	}
	move := (pitchClass(strings.TrimSuffix(toKey, "m")) - pitchClass(strings.TrimSuffix(fromKey, "m")) + 12) % 12
	var out []ABCChord
	for _, c := range vocal.Chords {
		if c.At < from || c.At >= end {
			continue
		}
		name := c.Name
		if move != 0 {
			name = transposeChord(name, move, toKey)
		}
		out = append(out, ABCChord{At: c.At - from + to, Name: name})
	}
	return out, true
}
