package audio

import (
	"math"
	"yovoice/internal/msg"
)

// ReplaceVocals 把新唱的人声 sung 叠回伴奏 backing，写到 output（立体声 WAV，时长随伴奏）。
// 新人声按原人声 original 的响度调整，免得换了人唱之后忽大忽小；混音超过满幅时整体压低，不削波。
func ReplaceVocals(backing, original, sung, output string) error {
	base, rate, e := Read(backing)
	if e != nil {
		return e
	}
	old, _, e := Read(original)
	if e != nil {
		return e
	}
	voice, voiceRate, e := Read(sung)
	if e != nil {
		return e
	}
	if voiceRate != rate {
		return msg.Err(msg.ErrAudioFormat, nil)
	}
	gain := 1.0
	if from, to := activeLevel(voice), activeLevel(old); from > 0 && to > 0 {
		gain = min(max(to/from, 0.25), 4)
	}
	out, peak := make([][]float32, 2), 0.0
	for c := range out {
		b, v := base[min(c, len(base)-1)], voice[min(c, len(voice)-1)]
		mixed := make([]float32, len(b))
		for i := range mixed {
			mixed[i] = b[i]
			if i < len(v) {
				mixed[i] += v[i] * float32(gain)
			}
			peak = max(peak, math.Abs(float64(mixed[i])))
		}
		out[c] = mixed
	}
	if peak > 0.99 {
		scale := float32(0.99 / peak)
		for _, channel := range out {
			for i := range channel {
				channel[i] *= scale
			}
		}
	}
	return Write(output, out, rate)
}

// Silent 判断从 mix 里分离出的 part 是不是只剩残渣：整段电平不到原混音的 2%。
func Silent(mix, part string) (bool, error) {
	level := func(path string) (float64, error) {
		channels, _, e := Read(path)
		if e != nil {
			return 0, e
		}
		sum, n := 0.0, 0
		for _, channel := range channels {
			for _, v := range channel {
				sum += float64(v) * float64(v)
			}
			n += len(channel)
		}
		return math.Sqrt(sum / float64(max(n, 1))), nil
	}
	whole, e := level(mix)
	if e != nil {
		return false, e
	}
	left, e := level(part)
	return left <= whole*0.02, e
}

// activeLevel 是有声部分的均方根电平：只统计高于峰值 5% 的采样，间奏长短不影响结果。
func activeLevel(channels [][]float32) float64 {
	peak := 0.0
	for _, channel := range channels {
		for _, v := range channel {
			peak = max(peak, math.Abs(float64(v)))
		}
	}
	sum, n := 0.0, 0
	for _, channel := range channels {
		for _, v := range channel {
			if x := math.Abs(float64(v)); x > 0 && x >= peak*0.05 {
				sum += x * x
				n++
			}
		}
	}
	if n == 0 {
		return 0
	}
	return math.Sqrt(sum / float64(n))
}
