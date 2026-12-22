package audio

import (
	"math"
	"path/filepath"
	"testing"
)

// 新人声按原人声的响度叠回伴奏，时长随伴奏；叠完过响时整体压低，不削波。
func TestReplaceVocals(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, seconds int, level float32) string {
		samples := make([]float32, seconds*44100)
		for i := range samples {
			samples[i] = level * float32(math.Sin(2*math.Pi*220*float64(i)/44100))
		}
		path := filepath.Join(dir, name)
		if e := Write(path, [][]float32{samples, samples}, 44100); e != nil {
			t.Fatal(e)
		}
		return path
	}
	peak := func(path string) (float64, int) {
		channels, _, e := Read(path)
		if e != nil {
			t.Fatal(e)
		}
		top := 0.0
		for _, v := range channels[0] {
			top = max(top, math.Abs(float64(v)))
		}
		return top, len(channels[0])
	}
	out := filepath.Join(dir, "out.wav")
	// 新人声比原来轻一半：补到原来的 0.4，与同相的伴奏 0.2 相加。
	if e := ReplaceVocals(write("backing.wav", 2, 0.2), write("old.wav", 2, 0.4), write("sung.wav", 1, 0.2), out); e != nil {
		t.Fatal(e)
	}
	if top, n := peak(out); math.Abs(top-0.6) > 0.02 || n != 2*44100 {
		t.Fatalf("峰值 %.3f，%d 个样本", top, n)
	}
	for level, want := range map[float32]bool{0.4: false, 0.002: true} {
		if silent, e := Silent(write("mix.wav", 1, 0.4), write("part.wav", 1, level)); e != nil || silent != want {
			t.Fatalf("电平 %v：%v %v", level, silent, e)
		}
	}
	if e := ReplaceVocals(write("loud.wav", 1, 0.8), write("old.wav", 1, 0.8), write("sung.wav", 1, 0.8), out); e != nil {
		t.Fatal(e)
	}
	if top, _ := peak(out); top > 0.995 || top < 0.95 {
		t.Fatalf("过响时应压到满幅以内：%.3f", top)
	}
}
