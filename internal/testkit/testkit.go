// Package testkit 提供多个包共用的测试辅助，仅由测试引用，不进入发布程序。
package testkit

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// WAV 返回一秒 16 kHz 单声道静音。
func WAV() []byte {
	b := make([]byte, 44+32000)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint32(b[28:], 32000)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], 32000)
	return b
}

// VocalWAV 是模拟分离出的人声：4 秒 16 kHz 单声道，0.5–1 秒和 2.5–3 秒各有一段正弦音，其余静音。
func VocalWAV() []byte {
	const rate = 16000
	b := make([]byte, 44+4*rate*2)
	copy(b, WAV()[:44])
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	binary.LittleEndian.PutUint32(b[40:], uint32(len(b)-44))
	for i := 0; i < 4*rate; i++ {
		if t := float64(i) / rate; (t >= .5 && t < 1) || (t >= 2.5 && t < 3) {
			binary.LittleEndian.PutUint16(b[44+i*2:], uint16(int16(8000*math.Sin(2*math.Pi*220*t))))
		}
	}
	return b
}

// RepoFile 定位仓库内文件，跨端一致性检查不依赖测试的工作目录。
func RepoFile(t testing.TB, parts ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(append([]string{filepath.Dir(file), "..", ".."}, parts...)...)
}

