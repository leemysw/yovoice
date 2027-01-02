// Package schema 定义持久化的作品、角色、素材与偏好结构，以及与存储无关的校验规则。
package schema

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
	"yovoice/internal/msg"
)

func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func ValidID(id string) bool { b, e := hex.DecodeString(id); return e == nil && len(b) == 16 }

// RuntimeSettings 按作品保存的运行方式：目前只有是否边生成边试听。
type RuntimeSettings struct {
	Streaming bool `json:"streaming,omitempty"`
}

// EngineSettings 是本机推理引擎的运行参数，保存在偏好里，对所有模型生效；为 0 或未设置的字段沿用引擎默认值。
// Session 的键带模型族前缀（如 index_tts2.mem_saver），只传给对应模型族。
type EngineSettings struct {
	Threads           int            `json:"threads,omitempty"`
	Device            int            `json:"device,omitempty"`
	IdleUnloadSeconds *int           `json:"idleUnloadSeconds,omitempty"`
	Session           map[string]any `json:"session,omitempty"`
}

type SynthesisSettings struct {
	Runtime           *RuntimeSettings          `json:"runtime,omitempty"`
	ModelOptions      map[string]map[string]any `json:"modelOptions,omitempty"`
	Speaker           string                    `json:"speaker,omitempty"`
	SynthesisLanguage string                    `json:"synthesisLanguage,omitempty"`
	OmniSpeed         float64                   `json:"omniSpeed,omitempty"`
	// 音乐作品中 Text 是风格描述，歌词单独保存；纯音乐时保留歌词但不演唱。
	Lyrics       string `json:"lyrics,omitempty"`
	Instrumental bool   `json:"instrumental,omitempty"`
	// Abc 是 YuE2 的旋律谱（受限 ABC 方言）：有谱时按谱演唱，随版本快照一起保存。
	Abc string `json:"abc,omitempty"`
	// SourceGenerationID 是 Stable Audio 改编（edit 选项）时作为起点的版本，必须是同一作品已生成的音频。
	SourceGenerationID string `json:"sourceGenerationId,omitempty"`

	VoiceMode         string    `json:"voiceMode"`
	VoxMode           string    `json:"voxMode"`
	VoiceDescription  string    `json:"voiceDescription"`
	ReferenceText     string    `json:"referenceText"`
	GuidanceScale     float64   `json:"guidanceScale"`
	InferenceSteps    int       `json:"inferenceSteps"`
	ModelID           string    `json:"modelId"`
	VoiceID           *string   `json:"voiceId"`
	Mode              string    `json:"mode"`
	EmotionVoiceID    *string   `json:"emotionVoiceId"`
	EmotionText       string    `json:"emotionText"`
	InferEmotion      bool      `json:"inferEmotion"`
	EmotionStrength   float64   `json:"emotionStrength"`
	Emotions          []float64 `json:"emotions"`
	RandomEmotion     bool      `json:"randomEmotion"`
	Language          string    `json:"language"`
	Speed             float64   `json:"speed"`
	Temperature       float64   `json:"temperature"`
	TopP              float64   `json:"topP"`
	TopK              int       `json:"topK"`
	RepetitionPenalty float64   `json:"repetitionPenalty"`
	MaxTokens         int       `json:"maxTokens"`
	IntervalSilenceMs int       `json:"intervalSilenceMs"`
	DoSample          bool      `json:"doSample"`
	NumBeams          int       `json:"numBeams"`
	LengthPenalty     float64   `json:"lengthPenalty"`
	Seed              *int      `json:"seed"`
}

type SubtitleSpeaker struct {
	ID          string             `json:"id"`
	SourceName  string             `json:"sourceName"`
	CharacterID string             `json:"characterId,omitempty"`
	Settings    *SynthesisSettings `json:"settings,omitempty"`
}
type CharacterPerformance struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Settings SynthesisSettings `json:"settings"`
}

