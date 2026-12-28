# 编曲参考

用户要配乐、垫底音乐、按段落写曲子或把 MIDI 渲染成音频时，写一份乐谱 JSON 再用 CLI 渲染。编曲不经过推理引擎，结果可重复；需要歌声或整首流行歌曲时说明这里做不到，建议桌面端的“音乐生成”（ACE-Step、YuE2），CLI 与远程服务不提供歌曲生成。

## 准备

```sh
yovoice models download musescore-general-sf2
```

可选音色库都是 General MIDI，乐谱无需改动即可切换：

| ID | 特点 | 大小 |
| --- | --- | --- |
| `musescore-general-sf2` | 默认，音色均衡 | 216 MB |
| `generaluser-gs-sf2` | 小巧干净，钢琴与鼓组细致，可商用 | 32 MB |
| `sgm-v2-sf2` | 钢琴、弦乐、吉他、铜管更真实，渲染稍慢；作者未明示许可 | 247 MB |

用户没有指定时用已安装的那个，不为换音色库擅自下载大文件。

## 写谱

```json
{
  "tempo": 100, "timeSignature": [4, 4], "key": "D minor",
  "sections": [{ "name": "Intro", "start": 1, "end": 6 }, { "name": "Outro", "start": 19, "end": 22, "tempo": 88 }],
  "tracks": [
    { "id": "pad", "name": "Pad", "role": "pad", "program": 89, "reverb": 0.5,
      "notes": [{ "bar": 1, "beat": 1, "pitch": 62, "length": 4, "velocity": 64 }] },
    { "id": "drums", "name": "Drums", "role": "drums", "program": 0, "drums": true,
      "notes": [{ "bar": 7, "beat": 1, "pitch": 36, "length": 0.25, "velocity": 100 }] }
  ]
}
```

- `bar`、`beat` 从 1 开始，`beat` 可为小数；拍以四分音符计（6/8 每小节 3 拍）；`length` 以拍计；`pitch` 为 MIDI 音高（60 = C4）；`velocity` 1–127。
- `program` 为 General MIDI 音色号：0 钢琴、40 小提琴、41 中提琴、42 大提琴、48 弦乐合奏、89 暖音铺底、81 锯齿波。鼓组设 `drums: true`：36 底鼓、38 军鼓、37 边击、42 闭镲、46 开镲、49 吊镲。
- `key` 写成 `D minor`、`Eb major`、`F# minor` 这样，导出的 MIDI 和乐谱据此写调号；降号调用降号写（`Eb major`，不写 `D# major`）。
- `role`（melody、piano、strings、bass、drums、pad、arp、other）决定默认电平，主奏 -21 dBFS，铺底和琶音 -29 dBFS；`level` 可覆盖（-60 到 0）。
- 可选：`pan`（-1 到 1）、`reverb`（0–1）、`humanize: { velocity, timingMs }`、`dynamics: [{ start, end, from, to }]`（0–1 的渐强渐弱）、`mute`。
- 上限 512 小节、32 声部、20000 音符、10 分钟。按用户给出的时长换算小节数：秒数 = 小节数 × 每小节拍数 × 60 ÷ BPM。
- 音高不要超出乐器真实的音域（MIDI 音高）：小提琴 55–96、中提琴 48–84、大提琴 36–76、贝斯 28–55、尼龙弦吉他 40–79、竖琴 29–96、弦乐合奏 36–96、合唱 48–79、小号 54–82、圆号 41–77、单簧管 50–89、长笛 60–93。
- 贝斯一次只弹一个音，在所有声部之下，换和弦时落在根音（或斜线和弦的低音）上。48 以下不写密集和弦，只用单音、五度或八度。
- 每个声部留在自己的音区：旋律在最上面，和弦在中间，贝斯在下面；内声部不压在旋律的音上，也不越过它，除非有意为之。
- 写完检查每次换和弦时同时在响的音：上一个和弦拖过来的铺底和钢琴要收短，和别的声部的和弦音差半音的音要挪开，有意的不协和除外；同一声部换和弦后音高不变时写成一个长音。
- 摇摆节奏的后半拍放在每拍三分之二处（1.67、2.67），所有声部和鼓都一样，同一段里不和平直的 1.5 混用。
- 最后几小节走向终止，末小节停在主和弦上并留足余音；不要因为时长到了就断在乐句中间，改速度或小节数来凑时长。
- 每个声部只写一种乐器；先定和声进行，再写低音、铺底、旋律和节奏，段落之间用声部进出和力度做起伏。

## 渲染

```sh
yovoice score render score.json --output music.wav --stems stems/ --soundfont generaluser-gs-sf2
```

`--stems` 同时写出每个声部（对齐电平后、混音前）的 WAV，`--soundfont` 省略时用 `musescore-general-sf2`。

stdout 输出 `{"path","duration","bars","tracks","stems"}`。乐谱错误返回 `scoreInvalid`，超出 10 分钟或 512 小节返回 `scoreTooLong`，按上面的范围修正后重试。也可 `yovoice score midi score.json --output score.mid` 导出 MIDI，或 `yovoice score from-midi song.mid --output score.json` 把用户的 MIDI 转成乐谱再修改。远程服务使用 MCP 工具 `render_score`，参数为 `title`、`score` 和可选的 `soundFont`（远程实例上已安装的音色库 ID）。

没有实际试听时，不宣称编曲效果或混音已经验证。