// RunFakeEngine 在测试二进制被当作推理引擎启动时提供模拟服务，并在服务结束后退出进程。
// 正文为“等待取消”时挂起至请求取消；以“模拟生成失败”结尾时返回错误。
func RunFakeEngine() {
	if len(os.Args) <= 2 || os.Args[1] != "--config" {
		return
	}
	b, e := os.ReadFile(os.Args[2])
	if e != nil {
		os.Exit(2)
	}
	var config struct {
		Port   int `json:"port"`
		Models []struct {
			Task    string         `json:"task"`
			Family  string         `json:"family"`
			Path    string         `json:"path"`
			Session map[string]any `json:"session_options"`
		} `json:"models"`
	}
	if json.Unmarshal(b, &config) != nil {
		os.Exit(2)
	}
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("{}")) })
	http.HandleFunc("/v1/tasks/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		audio := base64.StdEncoding.EncodeToString(WAV())
		_, _ = fmt.Fprintf(w, "data: {\"type\":\"task.stream.event\",\"event\":{\"audio\":%q}}\n\ndata: {\"type\":\"task.stream.done\",\"result\":{\"audio\":%q}}\n\n", audio, audio)
	})
	http.HandleFunc("/v1/tasks/run", func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Request struct {
				Text     string         `json:"text"`
				Audio    string         `json:"audio"`
				VoiceRef string         `json:"voice_ref"`
				Language string         `json:"language"`
				Options  map[string]any `json:"options"`
			} `json:"request"`
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		if p.Request.Text == "等待取消" {
			<-r.Context().Done()
			return
		}
		if strings.HasSuffix(p.Request.Text, "模拟生成失败") {
			http.Error(w, "模拟生成失败", http.StatusInternalServerError)
			return
		}
		// 以现成音频为输入的工具：节拍检测给 100 BPM 三拍子；改词换唱要带参考原文、歌词用 | 分行；换音色不带文字。
		switch config.Models[0].Family {
		case "beat_this":
			_ = json.NewEncoder(w).Encode(map[string]any{"artifacts": []any{map[string]any{"id": "result", "kind": "custom", "payload": base64.StdEncoding.EncodeToString([]byte(HeardBeats()))}}})
			return
		case "yingmusic_singer_plus":
			if p.Request.Options["reference_text"] == "" || p.Request.VoiceRef == "" || p.Request.Text != "春风吹过|夜色温柔" {
				http.Error(w, "改词换唱的输入不完整："+p.Request.Text, http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"audio": base64.StdEncoding.EncodeToString(WAV())})
			return
		}
		if config.Models[0].Task == "vc" {
			if p.Request.Text != "" || p.Request.Audio == "" || p.Request.VoiceRef == "" {
				http.Error(w, "换音色只接受录音和参考音频", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"audio": base64.StdEncoding.EncodeToString(WAV())})
			return
		}
		// 歌词对齐：分离任务返回人声分轨；对齐任务把每个非空白字符记作一个字，每字 0.25 秒（16 kHz 样本数）。
		switch config.Models[0].Task {
		case "sep":
			// HTDemucs 一次给出六轨，这里只回人声和鼓两轨。
			if config.Models[0].Family == "htdemucs_6stems" {
				_ = json.NewEncoder(w).Encode(map[string]any{"named_audio_outputs": []any{
					map[string]any{"id": "vocals", "audio": base64.StdEncoding.EncodeToString(VocalWAV())},
					map[string]any{"id": "drums", "audio": base64.StdEncoding.EncodeToString(VocalWAV())}}})
				return
			}
			if config.Models[0].Session["bs_roformer.num_overlap"] != "1" {
				http.Error(w, "分离应单遍推理", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"named_audio_outputs": []any{map[string]any{"id": "vocals", "audio": base64.StdEncoding.EncodeToString(VocalWAV())}}})
			return
		case "align":
			words := []any{}
			for _, r := range strings.Join(strings.Fields(p.Request.Text), "") {
				n := len(words)
				words = append(words, map[string]any{"word": string(r), "start_sample": n * 4000, "end_sample": n*4000 + 3000, "confidence": 1})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"text": p.Request.Text, "language": p.Request.Language, "words": words})
			return
		case "asr":
			// 语音识别只接受 16 kHz 输入（WAV 头第 24–27 字节是采样率），返回固定的识别文字。
			b, e := os.ReadFile(p.Request.Audio)
			if e != nil || len(b) < 28 || binary.LittleEndian.Uint32(b[24:28]) != 16000 {
				http.Error(w, "识别输入应为 16 kHz WAV", http.StatusBadRequest)
				return
			}
			// Qwen3 ASR 的会话里要配置包内的对齐模型；要求时间时整段送入，每个字 0.25 秒。
			// Parakeet TDT 不用对齐模型，也不接受时间限制项，逐词时间里把紧跟的标点并进前一个词。
			// Confucius4-R2T2 只给文字：加载包里的 r2t2 主文件，不接受对齐模型和时间选项，输入末尾要留 300 毫秒静音。
			// MOSS-Transcribe-Diarize 加载包里的主文件，不带对齐模型，要求放宽生成上限；文字夹着时间与说话人标记，
			// 分句在 speaker_turns：S01 在 1–3 秒说前半句，S02 在 40–42 秒说后半句。
			if config.Models[0].Family == "moss_transcribe_diarize" {
				tokens, _ := strconv.Atoi(fmt.Sprint(p.Request.Options["max_tokens"]))
				if !strings.HasSuffix(config.Models[0].Path, "moss-transcribe-diarize-q8_0.gguf") || config.Models[0].Session != nil || tokens < 5120 {
					http.Error(w, "MOSS 只加载主模型，要带生成上限", http.StatusBadRequest)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"text": "[1.00][S01]今天天气真好，[3.00][40.00][S02]我们去散步吧。[42.00]", "language": "", "speaker_turns": []any{
					map[string]any{"start_sample": 16000, "end_sample": 48000, "speaker_id": "S01", "confidence": 0, "text": "今天天气真好，"},
					map[string]any{"start_sample": 640000, "end_sample": 672000, "speaker_id": "S02", "confidence": 0, "text": "我们去散步吧。"}}})
				return
			}
			if config.Models[0].Family == "confucius4_r2t2" {
				if !strings.HasSuffix(config.Models[0].Path, "r2t2-q8_0.gguf") || config.Models[0].Session != nil || p.Request.Options != nil {
					http.Error(w, "R2T2 只加载主模型，不带对齐模型和时间选项", http.StatusBadRequest)
					return
				}
				if len(b) < 44+4800*2 || strings.Trim(string(b[len(b)-4800*2:]), "\x00") != "" {
					http.Error(w, "R2T2 的输入末尾应补 300 毫秒静音", http.StatusBadRequest)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"text": RecognizedText, "language": "Chinese"})
				return
			}
			parakeet := config.Models[0].Family == "parakeet_tdt"
			if parakeet && (config.Models[0].Session != nil || p.Request.Options["clamp_timestamps_to_audio"] != nil) {
				http.Error(w, "Parakeet 不接受对齐模型和时间限制项", http.StatusBadRequest)
				return
			}
			if aligner, _ := config.Models[0].Session["qwen3_asr.forced_aligner_path"].(string); !parakeet && !strings.Contains(aligner, "qwen3-forced-aligner") {
				http.Error(w, "识别会话缺少对齐模型", http.StatusBadRequest)
				return
			}
			reply := map[string]any{"text": " " + RecognizedText + "\n", "language": "Chinese"}
			if p.Request.Options["return_timestamps"] == "true" {
				if p.Request.Options["audio_chunk_mode"] != "none" {
					http.Error(w, "带时间的识别应整段送入", http.StatusBadRequest)
					return
				}
				words := []map[string]any{}
				for _, r := range RecognizedText {
					if unicode.IsLetter(r) {
						n := len(words)
						words = append(words, map[string]any{"word": string(r), "start_sample": n * 4000, "end_sample": n*4000 + 3000})
					} else if parakeet && len(words) > 0 {
						words[len(words)-1]["word"] = words[len(words)-1]["word"].(string) + string(r)
					}
				}
				reply["words"] = words
			}
			_ = json.NewEncoder(w).Encode(reply)
			return
		}
		result := map[string]any{}
		// YuE2 精确复现：前缀必须是 token 数组、上限与前缀等长，走谱的路线还要带谱；否则拒绝。
		if prefix, ok := p.Request.Options["semantic_prefix"].(string); ok {
			var codes []int
			_, given := p.Request.Options["abc"]
			if json.Unmarshal([]byte(prefix), &codes) != nil || p.Request.Options["semantic_max_tokens"] != float64(len(codes)) || (!given && p.Request.Options["cot"] != "off") {
				http.Error(w, "语义前缀不完整", http.StatusBadRequest)
				return
			}
		}
		if p.Request.Options["export_semantic"] == true && p.Request.Options["stop_after"] != "abc" {
			result["artifacts"] = []any{map[string]any{"id": "semantic", "kind": "custom", "payload": base64.StdEncoding.EncodeToString([]byte(SemanticCodes)), "meta": map[string]string{"format": "yue2-semantic-codec"}}}
		}
		// YuE2 自己规划（cot 非 off 且未给谱）或 SheetSage2 扒谱时附带旋律谱；只出谱或扒谱时没有音频。
		_, given := p.Request.Options["abc"]
		if (p.Request.Options["cot"] != nil && p.Request.Options["cot"] != "off" && !given) || p.Request.Audio != "" {
			artifacts, _ := result["artifacts"].([]any)
			// 风格含“乱谱”时谱头缺调号，含“残谱”时某小节时值不对，模拟作曲 LoRA 强度过大时写坏的谱。
			planned := ABC
			style, _ := p.Request.Options["style"].(string)
			if strings.Contains(style, "乱谱") {
				planned = strings.Replace(ABC, "K:C\n", "", 1)
			} else if strings.Contains(style, "残谱") {
				planned = strings.Replace(ABC, "c16|", "c8|", 1)
			}
			// 接着已有的谱往下写：歌词后面带 <abc> 和开了头的谱，只返回新写的部分。
			if lyrics, _ := p.Request.Options["lyrics"].(string); strings.Contains(lyrics, "\n<abc>X:1\n") {
				planned = PassageABC
				if strings.Contains(style, "残谱") {
					planned = strings.Replace(PassageABC, "c16|", "c2|", 1)
				}
			}
			result["artifacts"] = append(artifacts, map[string]any{"id": "score", "kind": "custom", "payload": base64.StdEncoding.EncodeToString([]byte(planned)), "meta": map[string]string{"format": "abc", "truncated": "false"}})
		}
		if p.Request.Options["stop_after"] != "abc" && p.Request.Audio == "" {
			result["audio"] = base64.StdEncoding.EncodeToString(WAV())
		}
		_ = json.NewEncoder(w).Encode(result)
	})
	_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", config.Port), nil)
	os.Exit(0)
}

