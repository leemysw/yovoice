# 转写、分轨、转 MIDI、换音色与改词换唱

这几个命令处理本机已有的音频或视频，输入支持 WAV、MP3、M4A/AAC、FLAC、OGG/Opus、AIFF、WMA、WebM、MOV 等常见格式，格式自动转换。和 `generate` 一样阻塞到完成，进度在 stderr，结果 JSON 在 stdout，不覆盖已有文件。先用 `yovoice models list --json` 确认对应模型已安装，没有时先下载。

| 命令 | 需要的模型 | 输入上限 |
| --- | --- | --- |
| `transcribe` | `qwen3-asr-0.6b-q8`（约 2.3 GB）、`qwen3-asr-1.7b-q8`（约 3.6 GB）、`confucius4-r2t2-q8`（约 3.6 GB）、`parakeet-tdt-0.6b-v3-q8`（约 0.9 GB，只支持欧洲语言）或 `moss-transcribe-diarize-q8`（约 2.3 GB，50 多种语言，字幕每行标出说话人 S01、S02……），装一个即可 | 默认 4 GB、60 分钟，可在 App“设置 › 常规 › 语音转写”调整 |
| `separate` | `htdemucs-6stems-q8`（42 MB）；另装 `bs-roformer-q8`（173 MB）时人声更干净 | 10 分钟 |
| `to-midi` | `muscriptor-small-f32`（412 MB）、`muscriptor-medium-f32`（1.2 GB）或 `muscriptor-large-f32`（5.5 GB），越大越准越慢，装一个即可；另装 `beat-this-small-f32`（8 MB）或 `beat-this-f32`（81 MB）时节拍和小节更准 | 10 分钟 |
| `convert-voice` | `cosyvoice3-0.5b-q8`（2.3 GB） | 10 分钟 |
| `relyric` | `yingmusic-singer-plus-q8`（1.6 GB）加 `bs-roformer-q8`（173 MB） | 歌曲加参考音频共 185 秒 |

## 语音转写为字幕

```sh
yovoice models download qwen3-asr-0.6b-q8
yovoice transcribe interview.mp4 --output interview.srt --json
```

- 输出扩展名决定格式：`.srt`、`.vtt`、`.txt`（每行一句），`.json`（原文 `text`、逐词时间 `words`、字幕行 `captions`）。
- 断句沿用 App 的转写设置（每行字数、每行时长、停顿换行）。结果 JSON 带 `text`（整段原文）、`language`、`lines`、`duration`。
- 转写同时保存为一份转写记录，用户可以在 App 的“语音转写”里继续编辑、试听和导出；结果 JSON 的 `id` 就是这份记录。
- 识别结果可能有错字或断句不准，交付时提醒用户校对，不宣称逐字准确。

## 分成六轨

```sh
yovoice models download htdemucs-6stems-q8
yovoice separate song.mp3 --output-dir stems --json
```

在 `--output-dir` 下新建“<文件名> Stems”文件夹，写入 `00 Mix`、`01 Vocals`、`02 Drums`、`03 Bass`、`04 Guitar`、`05 Piano`、`06 Other` 七个同长度 WAV，直接拖进 DAW 即对齐。各轨相加即原曲：没归到任何一轨的声音都在 Other 里。结果 JSON 的 `folder` 是文件夹，`files` 列出各个文件。

## 转为 MIDI 或乐谱

```sh
yovoice models download muscriptor-small-f32
yovoice to-midi song.mp3 --output song.mid --json
yovoice to-midi song.mp3 --output song.json --json
```

`.mid` 是多乐器 MIDI（含鼓）；`.json` 是编曲乐谱，可以按[编曲参考](score.md)修改，再用 `yovoice score render` 渲染。小节按从音符里找出的节拍、拍号排好，歌曲忽快忽慢时带分段速度，`key` 是检测到的调性。扒出的音符是近似结果，复杂编配会有遗漏或错音。

- 装了几个 MuScriptor 时默认用最大的，`--model muscriptor-small-f32` 指定。
- 用户说明了编制时用 `--instruments` 只转这些乐器（逗号分隔，如 `acoustic_piano,electric_bass,drums`），能减少凭空多出的声部；写错名称时报错会列出全部可选名称。
- 默认 `--quantize auto` 按演奏挑网格对齐；`--quantize 4` 固定对齐到十六分音符（1 四分、2 八分、3 八分三连、6 十六分三连、8 三十二分），`--quantize 0` 保留演奏时值。`--quantize-strength 0.5` 只往网格挪一半，保留一些律动。
- 要更干净的乐谱时加 `--fill-gaps 0.25`（把十六分以内的休止并进前一个音）和 `--trim-leading-bars`（去掉开头空小节，乐谱不再从原曲 0 秒开始）。
- 歌曲本来是一个速度、检测却跟着演奏忽快忽慢时加 `--fixed-tempo`；拍号判错时用 `--meter 3` 指定。
- 要 PDF 乐谱时，用 `yovoice score sheets song.json --output-dir sheets/` 交给本机的 MuseScore 4 排版：写出总谱、分谱、吉他贝斯六线谱和 MusicXML。没装 MuseScore 会报错，请用户从 musescore.org 安装。
- 知道歌曲速度（如用户给出或生成时设过 BPM）时加 `--bpm 120`，避免判成半速或倍速。

## 给录音换音色

```sh
yovoice convert-voice talk.m4a --reference voice.wav --output converted.wav --json
```

把录音里的说话声换成参考音色，内容、语气和节奏不变，不需要原文；已有音色用 `--voice ID` 代替 `--reference`。要改内容时用 `generate`，不用这个命令。CPU 上很慢，处理时长可达录音的几十倍，先用短录音试。

## 改词换唱

```sh
yovoice relyric song.mp3 --lyrics-file new.txt --reference voice.wav --reference-text "参考音频里说的话。" --output new-song.wav --json
```

- 保留原曲旋律和伴奏，用参考音色唱新歌词。只支持中文和英文。
- 歌词每行一句，每行字数（英文按音节）尽量和原词一致；`[Verse]` 这类段落标记会被忽略。
- `--reference-text` 必须和参考音频逐字一致；用 `--voice ID` 且音色已存原文时可以省略。
- 输入只有人声时加 `--acapella`：不分离、不叠伴奏，也不需要 BS-RoFormer。
- 换掉别人歌曲的歌词或模仿他人声音前，提醒用户确认有相应授权。模型署名许可为 CC BY 4.0，另含 Stability AI 社区许可条款。
