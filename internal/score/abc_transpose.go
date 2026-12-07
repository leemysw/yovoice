package score

import (
	"slices"
	"strings"
)

// 移八度、移调与人声音区。YuE2 照谱上的音高唱：嗓音落在人声线所在的音区，风格里写的性别拗不过音符；
// 改 K: 只会让字母按新调重新读，不会整体移调。所以换嗓音、换调都要移音符本身（社区实测，见 yovoice-lyrics skill 的 yue2-examples.md）。

const (
	// VocalLow 和 VocalHigh 是人声线中位音的常见范围 C4–A#5（MIDI 音高，谱面写法）；YuE2 自己写的谱把人声放在这里，实际唱出低一个八度。
	VocalLow  = 60
	VocalHigh = 82
	// 谱面能写出的音高范围，超出时拒绝移动。
	abcLowest  = 24
	abcHighest = 108
)

// VocalMiddle 是人声线按时长取的中位音高；没有人声音符时 ok 为 false。
func (s *ABCScore) VocalMiddle() (int, bool) {
	notes := slices.Clone(s.Vocal().Notes)
	if len(notes) == 0 {
		return 0, false
	}
	slices.SortFunc(notes, func(a, b ABCNote) int { return a.Pitch - b.Pitch })
	total := 0
	for _, n := range notes {
		total += n.Length
	}
	sum := 0
	for _, n := range notes {
		if sum += n.Length; sum*2 >= total {
			return n.Pitch, true
		}
	}
	return notes[len(notes)-1].Pitch, true
}

// ShiftVocalABC 把人声声部整体移 octaves 个八度（-2 到 2），伴奏、和弦、调与节奏不变。
func ShiftVocalABC(text string, octaves int) (string, error) {
	if octaves == 0 || octaves < -2 || octaves > 2 {
		return "", issue("shift", 0, "shift the vocal by -2 to 2 octaves")
	}
	s, e := ParseABC(text)
	if e != nil {
		return "", e
	}
	if len(s.Vocal().Notes) == 0 {
		return "", issue("empty", 0, "the score has no vocal notes to move")
	}
	vocal, e := shiftNotes(s.Vocal().Notes, octaves*12)
	if e != nil {
		return "", e
	}
	return s.rewrite(text, [2][]ABCNote{vocal, s.Ins().Notes})
}

// KeyOption 是整首可以移到的另一个调：Name 是调名（如 "Eb major"），Shift 是要移的半音数。
type KeyOption struct {
	Name  string `json:"name"`
	Shift int    `json:"shift"`
}

// KeyOptions 列出同调式的另外 11 个调，按要移的半音数排好。每个调往上或往下移都能到，
// 取让人声中位音落在 C4–A#5 的方向；两个方向都行或都不行时，取离这个范围近、移得少的方向。
func (s *ABCScore) KeyOptions() []KeyOption {
	middle, sung := s.VocalMiddle()
	out := make([]KeyOption, 0, 11)
	for up := 1; up < 12; up++ {
		shift := up
		if keyShiftBetter(up-12, up, middle, sung) {
			shift = up - 12
		}
		out = append(out, KeyOption{Name: abcKeyName(transposeKey(s.Key, shift)), Shift: shift})
	}
	slices.SortFunc(out, func(a, b KeyOption) int { return a.Shift - b.Shift })
	return out
}

// keyShiftBetter 判断移 a 个半音是否比移 b 个更合适：先看人声中位音离常用音区多远，再看移得多少，最后看离音区中间多远。
func keyShiftBetter(a, b, middle int, sung bool) bool {
	if sung {
		if da, db := registerDistance(middle+a), registerDistance(middle+b); da != db {
			return da < db
		}
	}
	if abs(a) != abs(b) {
		return abs(a) < abs(b)
	}
	center := (VocalLow + VocalHigh) / 2
	return sung && abs(middle+a-center) < abs(middle+b-center)
}

