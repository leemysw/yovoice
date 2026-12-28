package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/platform"
	"yovoice/internal/schema"
	"yovoice/internal/store"
	"yovoice/internal/workbench"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var version = "dev"

// audioCommands 是第一个参数为输入音频的命令。
var audioCommands = []string{"separate", "to-midi", "transcribe", "convert-voice", "relyric"}

const usage = `yovoice：独立本地语音与音乐生成，无需桌面 App。
用法：
  yovoice serve [--listen 127.0.0.1:8080] [--tls-cert FILE --tls-key FILE] [--generation-timeout 30m]
  yovoice mcp [--generation-timeout 30m]（以 stdio 提供 MCP，供本机客户端作为子进程启动）
  yovoice status [--data-dir DIR] [--json]
  yovoice setup [--backend metal|cpu|vulkan|cuda|cuda13]
  yovoice models list
  yovoice models download MODEL [--source modelscope|huggingface|mirror]
  yovoice voices list
  yovoice voices import FILE [--name NAME]
  yovoice generate --text-file FILE --reference AUDIO --output WAV
  yovoice score render|midi|from-midi FILE --output FILE、score sheets FILE --output-dir DIR（编曲与乐谱 PDF，详见 yovoice score --help）
  yovoice separate AUDIO --output-dir DIR（分成人声、鼓、贝斯、吉他、钢琴、其他六轨，需要 HTDemucs）
  yovoice to-midi AUDIO --output FILE.mid|FILE.json（转为多乐器 MIDI 或编曲乐谱，按检测到的节拍排小节，需要 MuScriptor）
    [--model ID] [--instruments acoustic_piano,electric_bass,drums] [--bpm N] [--meter N] [--fixed-tempo]
    [--quantize auto|0|1|2|3|4|6|8] [--quantize-strength 0-1] [--fill-gaps 0.25|0.5|1] [--trim-leading-bars]
  yovoice convert-voice AUDIO --reference AUDIO|--voice ID --output WAV [--seed N]（把说话录音换成参考音色，需要 CosyVoice 3）
  yovoice relyric SONG --lyrics TEXT|--lyrics-file FILE --reference AUDIO|--voice ID --reference-text TEXT --output WAV
    [--acapella] [--seed N]（按原旋律用参考音色唱新歌词并叠回伴奏，需要 YingMusic-Singer-Plus 和 BS-RoFormer；--acapella 表示录音只有人声）
  yovoice transcribe AUDIO --output FILE.srt|.vtt|.txt|.json（语音或视频转写为字幕，需要 Qwen3 ASR）
生成选项：--text TEXT（与 --text-file 二选一）、--voice ID（与 --reference 二选一）、
  --model ID、--seed N；IndexTTS：--language zh|en|ja|es|ar、--speed 1、--emotion-text TEXT。
VoxCPM2：--vox-mode design|clone|continuation、--voice-description TEXT、
  --reference-text TEXT、--guidance-scale 2、--inference-steps 10。
VoxCPM2 无参考音频默认声音设计；有参考音频默认克隆，有原文默认精细克隆。
OmniVoice：--voice-mode design|clone、--voice-description TEXT、--reference-text TEXT。
Breeze TTS 2：--voice-mode design|clone、--voice-description TEXT（克隆时为演绎指导）、
  --reference-text TEXT（克隆必填），采样参数用 --option，如 --option 'guidance_scale=3'。
Ming 3.0 TTS：--voice-mode design|clone、--voice-description TEXT（仅设计）、
  --reference-text TEXT（克隆可选），--language auto|zh|en|ja|ko|de|fr|es。
  控制方式用 --option 'template_name="ip|emotion|dialect|basic|freeform"'：ip 配 --speaker 灵小安（带情感的音色写成 灵风信_高兴），
  emotion 配 --option 'emotion="happy"'，dialect 配 'dialect="cantonese|chuanyu"'，basic 配 speed / pitch / volume，
  freeform 把 --voice-description 作为自由指令；正文里可插入 [Laughter] 等副语言标签。
Audio8 TTS：--voice-mode design|clone（design 为默认音色），克隆需 --reference-text TEXT，语言自动识别。
Fish Audio S2 Pro：同 Audio8 TTS；正文可写 [whispering]、[laughing] 等方括号指令，长文默认每段 120 字。
CosyVoice 3：必须有参考音频，--reference-text TEXT 可选（填写更像原声），--voice-description TEXT
  为演绎指导（如“请用广东话表达。”，此时不用原文），语言自动识别，语速用 --option speed=1.2。
Qwen3-TTS Base：需要参考音频，--reference-text TEXT 可选；不提供原文时仅克隆音色。
Qwen3-TTS CustomVoice：--speaker Vivian、可选 --voice-description TEXT；VoiceDesign：--voice-description TEXT。
OmniVoice / Qwen3-TTS 支持 --language；OmniVoice 支持 --speed、--guidance-scale、--inference-steps。
Kokoro：--speaker zf_xiaobei（v1.0）或 zf_001（v1.1-zh），语言随音色选择，无需参考音频。
高级选项：--option 'text_chunk_size=512'、--option 'text_chunk_mode="tag_aware"'，可重复。
音乐模型（ACE-Step、ACE Music、YuE2、MiniMax-Music3、Stable Audio）：--text 为风格描述，--lyrics TEXT 或
  --lyrics-file FILE、--instrumental 纯音乐（MiniMax-Music3 只能演唱，必须有歌词）；YuE2 可用 --abc-file FILE
  按旋律谱生成，结果 JSON 带所用的 abc 与 seed；ACE-Step 可用 --language zh 指定演唱语言；
  时长等用 --option，如 --option 'duration_seconds=60'。
  Stable Audio 音效款与 MOSS-SoundEffect 生成音效：--text 描述声音，--option 'duration_seconds=5'。
  ACE Music：https://acemusic.ai
serve 同时提供 HTTP API 与 /mcp，启动前设置至少 32 字符的 YOVOICE_API_TOKEN。
mcp 独占数据目录，无需令牌；结果返回本机 WAV 路径，upload_voice 可传本机音频路径。
所有命令支持 --data-dir DIR、--json。stdout 输出 JSON，进度写 stderr。
生成与下载阻塞至完成；Ctrl-C 取消并清理推理进程。已有输出文件不会被覆盖。
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		// 业务错误除文本外附上稳定错误码与参数，脚本据此判断原因，不必解析中文。
		out := map[string]any{"error": err.Error()}
		var ce *msg.CallError
		if errors.As(err, &ce) {
			out["code"] = ce.Code
			if len(ce.Params) > 0 {
				out["params"] = ce.Params
			}
		}
		_ = json.NewEncoder(os.Stderr).Encode(out)
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, progress io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		_, err := fmt.Fprint(out, usage)
		return err
	}
	if args[0] == "--version" {
		return json.NewEncoder(out).Encode(map[string]string{"version": version})
	}
	command := args[0]
	args = args[1:]
	if command == "score" {
		return runScore(ctx, args, out, progress)
	}
	operand := ""
	if command == "models" || command == "voices" {
		if len(args) == 0 {
			return fmt.Errorf("需要 list、download 或 import 子命令")
		}
		command += " " + args[0]
		args = args[1:]
		if command != "models list" && command != "voices list" && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			operand = args[0]
			args = args[1:]
		}
	}
	// 音频工具的第一个参数是输入文件。
	if slices.Contains(audioCommands, command) && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		operand = args[0]
		args = args[1:]
	}
	switch command {
	case "serve", "mcp", "status", "setup", "models list", "models download", "voices list", "voices import", "generate", "separate", "to-midi", "transcribe", "convert-voice", "relyric":
	default:
		return fmt.Errorf("未知命令 %q；使用 --help 查看用法", command)
	}
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(progress)
	root := fs.String("data-dir", "", "数据目录，默认与桌面应用相同（未迁移时为 ~/.yovoice）")
	fs.Bool("json", false, "JSON 输出（默认）")
	backend, source, name := "", "", ""
	address, cert, key := "", "", ""
	var generationTimeout time.Duration
	d := schema.DefaultDraft()
	d.Title = "CLI 语音"
	d.Text = ""
	d.Mode = "speaker"
	d.EmotionText = ""
	seed := int64(-1)
	nativeOptions := map[string]any{}
	emotionReference, emotionVector := "", ""
	textFile, reference, voice, output := "", "", "", ""
	var music musicFlags
	var audioTrack int
	var midiOptions schema.MidiOptions
	var midiBPM float64
	var acapella bool
	switch command {
	case "serve", "mcp":
		fs.DurationVar(&generationTimeout, "generation-timeout", 30*time.Minute, "单次生成最长时间，包含模型加载")
		if command == "serve" {
			fs.StringVar(&address, "listen", "127.0.0.1:8080", "HTTP API 监听地址")
			fs.StringVar(&cert, "tls-cert", "", "TLS 证书")
			fs.StringVar(&key, "tls-key", "", "TLS 私钥")
		}
	case "setup":
		initial := "cpu"
		if runtime.GOOS == "darwin" {
			initial = "metal"
		}
		fs.StringVar(&backend, "backend", initial, "推理设备")
	case "models download":
		fs.StringVar(&source, "source", "", "下载来源，默认使用已保存的偏好；下载成功后保存指定来源")
	case "voices import":
		fs.StringVar(&name, "name", "", "音色名称")
	case "separate":
		fs.StringVar(&output, "output-dir", "", "输出目录，在其中新建“<文件名> Stems”文件夹")
	case "to-midi":
		fs.StringVar(&output, "output", "", "输出 .mid，或 .json 编曲乐谱")
		fs.StringVar(&midiOptions.ModelID, "model", "", "MuScriptor 模型 ID，默认用装了的最大的")
		fs.Func("instruments", "只转这些乐器，逗号分隔（如 acoustic_piano,electric_bass,drums）；默认由模型判断", func(value string) error {
			midiOptions.Instruments = strings.Split(value, ",")
			return nil
		})
		midiOptions.Timing.Quantize = schema.QuantizeAuto
		fs.Func("quantize", "把音对齐到每拍几等分：auto（默认，按演奏挑）、1、2、3、4、6、8；0 保留演奏时值", func(value string) error {
			if value == "auto" {
				midiOptions.Timing.Quantize = schema.QuantizeAuto
				return nil
			}
			n, err := strconv.Atoi(value)
			midiOptions.Timing.Quantize = n
			return err
		})
		fs.Float64Var(&midiOptions.Timing.Strength, "quantize-strength", 1, "对齐力度 0–1：1 完全对齐，0.5 挪一半")
		fs.Float64Var(&midiOptions.Timing.FillGaps, "fill-gaps", 0, "把不超过这么多拍的休止并进前一个音：0.25、0.5 或 1；默认保留")
		fs.BoolVar(&midiOptions.Timing.TrimLeading, "trim-leading-bars", false, "去掉第一个音之前的空小节（乐谱不再从原曲 0 秒开始）")
		fs.BoolVar(&midiOptions.Timing.Fixed, "fixed-tempo", false, "整首用一个速度，不跟着演奏的快慢走")
		fs.IntVar(&midiOptions.Timing.Meter, "meter", 0, "每小节拍数 2–12；默认自动判断")
		fs.Float64Var(&midiBPM, "bpm", 0, "已知的歌曲速度，帮助判断是否半速或倍速")
	case "transcribe":
		fs.IntVar(&audioTrack, "audio-track", 1, "音轨序号，从 1 开始（默认第 1 条）")
		fs.StringVar(&output, "output", "", "输出 .srt、.vtt、.txt，或 .json（原文、逐词时间与字幕行）")
	case "convert-voice", "relyric":
		fs.StringVar(&reference, "reference", "", "参考音频，常见格式自动转换")
		fs.StringVar(&voice, "voice", "", "已有音色 ID")
		fs.StringVar(&output, "output", "", "输出 WAV 路径，不覆盖已有文件")
		fs.Int64Var(&seed, "seed", -1, "随机种子，-1 为自动")
		if command == "relyric" {
			fs.StringVar(&music.lyrics, "lyrics", "", "新歌词，每行一句")
			fs.StringVar(&music.lyricsFile, "lyrics-file", "", "UTF-8 歌词文件")
			fs.StringVar(&d.ReferenceText, "reference-text", "", "参考音频原文；用 --voice 时默认取音色自带的")
			fs.BoolVar(&acapella, "acapella", false, "录音里只有人声：不分离，也不叠伴奏")
		}
	case "generate":
		fs.Func("option", "模型高级选项 KEY=JSON，可重复；参数见 models list 的 generationOptions", func(value string) error {
			key, raw, ok := strings.Cut(value, "=")
			if !ok || key == "" {
				return fmt.Errorf("--option 需要 KEY=JSON")
			}
			var parsed any
			if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
				return fmt.Errorf("--option %s: %w", key, err)
			}
			nativeOptions[key] = parsed
			return nil
		})
		fs.StringVar(&d.Speaker, "speaker", "", "Qwen3 CustomVoice、Kokoro 或 Ming 3.0 TTS 内置音色 ID")
		fs.StringVar(&d.Text, "text", "", "正文")
		fs.StringVar(&textFile, "text-file", "", "UTF-8 文本文件")
		fs.StringVar(&music.lyrics, "lyrics", "", "音乐模型：歌词，可带 [Verse] 等段落标记")
		fs.StringVar(&music.lyricsFile, "lyrics-file", "", "音乐模型：UTF-8 歌词文件")
		fs.BoolVar(&music.instrumental, "instrumental", false, "音乐模型：纯音乐，不唱歌词")
		fs.StringVar(&music.abcFile, "abc-file", "", "YuE2：按这份旋律谱生成（ABC 文件）")
		fs.StringVar(&reference, "reference", "", "参考音频（1 秒到 10 分钟，超过 60 秒自动截取最清楚的一段），常见格式自动转换")
		fs.StringVar(&voice, "voice", "", "已有音色 ID")
		fs.StringVar(&output, "output", "", "输出 WAV 路径，不覆盖已有文件")
		fs.StringVar(&d.ModelID, "model", d.ModelID, "模型 ID")
		fs.StringVar(&d.Language, "language", "zh", "语言")
		fs.Float64Var(&d.Speed, "speed", 1, "语速 0.5–2")
		fs.StringVar(&d.Mode, "emotion-mode", "speaker", "IndexTTS：speaker、reference、vector、text")
		fs.StringVar(&emotionReference, "emotion-reference", "", "IndexTTS 演绎参考音频")
		fs.StringVar(&emotionVector, "emotion-vector", "", "IndexTTS 八维情绪，逗号分隔")
		fs.Float64Var(&d.EmotionStrength, "emotion-strength", d.EmotionStrength, "IndexTTS 情绪强度 0–1")
		fs.BoolVar(&d.InferEmotion, "infer-emotion", false, "从正文推断情绪")
		fs.BoolVar(&d.RandomEmotion, "random-emotion", false, "随机情绪采样")
		fs.BoolVar(&d.DoSample, "do-sample", d.DoSample, "IndexTTS 随机采样")
		fs.Float64Var(&d.Temperature, "temperature", d.Temperature, "IndexTTS 采样温度")
		fs.Float64Var(&d.TopP, "top-p", d.TopP, "IndexTTS Top P")
		fs.IntVar(&d.TopK, "top-k", d.TopK, "IndexTTS Top K")
		fs.Float64Var(&d.RepetitionPenalty, "repetition-penalty", d.RepetitionPenalty, "IndexTTS 重复惩罚")
		fs.IntVar(&d.MaxTokens, "max-tokens", d.MaxTokens, "IndexTTS 最大生成长度")
		fs.IntVar(&d.IntervalSilenceMs, "interval-silence-ms", d.IntervalSilenceMs, "IndexTTS 段间停顿毫秒")
		fs.IntVar(&d.NumBeams, "num-beams", d.NumBeams, "IndexTTS 束搜索数量")
		fs.Float64Var(&d.LengthPenalty, "length-penalty", d.LengthPenalty, "IndexTTS 长度惩罚")
		fs.StringVar(&d.EmotionText, "emotion-text", "", "IndexTTS 文字情绪指导")
		fs.StringVar(&d.VoiceMode, "voice-mode", "", "OmniVoice / Breeze TTS 2 / Ming 3.0 TTS：design 或 clone")
		fs.StringVar(&d.VoxMode, "vox-mode", "", "VoxCPM2：design、clone 或 continuation")
		fs.StringVar(&d.VoiceDescription, "voice-description", "", "VoxCPM2 / OmniVoice / Qwen3-TTS / Breeze TTS 2 / Ming 3.0 TTS 声音描述")
		fs.StringVar(&d.ReferenceText, "reference-text", "", "参考音频原文")
		fs.Float64Var(&d.GuidanceScale, "guidance-scale", 2, "VoxCPM2 引导强度")
		fs.IntVar(&d.InferenceSteps, "inference-steps", 10, "VoxCPM2 推理步数")
		fs.Int64Var(&seed, "seed", -1, "随机种子，-1 为自动")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("多余参数：%s", strings.Join(fs.Args(), " "))
	}
	if (command == "models download" || command == "voices import") && operand == "" {
		return fmt.Errorf("缺少模型 ID 或文件路径")
	}
	if slices.Contains(audioCommands, command) {
		if operand == "" {
			return fmt.Errorf("缺少音频文件路径")
		}
		ext := strings.ToLower(filepath.Ext(output))
		switch {
		case command == "separate" && output == "":
			return fmt.Errorf("请通过 --output-dir 指定输出目录")
		case command == "to-midi" && ext != ".mid" && ext != ".midi" && ext != ".json":
			return fmt.Errorf("请通过 --output 指定 .mid 或 .json 文件")
		case command == "transcribe" && ext != ".srt" && ext != ".vtt" && ext != ".txt" && ext != ".json":
			return fmt.Errorf("请通过 --output 指定 .srt、.vtt、.txt 或 .json 文件")
		case (command == "convert-voice" || command == "relyric") && ext != ".wav":
			return fmt.Errorf("请通过 --output 指定 WAV 文件")
		case (command == "convert-voice" || command == "relyric") && (reference == "") == (voice == ""):
			return fmt.Errorf("--reference 和 --voice 必须且只能指定一个")
		case command == "relyric" && (music.lyrics == "") == (music.lyricsFile == ""):
			return fmt.Errorf("--lyrics 和 --lyrics-file 必须且只能指定一个")
		case command != "separate":
			if _, err := os.Lstat(output); err == nil {
				return fmt.Errorf("输出文件已存在：%s", output)
			}
		}
		var err error
		if operand, err = filepath.Abs(operand); err != nil {
			return err
		}
		if output, err = filepath.Abs(output); err != nil {
			return err
		}
	}
	if command == "generate" {
		if (d.Text == "") == (textFile == "") {
			return fmt.Errorf("--text 和 --text-file 必须且只能指定一个")
		}
		if m, e := catalog.Lookup(d.ModelID); e == nil && catalog.IsMusic(m.Family) {
			if err := music.apply(fs, &d, m, textFile, seed, nativeOptions); err != nil {
				return err
			}
		} else {
			vox := strings.HasPrefix(d.ModelID, "voxcpm2-")
			omni := strings.HasPrefix(d.ModelID, "omnivoice-")
			qwen := strings.HasPrefix(d.ModelID, "qwen3-tts-")
			kokoro := strings.HasPrefix(d.ModelID, "kokoro-")
			breeze := strings.HasPrefix(d.ModelID, "breeze-tts-")
			ming := strings.HasPrefix(d.ModelID, "ming3-tts-")
			voxtral := strings.HasPrefix(d.ModelID, "voxtral-tts-")
			plapre := strings.HasPrefix(d.ModelID, "plapre-")
			xtts := strings.HasPrefix(d.ModelID, "xtts-v2-")
			gradium := strings.HasPrefix(d.ModelID, "gradium-phonon-")
			drama := strings.HasPrefix(d.ModelID, "fish-drama3-")
			audio8 := strings.HasPrefix(d.ModelID, "audio8-tts-")
			fish := strings.HasPrefix(d.ModelID, "fish-s2-pro-")
			cosy := strings.HasPrefix(d.ModelID, "cosyvoice3-")
			native := vox || omni || qwen || kokoro || breeze || ming || voxtral || plapre || xtts || gradium || drama || audio8 || fish || cosy
			var unsupported string
			fs.Visit(func(f *flag.Flag) {
				if f.Name == "lyrics" || f.Name == "lyrics-file" || f.Name == "instrumental" || f.Name == "abc-file" {
					unsupported = f.Name
				}
				if native {
					switch f.Name {
					case "emotion-mode", "emotion-reference", "emotion-vector", "emotion-strength", "infer-emotion", "random-emotion", "do-sample", "temperature", "top-p", "top-k", "repetition-penalty", "max-tokens", "interval-silence-ms", "num-beams", "length-penalty":
						unsupported = f.Name
					}
				}
				if (vox || kokoro || breeze || voxtral || plapre || drama || audio8 || fish || cosy) && f.Name == "language" || native && !omni && f.Name == "speed" || native && f.Name == "emotion-text" ||
					!vox && f.Name == "vox-mode" || !(vox || omni) && (f.Name == "guidance-scale" || f.Name == "inference-steps") ||
					!(strings.Contains(d.ModelID, "customvoice") || kokoro || voxtral || plapre || ming) && f.Name == "speaker" ||
					!(omni || breeze || ming || plapre || drama || audio8 || fish) && f.Name == "voice-mode" ||
					!(vox || omni || breeze || ming || cosy || strings.Contains(d.ModelID, "customvoice") || strings.Contains(d.ModelID, "voicedesign")) && f.Name == "voice-description" ||
					!(vox || omni || qwen || breeze || ming || plapre || drama || audio8 || fish || cosy) && f.Name == "reference-text" {
					unsupported = f.Name
				}
			})
			model, err := catalog.Lookup(d.ModelID)
			if err != nil {
				return fmt.Errorf("未知模型：%s", d.ModelID)
			}
			family := model.Family
			d.ModelOptions = map[string]map[string]any{family: nativeOptions}
			if omni || qwen || ming || xtts || gradium {
				d.SynthesisLanguage = "auto"
				fs.Visit(func(f *flag.Flag) {
					if f.Name == "language" {
						d.SynthesisLanguage = d.Language
					}
					if omni && f.Name == "speed" {
						d.OmniSpeed = d.Speed
					}
					if omni && f.Name == "guidance-scale" {
						nativeOptions["guidance_scale"] = d.GuidanceScale
					}
					if omni && f.Name == "inference-steps" {
						nativeOptions["num_inference_steps"] = float64(d.InferenceSteps)
					}
				})
			}
			if unsupported != "" {
				return fmt.Errorf("当前模型不支持 --%s", unsupported)
			}
			if vox && (d.GuidanceScale < 0.5 || d.InferenceSteps < 1) {
				return fmt.Errorf("引导强度需为 0.5–5，推理步数需为 1–50")
			}
			if vox && d.VoxMode == "" {
				d.VoxMode = "design"
				if reference != "" || voice != "" {
					d.VoxMode = "clone"
				}
				if d.ReferenceText != "" {
					d.VoxMode = "continuation"
				}
			}
			if (omni || breeze || ming || plapre || drama || audio8 || fish) && d.VoiceMode == "" {
				d.VoiceMode = "design"
				if reference != "" || voice != "" {
					d.VoiceMode = "clone"
				}
			}
			if omni && ((d.VoiceMode == "design" && d.ReferenceText != "") || (d.VoiceMode == "clone" && d.VoiceDescription != "")) {
				return fmt.Errorf("OmniVoice 声音设计使用 --voice-description；克隆使用参考音频和 --reference-text")
			}
			if (breeze || ming || plapre || drama || audio8 || fish) && d.VoiceMode == "design" && d.ReferenceText != "" {
				return fmt.Errorf("%s 的 --reference-text 需要 clone 模式", model.Name)
			}
			if cosy && d.VoiceDescription != "" && d.ReferenceText != "" {
				return fmt.Errorf("CosyVoice 3 按 --voice-description 演绎时不使用 --reference-text，请只填一个")
			}
			if reference != "" && voice != "" {
				return fmt.Errorf("--reference 和 --voice 只能指定一个")
			}
			if d.RequiresVoice() && reference == "" && voice == "" {
				return fmt.Errorf("当前模式需要 --reference 或 --voice")
			}
			if !d.RequiresVoice() && (reference != "" || voice != "") {
				return fmt.Errorf("当前方式不使用参考音频，请选择 clone 或 continuation")
			}
			if qwen && !d.RequiresVoice() && d.ReferenceText != "" {
				return fmt.Errorf("仅 Base 模型使用 --reference-text")
			}
			if vox && d.VoxMode != "continuation" && d.ReferenceText != "" {
				return fmt.Errorf("--reference-text 需要 continuation 模式")
			}
			if vox && d.VoxMode == "continuation" && d.VoiceDescription != "" {
				return fmt.Errorf("精细克隆不使用 --voice-description")
			}
			seedMax := int64(2147483647)
			if xtts || gradium || cosy {
				seedMax = 4294967295
			}
			if seed < -1 || seed > seedMax {
				return fmt.Errorf("随机种子必须在 0–%d 之间，或 -1 自动", seedMax)
			}
			if seed >= 0 {
				n := int(seed)
				d.Seed = &n
			}
			if textFile != "" {
				b, e := os.ReadFile(textFile)
				if e != nil {
					return e
				}
				d.Text = string(b)
			}
			count := 0
			if d.EmotionText != "" || d.InferEmotion {
				d.Mode = "text"
				count++
			}
			if emotionReference != "" {
				d.Mode = "reference"
				count++
			}
			if emotionVector != "" {
				d.Mode = "vector"
				count++
				d.Emotions = nil
				for _, item := range strings.Split(emotionVector, ",") {
					value, err := strconv.ParseFloat(strings.TrimSpace(item), 64)
					if err != nil {
						return fmt.Errorf("无效情绪向量：%w", err)
					}
					d.Emotions = append(d.Emotions, value)
				}
			}
			if count > 1 {
				return fmt.Errorf("情绪文字、向量和参考音频只能选择一种")
			}
			if !vox && !omni && !qwen && d.Mode == "reference" && emotionReference == "" {
				return fmt.Errorf("参考演绎需要 --emotion-reference")
			}
			if !vox && !omni && !qwen && d.Mode == "text" && d.EmotionText == "" && !d.InferEmotion {
				return fmt.Errorf("文字情绪需要 --emotion-text 或 --infer-emotion")
			}
		}
		if err := schema.Validate(d); err != nil {
			return err
		}
		if output == "" || !strings.EqualFold(filepath.Ext(output), ".wav") {
			return fmt.Errorf("请通过 --output 指定 WAV 文件")
		}
		if _, err := os.Lstat(output); err == nil {
			return fmt.Errorf("输出文件已存在：%s", output)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if *root == "" {
		var err error
		*root, err = defaultDataDir()
		if err != nil {
			return err
		}
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(abs, 0700); err != nil {
		return err
	}
	lock, err := platform.Lock(filepath.Join(abs, "service.lock"))
	if err != nil {
		return fmt.Errorf("数据目录正在使用，请退出 App 或指定独立 --data-dir：%w", err)
	}
	defer lock.Close()
	w, err := workbench.New(abs)
	if err != nil {
		return err
	}
	defer w.Close()
	// 启动后台操作并等待结束，进度写入 stderr。
	wait := func(start func() error) error {
		if e := start(); e != nil {
			return e
		}
		return waitOperation(ctx, w, progress, func(s schema.State) *schema.Activity { return s.Activity })
	}
	// 模型下载与导入记录在独立的 ModelActivity 中。
	waitModel := func(start func() error) error {
		if e := start(); e != nil {
			return e
		}
		return waitOperation(ctx, w, progress, func(s schema.State) *schema.Activity { return s.ModelActivity })
	}
	var result any
	switch command {
	case "serve":
		return serveAPI(ctx, w, address, os.Getenv("YOVOICE_API_TOKEN"), cert, key, generationTimeout, out)
	case "mcp":
		return serveMCP(ctx, w, generationTimeout, &mcp.StdioTransport{})
	case "status":
		result = map[string]any{"dataDirectory": abs, "state": w.Store.Read(), "engineVersion": catalog.EngineVersion, "engineMinimum": catalog.EngineMinimum, "ready": workbench.RuntimeReady(w.Store.Read())}
	case "models list":
		result = map[string]any{"catalog": catalog.Models, "installed": w.Store.Read().Models, "generationOptions": catalog.GenerationOptions}
	case "voices list":
		result = w.Store.Read().Voices
	case "voices import":
		result, err = w.ImportVoice(ctx, operand, name)
	case "setup":
		p := w.Store.Read().Preferences
		p.Backend = backend
		if err = w.SavePreferences(p); err == nil {
			err = wait(w.InstallRuntime)
		}
		result = w.Store.Read().RuntimePath
	case "models download":
		err = waitModel(func() error { return w.DownloadModelFromSource(operand, "", source) })
		if err == nil && source != "" {
			p := w.Store.Read().Preferences
			p.DownloadSource = source
			err = w.SavePreferences(p)
		}
		result = w.Store.Read().Models
	case "separate":
		if err = os.MkdirAll(output, 0755); err != nil {
			return err
		}
		var folder string
		if err = wait(func() error {
			var e error
			folder, e = w.SeparateFile(operand, output)
			return e
		}); err != nil {
			return err
		}
		files, _ := filepath.Glob(filepath.Join(folder, "*.wav"))
		result = map[string]any{"folder": folder, "files": files}
	case "transcribe":
		result, err = transcribeFile(ctx, w, operand, output, audioTrack, wait)
	case "convert-voice", "relyric":
		request := workbench.AdaptRequest{VoiceID: voice, Name: filepath.Base(operand), Lyrics: music.lyrics, ReferenceText: d.ReferenceText, Acapella: acapella}
		if music.lyricsFile != "" {
			b, e := os.ReadFile(music.lyricsFile)
			if e != nil {
				return e
			}
			request.Lyrics = string(b)
		}
		if seed >= 0 {
			value := int(seed)
			request.Seed = &value
		}
		if reference != "" {
			v, e := w.ImportVoice(ctx, reference, "")
			if e != nil {
				return e
			}
			request.VoiceID = v.ID
		}
		input, e := os.Open(operand)
		if e != nil {
			return e
		}
		defer input.Close()
		run := w.ConvertVoice
		if command == "relyric" {
			run = w.Relyric
		}
		if err = wait(func() error { return run(request, input) }); err != nil {
			return err
		}
		g := w.Store.Read().History[0]
		path, e := w.MediaFile("outputs", g.ID)
		if e != nil {
			return e
		}
		if err = copyOutput(path, output); err != nil {
			return err
		}
		result = map[string]any{"id": g.ID, "path": output, "duration": g.Duration, "voice": request.VoiceID, "seed": *g.Seed}
	case "to-midi":
		if !midiOptions.Valid() || midiBPM != 0 && (midiBPM < 30 || midiBPM > 300) {
			return fmt.Errorf("--instruments、--quantize、--quantize-strength、--fill-gaps、--meter 或 --bpm 不正确，乐器可选：%s", strings.Join(schema.MidiInstruments, ","))
		}
		if err = wait(func() error { return w.TranscribeMIDIFile(operand, output, midiOptions, midiBPM) }); err != nil {
			return err
		}
		result = map[string]any{"path": output}
	case "generate":
		if reference != "" {
			var v schema.Voice
			v, err = w.ImportVoice(ctx, reference, "")
			if err != nil {
				return err
			}
			voice = v.ID
		}
		if emotionReference != "" {
			v, e := w.ImportVoice(ctx, emotionReference, "")
			if e != nil {
				return e
			}
			d.EmotionVoiceID = &v.ID
		}
		if voice != "" {
			d.VoiceID = &voice
		}
		if err = wait(func() error { return w.Generate(d) }); err != nil {
			return err
		}
		history := w.Store.Read().History
		if len(history) == 0 || history[0].Settings.ID != d.ID {
			return fmt.Errorf("生成结果未找到")
		}
		g := history[0]
		var path string
		path, err = w.MediaFile("outputs", g.ID)
		if err != nil {
			return err
		}
		output, err = filepath.Abs(output)
		if err != nil {
			return err
		}
		if err = copyOutput(path, output); err != nil {
			return err
		}
		r := map[string]any{"id": g.ID, "path": output, "duration": g.Duration, "model": d.ModelID, "voice": voice}
		// 返回实际种子与 YuE2 所用旋律谱，便于复现或改谱后用 --abc-file 再生成。
		if g.Seed != nil {
			r["seed"] = *g.Seed
		}
		if g.Settings.Abc != "" {
			r["abc"] = g.Settings.Abc
		}
		result = r
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}

// 订阅前后都读取状态，避免短任务结束时丢失通知；取消会等待核心收尾。
// defaultDataDir 返回与桌面应用相同的数据目录：在“设置 › 存储”迁移过数据目录时使用迁移后的位置，
// 否则为 ~/.yovoice。迁移后旧目录会被删除，命令行若仍用旧路径会在空目录中重新开始。
func defaultDataDir() (string, error) {
	if cfg, err := store.ReadConfig(); err == nil && cfg.DataPath != "" {
		return cfg.DataPath, nil
	}
	return store.DefaultDirectory()
}

func waitOperation(ctx context.Context, w *workbench.Workbench, out io.Writer, activity func(schema.State) *schema.Activity) error {
	events, unsubscribe := w.Store.Subscribe()
	defer unsubscribe()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last := ""
	for {
		if err := ctx.Err(); err != nil {
			w.Close()
			return err
		}
		a := activity(w.Store.Read())
		if a == nil {
			return fmt.Errorf("操作未启动")
		}
		message := fmt.Sprintf("%s (%d/%d)", a.Code, a.Received, a.Total)
		if message != last {
			fmt.Fprintln(out, message)
			last = message
		}
		switch a.Status {
		case "completed":
			return nil
		case "failed":
			if a.ErrorCode != nil {
				return msg.Err(*a.ErrorCode, a.ErrorParams)
			}
			return fmt.Errorf("操作失败")
		case "cancelled":
			return context.Canceled
		case "running":
		default:
			return fmt.Errorf("操作已中断：%s", a.Status)
		}
		select {
		case <-ctx.Done():
		case <-events:
		case <-ticker.C:
		}
	}
}

func copyOutput(source, destination string) (err error) {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	if err = os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(destination)
		}
	}()
	_, err = io.Copy(output, input)
	closeErr := output.Close()
	if err == nil {
		err = closeErr
	}
	return err
}