type SubtitleCue struct {
	Performance *CharacterPerformance `json:"performance,omitempty"`
	ID          string                `json:"id,omitempty"`
	Start       int64                 `json:"start"`
	End         int64                 `json:"end"`
	Text        string                `json:"text"`
	SpeakerID   string                `json:"speakerId"`
}
type SubtitleDocument struct {
	Speakers []SubtitleSpeaker `json:"speakers"`
	Cues     []SubtitleCue     `json:"cues"`
}
type AudioClip struct {
	GainDB       float64 `json:"gainDb,omitempty"`
	FadeIn       float64 `json:"fadeIn,omitempty"`
	FadeOut      float64 `json:"fadeOut,omitempty"`
	ID           string  `json:"id"`
	GenerationID string  `json:"generationId,omitempty"`
	AssetID      string  `json:"assetId,omitempty"`
	Start        float64 `json:"start"`
	Offset       float64 `json:"offset"`
	Duration     float64 `json:"duration"`
}
type AudioLane struct {
	Solo   bool        `json:"solo,omitempty"`
	Locked bool        `json:"locked,omitempty"`
	GainDB float64     `json:"gainDb,omitempty"`
	DuckDB float64     `json:"duckDb,omitempty"`
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Muted  bool        `json:"muted"`
	Clips  []AudioClip `json:"clips"`
}
type AudioAsset struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	FileName string  `json:"fileName"`
	Duration float64 `json:"duration"`
}
type AudioMarker struct {
	ID   string  `json:"id"`
	Time float64 `json:"time"`
	Name string  `json:"name"`
}
type AudioTimeline struct {
	Markers             []AudioMarker `json:"markers,omitempty"`
	RegenerateMode      string        `json:"regenerateMode,omitempty"`
	Assets              []AudioAsset  `json:"assets,omitempty"`
	Tracks              []AudioLane   `json:"tracks"`
	AcceptedGenerations []string      `json:"acceptedGenerations,omitempty"`
}
type Draft struct {
	Performance *CharacterPerformance `json:"performance,omitempty"`
	SynthesisSettings
	Kind        string            `json:"kind,omitempty"`
	CharacterID string            `json:"characterId,omitempty"`
	CreatedAt   *time.Time        `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time        `json:"updatedAt,omitempty"`
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Text        string            `json:"text"`
	Subtitles   *SubtitleDocument `json:"subtitles,omitempty"`
	Timeline    *AudioTimeline    `json:"timeline,omitempty"`
	// Score 仅编曲作品使用，ModelID 指向渲染所用的音色库。
	Score *Score `json:"score,omitempty"`
	// Transcription 只在从歌曲转为 MIDI 新建的编曲作品上，由服务端写入，保存作品时沿用已存的值。
	Transcription *ScoreTranscription `json:"transcription,omitempty"`
}

func DefaultDraft() Draft {
	return Draft{ID: NewID(), Title: "清晨旁白", Text: "清晨的阳光穿过窗帘，\n房间渐渐明亮起来。\n\n给自己倒一杯热茶，\n让思绪在片刻的安静里慢下来。\n\n今天，我们从一个好声音开始。", SynthesisSettings: SynthesisSettings{ModelID: "index-2.5-q8", Mode: "text", EmotionText: "温柔、平静，像是在和熟悉的人说话。", EmotionStrength: .6, Emotions: []float64{0, 0, 0, 0, 0, 0, 0, .5}, Language: "zh", Speed: 1, Temperature: .8, TopP: .8, TopK: 30, RepetitionPenalty: 10, MaxTokens: 1500, IntervalSilenceMs: 200, DoSample: true, NumBeams: 3}}
}

type CharacterPreview struct {
	ID       string            `json:"id"`
	FileName string            `json:"fileName"`
	Duration float64           `json:"duration"`
	Settings SynthesisSettings `json:"settings"`
	Text     string            `json:"text"`
}

type Character struct {
	Performances []CharacterPerformance `json:"performances,omitempty"`
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Settings     SynthesisSettings      `json:"settings"`
	DemoText     string                 `json:"demoText"`
	Preview      *CharacterPreview      `json:"preview,omitempty"`
	CreatedAt    time.Time              `json:"createdAt"`
	UpdatedAt    time.Time              `json:"updatedAt"`
}

type Voice struct {
	ReferenceText      string  `json:"referenceText,omitempty"`
	Source             string  `json:"source,omitempty"`
	SourceGenerationID string  `json:"sourceGenerationId,omitempty"`
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	FileName           string  `json:"fileName"`
	Duration           float64 `json:"duration"`
	// Excerpt 记录导入的录音过长时自动截取的片段。
	Excerpt *VoiceExcerpt `json:"excerpt,omitempty"`
}

// VoiceExcerpt 是从较长录音里自动挑出的参考片段：Start/End 为片段在原录音里的秒数，Total 为原录音时长。
type VoiceExcerpt struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Total float64 `json:"total"`
}

// ModelDownload 记录未完成的下载。文件写在专用目录，提交前不会成为已安装模型。
type ModelDownload struct {
	Version   string `json:"version"`
	Directory string `json:"directory"`
	Token     string `json:"token"`
	Received  int64  `json:"received"`
	Total     int64  `json:"total"`
	// Status 为 running、queued、paused 或 failed；queued 表示等前一个下载结束后自动开始。
	Status string `json:"status"`
}

type InstalledModel struct {
	ID      string `json:"id"`
	Path    string `json:"path"`
	Managed bool   `json:"managed"`
	SHA256  string `json:"sha256,omitempty"`
	// Pinned 表示用户主动换到了旧版本，目录里有新版本时不再提示更新。
	Pinned bool `json:"pinned,omitempty"`
	// Converted 是本机转换产生的托管成品，不参与目录版本下载和更新。
	Converted bool `json:"converted"`
}
type Generation struct {
	ID        string             `json:"id"`
	Title     string             `json:"title"`
	FileName  string             `json:"fileName"`
	CreatedAt time.Time          `json:"createdAt"`
	Duration  float64            `json:"duration"`
	Settings  Draft              `json:"settings"`
	Segment   *GenerationSegment `json:"segment,omitempty"`
	// LyricTimes 是播放页校准的歌词时间：按顺序记录每一行（含器乐段落）的开始秒数。
	LyricTimes []float64 `json:"lyricTimes,omitempty"`
	// Gene 是整首歌从头到尾的响度起伏（96 个十六进制字符），封面照着它画；第一次显示封面时才算，算不出来时为空。
	Gene string `json:"gene,omitempty"`
	// LyricWords 是强制对齐得到的逐字时间，按歌词顺序排列；与 LyricTimes 只保留较新的一份。
	LyricWords []LyricWord `json:"lyricWords,omitempty"`
	// TextWords 是语音版本的正文对齐到音频上的逐字时间，用于导出字幕；歌曲、音效与编曲版本没有。
	TextWords []LyricWord `json:"textWords,omitempty"`
	// Check 是生成后对音频的测量体检；导入旧版本或文件丢失时为空。
	Check *AudioCheck `json:"check,omitempty"`
	// Seed 是这一版实际用的种子；作品设置里的种子为空（自动）时也记下，局部重唱靠它重现没改的部分。
	Seed *int `json:"seed,omitempty"`
	// StemOf 是分轨结果出自的版本 ID，Stem 是分轨名（drums、bass、other、vocals、guitar、piano）；普通版本为空。
	StemOf string `json:"stemOf,omitempty"`
	Stem   string `json:"stem,omitempty"`
	// PatchOf 是局部重唱所改的原版本 ID，PatchBars 是重唱的小节范围（1 起，含两端）；普通版本为空。
	PatchOf   string `json:"patchOf,omitempty"`
	PatchBars []int  `json:"patchBars,omitempty"`
	// Semantic 表示这一版旁边存了 YuE2 的语义 token（outputs 里同名加 .semantic.json），可以精确复现。
	Semantic bool `json:"semantic,omitempty"`
	// ReplayOf 是精确复现所依据的版本 ID：作曲与唱法相同，只换了渲染的种子或步数；普通版本为空。
	ReplayOf string `json:"replayOf,omitempty"`
	// Adapted 表示这一版由现成音频处理得来：voice 是换音色，lyrics 是改词换唱；AdaptedFrom 是所用的版本 ID，用的是上传的录音时为空。
	// Settings 沿用所属作品的，只把音色和歌词换成这次用的，其中的模型仍是作品的模型；AdaptedModel 才是实际唱出、念出这一版的模型。
	Adapted      string `json:"adapted,omitempty"`
	AdaptedFrom  string `json:"adaptedFrom,omitempty"`
	AdaptedModel string `json:"adaptedModel,omitempty"`
}

// AudioCheck 是不用模型的音频体检：整体响度、真峰值与发现的问题。
type AudioCheck struct {
	Loudness float64      `json:"loudness"` // LUFS，静音为 -70
	Peak     float64      `json:"peak"`     // 真峰值 dBTP
	Issues   []AudioIssue `json:"issues,omitempty"`
}

// AudioIssue 是体检发现的一处问题，At/End 为秒。Code：
// clipping 削波（爆音），clicks 咔哒声，cutoff 结尾被截断，silence 长时间静音，silent 整段几乎无声，quiet 音量过小，dc 直流偏移。
type AudioIssue struct {
	Code  string  `json:"code"`
	At    float64 `json:"at"`
	End   float64 `json:"end,omitempty"`
	Count int     `json:"count,omitempty"`
}

// LyricWord 是对齐到音频上的一个字（拉丁文为一个词），时间以秒计。
type LyricWord struct {
	Word  string  `json:"word"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// GenerationSegment 保留单句来源；剪辑与原音频通过生成版本关联。
type GenerationSegment struct {
	Placement    string `json:"placement,omitempty"`
	CueID        string `json:"cueId"`
	SpeakerID    string `json:"speakerId"`
	SpeakerName  string `json:"speakerName"`
	BatchID      string `json:"batchId"`
	Index        int    `json:"index"`
	TargetClipID string `json:"targetClipId,omitempty"`
}
type Activity struct {
	CueID       string `json:"cueId,omitempty"`
	ProjectID   string `json:"projectId,omitempty"`
	CharacterID string `json:"characterId,omitempty"`
	RequestID   string `json:"requestId,omitempty"`
	Kind        string `json:"kind"`
	// Task 区分同一类操作里的具体任务：melody 为出谱或扒谱，界面据此在旋律谱区域显示进度；align 为歌词对齐，在播放页显示；
	// recognize 为识别声音样本的参考文本，在参考文本输入框旁显示；transcribe 为转写页转写音频；caption 为给语音版本对齐字幕时间。
	Task        string     `json:"task,omitempty"`
	Code        msg.Code   `json:"code"`
	Params      msg.Params `json:"params"`
	Status      string     `json:"status"`
	Received    int64      `json:"received"`
	Total       int64      `json:"total"`
	ErrorCode   *msg.Code  `json:"errorCode"`
	ErrorParams msg.Params `json:"errorParams"`
	ModelID     *string    `json:"modelId"`
	StartedAt   time.Time  `json:"startedAt"`
}

// UiLocale is the persisted interface language. Distinct from Draft.Language (TTS).
type UiLocale string

const (
	UiLocaleZhCN UiLocale = "zh-CN"
	UiLocaleEn   UiLocale = "en"
)

// UiLocaleNames 列出支持的界面语言及其英文名（写进 AI 提示词），与 web/src/shared/i18n/locale.ts 一致。
var UiLocaleNames = map[UiLocale]string{
	UiLocaleZhCN: "Simplified Chinese",
	"zh-TW":      "Traditional Chinese",
	UiLocaleEn:   "English",
	"ja":         "Japanese",
	"ko":         "Korean",
	"es":         "Spanish",
	"fr":         "French",
	"de":         "German",
	"pt-BR":      "Brazilian Portuguese",
	"ru":         "Russian",
	"it":         "Italian",
	"vi":         "Vietnamese",
}

func ParseUiLocale(raw string) (UiLocale, error) {
	if _, ok := UiLocaleNames[UiLocale(raw)]; !ok {
		return "", fmt.Errorf("unsupported uiLocale %q", raw)
	}
	return UiLocale(raw), nil
}

type Preferences struct {
	ProxyURL       string `json:"proxyURL,omitempty"`
	ProxyEnabled   *bool  `json:"proxyEnabled,omitempty"`
	DownloadSource string `json:"downloadSource"`
	Backend        string `json:"backend"`
	// PerformanceFirst 在支持的 CUDA 模型上启用高性能会话模式，以更多显存换取生成速度。
	PerformanceFirst bool     `json:"performanceFirst,omitempty"`
	ModelDirectory   *string  `json:"modelDirectory"`
	UiLocale         UiLocale `json:"uiLocale"`
	// IntroSeen 表示已看过首次启动的开场画面，之后启动只显示简短的加载动画。
	IntroSeen bool `json:"introSeen,omitempty"`
	// TourSeen 表示已看过或跳过首次进入主界面的功能引导。
	TourSeen bool `json:"tourSeen,omitempty"`
	// AssistantQuiet 关闭助手的主动提示（生成完成、失败等时刻在角落出现的气泡）。
	AssistantQuiet bool `json:"assistantQuiet,omitempty"`
	// HiddenFeatures 是在设置中隐藏的功能入口（见 OptionalFeatures），为空时全部显示。
	HiddenFeatures []string `json:"hiddenFeatures,omitempty"`
	// Theme 是界面主题（见 Themes），为空时跟随系统外观。
	Theme string `json:"theme,omitempty"`
	// ReduceMotion 减弱界面动效（设置 › 外观）：换页、页头的画和各处动画直接落到终点；关闭时仍跟随系统的“减弱动态效果”。
	ReduceMotion bool `json:"reduceMotion,omitempty"`
	// Engine 是推理引擎的运行参数（设置 › 推理引擎 › 高级运行参数），为空时全部沿用默认值。
	Engine *EngineSettings `json:"engine,omitempty"`
	// Transcribe 是语音转写的限制与断句参数（设置 › 语音转写），为空时全部沿用默认值。
	Transcribe *TranscribeSettings `json:"transcribe,omitempty"`
	// RecognizeModel 是转写和识别参考文本用的语音识别模型（设置 › 模型 › 语音识别模型），为空或已移除时按默认顺序取已安装的。
	RecognizeModel string `json:"recognizeModel,omitempty"`
	// AlignSeparator 是歌词对齐时分离人声用的模型（设置 › 模型 › 音乐模型）：为空用对齐包里的 BS-RoFormer，人声最干净；
	// htdemucs 用已下载的 HTDemucs 6-stem，快很多，人声没那么干净。选了 HTDemucs 但它已移除时退回 BS-RoFormer。
	AlignSeparator string `json:"alignSeparator,omitempty"`
	// Hotkeys 是改过的快捷键与快捷键开关（设置 › 快捷键），为空时全部沿用默认值。
	Hotkeys *HotkeySettings `json:"hotkeys,omitempty"`
}

// OptionalFeatures 是可在设置中隐藏的功能：故事配音、音乐生成（含编曲）、社区音乐、语音转写与 Ocho 助手。
// 社区音乐只隐藏浏览社区歌曲的入口；音乐生成隐藏时它也一并隐藏。
var OptionalFeatures = []string{"story", "music", "community", "transcribe", "assistant"}

// Themes 是可选的界面主题：纸白、夜墨、青岸、宣纸、苔绿、深海，与 web/src/shared/workbench/types.ts 的 appThemes 一致。
var Themes = []string{"paper", "ink", "lagoon", "sand", "sage", "abyss"}

type State struct {
	// RuntimeOptions 来自所选引擎的模型清单，运行时重新读取，不写入状态数据库。
	RuntimeOptions        map[string][]string `json:"runtimeOptions,omitempty"`
	RuntimeModes          map[string][]string `json:"runtimeModes,omitempty"`
	RuntimeSessionOptions map[string][]string `json:"runtimeSessionOptions,omitempty"`
	Characters            []Character         `json:"characters"`
	Previews              []CharacterPreview  `json:"previews"`
	Drafts                []Draft             `json:"drafts"`
	Voices                []Voice             `json:"voices"`
	Models                []InstalledModel    `json:"models"`
	History               []Generation        `json:"history"`
	Preferences           Preferences         `json:"preferences"`
	RuntimePath           *string             `json:"runtimePath"`
	RuntimeBackend        *string             `json:"runtimeBackend"`
	RuntimeVersion        *string             `json:"runtimeVersion"`
	// Runtimes 按后端记录下载安装的内核，切换计算设备后再切回时直接复用。
	Runtimes map[string]InstalledRuntime `json:"runtimes,omitempty"`
	// GPU 是推理内核上次报告的显存，用于提醒模型装不下；运行时读取，不写入状态数据库。
	GPU      *GPUMemory `json:"gpu,omitempty"`
	Activity *Activity  `json:"activity"`
	// ModelActivity 是模型下载或导入：不占用推理引擎，与 Activity 中的生成等操作同时进行。
	ModelActivity  *Activity                `json:"modelActivity"`
	ModelDownloads map[string]ModelDownload `json:"modelDownloads,omitempty"`
	// QueuedPacks 是排队等下载的风格包，按加入顺序；只在本次运行里有效，不写入数据库。
	QueuedPacks []string `json:"queuedPacks,omitempty"`
	// AIProviders 为可选的大模型服务，AIProviderID 指向当前使用的服务。
	AIProviders  []AIProvider `json:"aiProviders,omitempty"`
	AIProviderID string       `json:"aiProviderID,omitempty"`
	AITask       *AITask      `json:"aiTask,omitempty"`
	// Melody 是最近一次出谱或扒谱的结果，等界面填入作品；只属于本次会话。
	Melody *MelodyResult `json:"melody,omitempty"`
	// MidiImport 是最近一次从版本扒出 MIDI 新建的编曲作品，等界面打开；只属于本次会话。
	MidiImport *MidiImport `json:"midiImport,omitempty"`
	// Transcript 是最近一次识别声音样本得到的参考文本，等界面填入；只属于本次会话。
	Transcript *TranscriptResult `json:"transcript,omitempty"`
	// Transcripts 是转写页保存的转写记录，新的在前；逐词时间与字幕内容在 outputs 目录的文件里，不随状态广播。
	Transcripts []Transcript `json:"transcripts,omitempty"`
	// AssistantSessions 是助手会话的持久化记录；AssistantLive 只随状态广播（进行中的一轮与界面事件）。
	AssistantSessions *AssistantSessions `json:"assistantSessions,omitempty"`
	AssistantLive     *AssistantLive     `json:"assistantLive,omitempty"`
	// AssistantMemory 是助手记住的用户偏好，所有会话共用。
	AssistantMemory []AssistantMemo `json:"assistantMemory,omitempty"`
	// Community 是社区账号与进行中的登录、分享；只属于本次会话。
	Community *CommunityState `json:"community,omitempty"`
}

// GPUMemory 是某个后端下一块显卡的显存字节数，目前只有 CUDA 内核会报告。
type GPUMemory struct {
	Backend string `json:"backend"`
	Device  int    `json:"device"`
	Bytes   int64  `json:"bytes"`
}

// MidiImport 记录转为 MIDI 新建的编曲作品：ProjectID 是新作品，SourceID 是来源版本。
type MidiImport struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	SourceID  string `json:"sourceId"`
}

