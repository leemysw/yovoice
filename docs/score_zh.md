# 编曲

[English](score.md)

“编曲”作品把配乐写成乐谱：每个声部是一种乐器，音符按小节和拍记录。yovoice 用 General MIDI 音色库逐个声部渲染，按角色对齐响度后混音。和“音乐生成”不同，编曲不经过 AI 推理：同一份乐谱每次渲染的结果相同，改一个音、换一种乐器或调一个声部的电平都可以精确控制。

适合的用法：

- 让 Agent（Claude、Codex 等）按视频的段落和时长写出垫底配乐，再在 yovoice 里试听、调整、导出。
- 导入现成的 MIDI，换音色、调电平后渲染为 WAV。
- 把乐谱导出为 MIDI，交给 DAW 继续制作。

## 准备音色库

渲染需要 MuseScore General 音色库（`musescore-general-sf2`，SF2，约 216 MB），包含 128 种 GM 乐器和鼓组。在“设置 › 模型 › 编曲音色库”中下载，或运行：

```sh
yovoice models download musescore-general-sf2
```

另有两个 General MIDI 音色库可下载，乐谱无需改动即可切换：

| ID | 特点 | 大小 |
| --- | --- | --- |
| `musescore-general-sf2` | 默认，音色均衡 | 216 MB |
| `generaluser-gs-sf2` | GeneralUser GS：小巧干净，钢琴与鼓组细致，可用于商业创作 | 32 MB |
| `sgm-v2-sf2` | SGM-V2.01：钢琴、弦乐、吉他、铜管更真实，渲染稍慢；作者未明示许可 | 247 MB |

在编曲右侧面板选择，或给 `yovoice score render` 传 `--soundfont ID`。

编曲不需要推理内核，也不占用显卡。

## 在桌面端编曲