func registerDistance(pitch int) int {
	return max(VocalLow-pitch, pitch-VocalHigh, 0)
}

// TransposeABC 把整首谱移 semitones 个半音（-24 到 24）：两个声部的音、和弦与调一起移，速度与节奏不变。
// 新调取升降号最少的写法，六个升降号时取降号（YuE2 会把 E#、B# 读成 E、B）。
func TransposeABC(text string, semitones int) (string, error) {
	if semitones == 0 || semitones < -24 || semitones > 24 {
		return "", issue("shift", 0, "transpose by -24 to 24 semitones")
	}
	s, e := ParseABC(text)
	if e != nil {
		return "", e
	}
	var notes [2][]ABCNote
	moved := *s
	for vi, voice := range s.Voices {
		if notes[vi], e = shiftNotes(voice.Notes, semitones); e != nil {
			return "", e
		}
		v := *voice
		v.keys = make([]string, len(voice.keys))
		for i, entry := range voice.keys {
			tick, name, _ := strings.Cut(entry, ":")
			v.keys[i] = tick + ":" + transposeKey(name, semitones)
		}
		v.Chords = make([]ABCChord, len(voice.Chords))
		for i, c := range voice.Chords {
			key, _ := keyAt(voice.keys, c.At)
			v.Chords[i] = ABCChord{At: c.At, Name: transposeChord(c.Name, semitones, transposeKey(key, semitones))}
		}
		moved.Voices[vi] = &v
	}
	moved.Key = transposeKey(s.Key, semitones)
	// 表头与组内的 K: 行先换成新调，音符行和行内 [K:] 由 rewrite 按新调重写。
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if _, music := s.musicLines[i]; !music && strings.HasPrefix(line, "K:") {
			lines[i] = "K:" + transposeKey(strings.TrimSpace(line[2:]), semitones)
		}
	}
	return moved.rewrite(strings.Join(lines, "\n"), notes)
}

func shiftNotes(notes []ABCNote, semitones int) ([]ABCNote, error) {
	out := make([]ABCNote, len(notes))
	for i, n := range notes {
		n.Pitch += semitones
		if n.Pitch < abcLowest || n.Pitch > abcHighest {
			return nil, issue("range", 0, "moving the notes would leave the writable range C1-C8")
		}
		out[i] = n
	}
	return out, nil
}

// pitchClass 是音名（如 "F#"、"Bb"）的音级 0–11。
func pitchClass(name string) int {
	pc := abcNatural[name[0]]
	for _, c := range name[1:] {
		switch c {
		case '#':
			pc++
		case 'b':
			pc--
		}
	}
	return (pc%12 + 12) % 12
}

// transposeKey 把调名移若干半音，取同调式里升降号最少的写法，并列时取降号。
func transposeKey(key string, semitones int) string {
	minor := strings.HasSuffix(key, "m")
	target := (pitchClass(strings.TrimSuffix(key, "m")) + semitones%12 + 12) % 12
	best, fifths := key, 99
	for name, count := range abcKeys {
		if strings.HasSuffix(name, "m") != minor || pitchClass(strings.TrimSuffix(name, "m")) != target {
			continue
		}
		if abs(count) < abs(fifths) || abs(count) == abs(fifths) && count < fifths {
			best, fifths = name, count
		}
	}
	return best
}

var (
	sharpNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	flatNames  = [12]string{"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"}
	plainNames = [12]string{"C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"}
)

// transposeChord 移和弦的根音与低音，按新调的方向拼写。
func transposeChord(name string, semitones int, key string) string {
	m := abcChord.FindStringSubmatch(name)
	if m == nil {
		return name
	}
	names := plainNames
	if count := abcKeys[key]; count > 0 {
		names = sharpNames
	} else if count < 0 {
		names = flatNames
	}
	move := func(root string) string { return names[(pitchClass(root)+semitones%12+12)%12] }
	out := move(m[1]) + m[2]
	if m[3] != "" {
		out += "/" + move(m[3])
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
