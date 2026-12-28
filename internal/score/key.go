package score

import (
	"regexp"
	"strconv"
	"strings"
)

// 调名有两种写法：旋律谱 K: 字段的短写（"Eb"、"F#m"，见 abcKeys），和编曲乐谱里的调性文字
// （"Eb major"、"D 小调"，用户与助手都能改）。这里负责两者与 MIDI 调号之间的换算，以及按调写音名。

// scoreKey 认得的调性文字：主音字母、升降号，再加大小调；不写大小调时算大调。
var scoreKey = regexp.MustCompile(`^([升降])? ?([A-Ga-g])[ -]?([#♯b♭]|(?i:sharp|flat))? ?(M|m|(?i:major|maj|minor|min)|大调|大調|小调|小調)?$`)

// parseKey 把调性文字读成短写的调名；认不出时 ok 为 false，宁可不写调号也不猜。
func parseKey(text string) (string, bool) {
	m := scoreKey.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return "", false
	}
	key := strings.ToUpper(m[2])
	switch strings.ToLower(m[1] + m[3]) {
	case "":
	case "升", "#", "♯", "sharp":
		key += "#"
	case "降", "b", "♭", "flat":
		key += "b"
	default:
		return "", false
	}
	if m[4] == "m" || strings.HasPrefix(strings.ToLower(m[4]), "min") || strings.HasPrefix(m[4], "小") {
		key += "m"
	}
	if _, ok := abcKeys[key]; !ok {
		// 像 G# 大调这样没有对应调号的写法，换成同音的调。
		key = transposeKey(key, 0)
	}
	return key, true
}

// keyBySignature 按升号数（降号为负）和大小调找调名。
func keyBySignature(count int, minor bool) (string, bool) {
	for name, n := range abcKeys {
		if n == count && strings.HasSuffix(name, "m") == minor {
			return name, true
		}
	}
	return "", false
}

// PitchName 把 MIDI 音高按谱的调号写成音名，如 70 在 Eb 大调里是 Bb4、在 B 大调里是 A#4。
func (s *ABCScore) PitchName(pitch int) string {
	signature, _ := abcKeyAccidentals(s.Key)
	letter, alt := spellPitch(pitch, signature)
	return string(letter) + map[int]string{-1: "b", 0: "", 1: "#"}[alt] + strconv.Itoa((pitch-alt-abcNatural[letter])/12-1)
}
