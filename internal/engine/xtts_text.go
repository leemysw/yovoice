package engine

import (
	"strings"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

// xttsChinese 按原版 Coqui XTTS 的做法把中文正文转成带声调数字的拼音（清晨 → qing1chen2，轻声记 5）。
// XTTS 的分词表是按拼音训练的，直接送汉字会变成未知词，模型只念出几个拖长的音就停下。
// audio.cpp 目前没有这一步，所以在发请求前做。阿拉伯数字先读成中文，否则会和声调数字混在一起；
// 全角标点换成半角，方便分词与分段。go-pinyin 只按单字取最常用读音，多音字在词里可能读错。
func xttsChinese(text string) string {
	args := pinyin.NewArgs()
	args.Style = pinyin.Tone3
	var out strings.Builder
	runes := []rune(chineseNumbers(text))
	for _, r := range runes {
		switch {
		case unicode.Is(unicode.Han, r):
			syllables := pinyin.SinglePinyin(r, args)
			if len(syllables) == 0 {
				continue
			}
			s := syllables[0]
			if last := s[len(s)-1]; last < '1' || last > '4' {
				s += "5"
			}
			out.WriteString(s)
		default:
			if p, ok := fullWidthPunct[r]; ok {
				out.WriteString(p)
				continue
			}
			out.WriteRune(r)
		}
	}
	return strings.TrimSpace(out.String())
}

// fullWidthPunct 是中文标点对应的半角写法；书名号、方括号只起标注作用，去掉。
var fullWidthPunct = map[rune]string{
	'，': ",", '、': ",", '。': ".", '！': "!", '？': "?", '；': ";", '：': ":",
	'“': "\"", '”': "\"", '‘': "'", '’': "'", '「': "\"", '」': "\"", '『': "\"", '』': "\"",
	'（': "(", '）': ")", '《': "", '》': "", '【': "", '】': "", '…': "...", '—': ",", '～': "",
}

var chineseDigits = []rune("零一二三四五六七八九")

// chineseNumbers 把正文里的阿拉伯数字读成中文：整数按位值读（1024 → 一千零二十四），小数点读“点”，
// 百分号读“百分之”；以 0 开头或超过 16 位的数字串（编号、电话）逐位读。
func chineseNumbers(text string) string {
	runes := []rune(text)
	var out strings.Builder
	for i := 0; i < len(runes); {
		if !isDigit(runes[i]) {
			out.WriteRune(runes[i])
			i++
			continue
		}
		start := i
		for i < len(runes) && isDigit(runes[i]) {
			i++
		}
		integer := string(runes[start:i])
		var fraction string
		if i+1 < len(runes) && runes[i] == '.' && isDigit(runes[i+1]) {
			j := i + 1
			for j < len(runes) && isDigit(runes[j]) {
				j++
			}
			fraction, i = string(runes[i+1:j]), j
		}
		percent := i < len(runes) && (runes[i] == '%' || runes[i] == '％')
		if percent {
			i++
			out.WriteString("百分之")
		}
		if (len(integer) > 1 && integer[0] == '0') || len(integer) > 16 {
			out.WriteString(digitByDigit(integer))
		} else {
			out.WriteString(readInteger(integer))
		}
		if fraction != "" {
			out.WriteString("点" + digitByDigit(fraction))
		}
	}
	return out.String()
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func digitByDigit(s string) string {
	var out strings.Builder
	for _, c := range s {
		out.WriteRune(chineseDigits[c-'0'])
	}
	return out.String()
}

// readInteger 读不超过 16 位的整数：每四位一节，节名依次为空、万、亿、万亿；中间的零只读一次，十到十九省去“一”。
func readInteger(s string) string {
	if strings.Trim(s, "0") == "" {
		return "零"
	}
	sections := []string{"", "万", "亿", "万亿"}
	var groups []string
	for end := len(s); end > 0; end -= 4 {
		groups = append([]string{s[max(0, end-4):end]}, groups...)
	}
	var out strings.Builder
	zero := false
	for gi, g := range groups {
		g = strings.Repeat("0", 4-len(g)) + g
		if g == "0000" {
			zero = out.Len() > 0
			continue
		}
		units := []string{"千", "百", "十", ""}
		for k, c := range g {
			if c == '0' {
				zero = out.Len() > 0
				continue
			}
			if zero {
				out.WriteString("零")
				zero = false
			}
			out.WriteRune(chineseDigits[c-'0'])
			out.WriteString(units[k])
		}
		out.WriteString(sections[len(groups)-1-gi])
	}
	result := out.String()
	if strings.HasPrefix(result, "一十") {
		result = strings.TrimPrefix(result, "一")
	}
	return result
}