// MelodyResult 是引擎写出的旋律谱：Source 为 plan（YuE2 按歌词出谱）、cover（从歌曲扒谱）
// 或 passage（只重写了第 From–To 小节，其余照旧；Abc 是改好的整份谱）。
type MelodyResult struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	Source    string    `json:"source"`
	Abc       string    `json:"abc"`
	Truncated bool      `json:"truncated,omitempty"`
	From      int       `json:"from,omitempty"`
	To        int       `json:"to,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// TranscriptResult 是识别声音样本得到的文字，VoiceID 指向样本；Language 是模型判断的语言（如 Chinese），可能为空。
type TranscriptResult struct {
	ID        string    `json:"id"`
	VoiceID   string    `json:"voiceId"`
	Text      string    `json:"text"`
	Language  string    `json:"language,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// Transcript 是转写页保存的一次转写。FileName 是 outputs 目录里的字幕文件（TranscriptContent）；
// AudioFile 是同目录里保存的原音频，用来边听边改，格式无法识别时为空。Name 为空时界面显示默认名。
type Transcript struct {
	ID        string  `json:"id"`
	Name      string  `json:"name,omitempty"`
	Language  string  `json:"language,omitempty"`
	Duration  float64 `json:"duration"`
	FileName  string  `json:"fileName"`
	AudioFile string  `json:"audioFile,omitempty"`
	// VideoFile 是输入带视频画面、且容器是界面能直接播放的格式（mp4、m4v、mov、webm）时，
	// 保存在同目录里的原始视频，供转写编辑页预览；其他输入为空。
	VideoFile string `json:"videoFile,omitempty"`
	// Excerpt 是字幕开头的一小段，列表里展示，免得为显示摘录读取字幕文件。
	Excerpt   string     `json:"excerpt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// TranscriptContent 是字幕文件的内容：Text 与 Words 是识别出的原文和逐词时间，之后不再改动；
// Captions 是编辑过的字幕，还没编辑时为 null，由界面按逐词时间分行；全部删掉时是空列表。
type TranscriptContent struct {
	Text     string              `json:"text"`
	Words    []LyricWord         `json:"words"`
	Captions []TranscriptCaption `json:"captions"`
	// Speakers 只在用区分说话人的模型转写时有：各句的说话人与起止时间，读取时据此给字幕行标上说话人。
	Speakers []TranscriptTurn `json:"speakers,omitempty"`
}

// TranscriptCaption 是一行字幕，时间以秒计；Speaker 是模型给的说话人编号（如 S01），没有区分说话人时为空。
type TranscriptCaption struct {
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Text    string  `json:"text"`
	Speaker string  `json:"speaker,omitempty"`
}

// TranscriptTurn 是一位说话人连续说的一句的起止时间（秒）。
type TranscriptTurn struct {
	Speaker string  `json:"speaker"`
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
}

// TurnSpeaker 返回与 start–end 重叠最多的那句的说话人；都不重叠时为空。
func TurnSpeaker(turns []TranscriptTurn, start, end float64) string {
	speaker, best := "", 0.0
	for _, t := range turns {
		if overlap := min(end, t.End) - max(start, t.Start); overlap > best {
			speaker, best = t.Speaker, overlap
		}
	}
	return speaker
}

type InstalledRuntime struct {
	Path    string `json:"path"`
	Version string `json:"version"`
}

func DefaultState() State {
	return State{Characters: []Character{}, Previews: []CharacterPreview{}, Drafts: []Draft{DefaultDraft()}, Voices: []Voice{}, Models: []InstalledModel{}, History: []Generation{}, Preferences: Preferences{DownloadSource: "modelscope", Backend: "cpu"}}
}