1. 新建作品 › 编曲。空白作品可以“填入示例”，或“导入 MIDI 或乐谱”（`.mid`、`.midi`、`.json`）。
2. 页面背后的画是整首歌：从左到右是时间，最上面的五线谱山跟着旋律起伏，下面几道跟着其余声部。渲染后太阳随播放走，点一下画面跳到那里。
3. 底部的轨道标出段落名和小节号（段落变速会按实际时长换算），每行一个声部，可以调整音色（GM 音色）、角色、目标电平，或关闭发声。指着段落名会显示它的起始时间和小节范围，方便与口播稿对齐。
4. 右侧可修改音色库、速度、拍号和调性。
5. “渲染配乐”生成混音 WAV，保留为作品版本，可试听和导出。
6. “导出”可保存为 MIDI 或乐谱 JSON。桌面端还可以选“乐谱 PDF（MuseScore）”，用 MuseScore 4 排版到一个文件夹：总谱、各声部分谱、吉他和贝斯的六线谱以及 MusicXML。需要先从 musescore.org 安装 MuseScore 4。想让 Agent 写谱，可把下方的[乐谱格式](#乐谱格式)交给它，或让它使用[命令行与 Agent](#命令行与-agent) 中的工具。
7. 配置 [AI 服务](ai_zh.md) 后，可以让创作助手根据一句需求和时长写出整份编曲，并在对话里继续修改。

## 乐谱格式

```json
{
  "tempo": 100,
  "timeSignature": [4, 4],
  "key": "D 小调",
  "sections": [
    { "name": "前奏", "start": 1, "end": 6 },
    { "name": "展开", "start": 7, "end": 18 },
    { "name": "回落", "start": 19, "end": 22, "tempo": 88 }
  ],
  "tracks": [
    {
      "id": "violin", "name": "小提琴", "role": "melody", "program": 40,
      "reverb": 0.35, "pan": 0.2,
      "humanize": { "velocity": 6, "timingMs": 4 },
      "dynamics": [{ "start": 7, "end": 9, "from": 0.35, "to": 1 }],
      "notes": [{ "bar": 7, "beat": 1, "pitch": 69, "length": 2, "velocity": 84 }]
    },
    {
      "id": "drums", "name": "鼓", "role": "drums", "program": 0, "drums": true,
      "notes": [{ "bar": 7, "beat": 1, "pitch": 36, "length": 0.25, "velocity": 100 }]
    }
  ]
}
```

| 字段 | 说明 |
| --- | --- |
| `tempo` | 全曲速度，30–300 BPM。 |
| `timeSignature` | 拍号，如 `[4, 4]`、`[3, 4]`、`[6, 8]`。拍以四分音符计，6/8 每小节 3 拍。 |
| `key` | 调性，最多 40 字，不影响渲染。写成 `D 小调`、`D minor`、`Eb major` 或 `F#m` 这样时，导出的 MIDI 和乐谱会带上调号；其他写法只作说明。 |
| `sections` | 可选段落：名称、起止小节（含）和可选的段落速度，用于变速和对齐画面。 |
| `tracks[].program` | General MIDI 音色号 0–127，如 0 钢琴、40 小提琴、42 大提琴、48 弦乐合奏、89 暖音铺底。 |
| `tracks[].drums` | 鼓组声部，走第 10 通道，音高对应鼓件：36 底鼓、38 军鼓、37 边击、42 闭镲、46 开镲、49 吊镲。 |
| `tracks[].role` | `melody`、`piano`、`strings`、`bass`、`drums`、`pad`、`arp`、`other`，决定默认目标电平。 |
| `tracks[].level` | 目标电平（dBFS，按有声部分的 RMS 计），-60 到 0；省略时按角色取值。 |
| `tracks[].pan` / `reverb` | 声像 -1（左）到 1（右）；混响发送量 0–1。 |
| `tracks[].humanize` | 力度随机幅度（0–40）和时值偏移（0–50 毫秒），按种子固定，每次渲染相同。 |
| `tracks[].dynamics` | 渐强渐弱：在起止小节间把表情控制从 `from` 渐变到 `to`（0–1）。 |
| `tracks[].mute` | 关闭该声部发声，乐谱仍保留。 |
| `notes[]` | `bar`、`beat` 从 1 开始，`beat` 可带小数（1.5 为第一拍后半拍）；`pitch` 为 MIDI 音高（60 = C4）；`length` 以拍计；`velocity` 1–127。 |

上限：512 小节、32 个声部、20000 个音符、10 分钟。

### 混音约定

每个声部单独渲染后按目标电平对齐，再叠加混音，最后把峰值限制在 -1 dBFS，结尾留 2 秒混响尾音。默认电平让主奏在前、铺底和琶音退后：

| 角色 | 默认电平 |
| --- | --- |
| melody、piano | -21 dBFS |
| strings | -23 dBFS |
| other | -24 dBFS |
| bass、drums | -25 dBFS |
| pad、arp | -29 dBFS |

作为口播配乐时，通常还要在时间线上再整体压低。

## 命令行与 Agent

```sh
yovoice score render score.json --output music.wav --stems stems/
yovoice score midi score.json --output score.mid
yovoice score from-midi song.mid --output score.json
yovoice score sheets score.json --output-dir sheets/
```

- `render` 读取乐谱 JSON 或 MIDI，输出混音 WAV；`--stems DIR` 同时写出每个声部对齐电平后的分轨（`01-钢琴.wav` 等）。`--soundfont ID` 可指定其他已安装的音色库。
- `midi` / `from-midi` 在乐谱 JSON 与标准 MIDI 之间转换，不需要音色库。
- `sheets` 用 MuseScore 4 排版（需另行安装，找不到时用环境变量 `YOVOICE_MUSESCORE` 指定），写出 MIDI、MusicXML、总谱 PDF、各声部 PDF，吉他和贝斯另有六线谱 PDF。音符对齐过网格的谱用乐谱里的调号；没对齐的转录由 MuseScore 自己判断调号，可能不准，先在“节拍与小节”里选“对齐节拍”再导出。目录必须是空的或不存在；转录的谱以三连音为主时加 `--triplets`。stdout 输出 `{"folder": "...", "files": [...]}`。
- 输出文件不覆盖已有文件。成功时 stdout 输出 JSON：`{"path": "...", "duration": 54.9, "bars": 22, "tracks": 7, "stems": "..."}`。

远程服务的 MCP 提供 `render_score` 工具，参数为 `title`、`score` 和可选的 `soundFont`（已安装的音色库 ID），返回 `id`、`duration` 和 `downloadPath`，见 [API 文档](api_zh.md)。

从 MIDI 导入时，每个“轨道 × 通道”成为一个声部；速度取第一个速度事件，拍号和调性取开头的事件（文件写的是默认的 C 大调、但音符听着不像时，调性留空），第 10 通道识别为鼓组。导入后的声部角色为 `other`，可按需修改。

## 限制

- 音色来自 SF2 音色库，适合垫底配乐、示意小样；不提供合成器插件（VST）或真实乐器采样库的质感。
- 桌面端暂不支持在音块总览里直接画音符，编辑音符请导入乐谱或 MIDI。
- 混响为简单的发送效果，未提供均衡、压缩等效果器。