// HeardBeats 是模拟节拍检测的结果：每 0.6 秒一拍，共 24 拍，每三拍一小节。
func HeardBeats() string {
	beats, downbeats := []float64{}, []float64{}
	for i := range 24 {
		beats = append(beats, float64(i)*0.6)
		if i%3 == 0 {
			downbeats = append(downbeats, float64(i)*0.6)
		}
	}
	b, _ := json.Marshal(map[string]any{"beats": beats, "downbeats": downbeats})
	return string(b)
}

// SemanticCodes 是模拟引擎导出的 YuE2 语义 token。
const SemanticCodes = "[11,22,33]"

// RecognizedText 是模拟引擎识别任何声音样本得到的文字。
const RecognizedText = "今天天气真好，我们去散步吧。"

// PassageABC 是模拟 YuE2 接着已有的谱写出的一组小节；先重复的 X:1 和真模型一样。
const PassageABC = `X:1
"F"A16c16|"Am"E32|
V: Ins
Z2|
`

// ABC 是模拟引擎返回的 YuE2 旋律谱：两小节，带和弦与段落。
const ABC = `X:1
T:
M:4/4
L:1/32
Q:1/4=120
V: Vocal clef=treble name="Vocal Melody" snm="Vocal"
V: Ins clef=treble name="Ins Melody" snm="Inst."
K:C
% verse
V: Vocal
"C"E8G8c16|"G"B8G8D16|
V: Ins
Z2|
`
