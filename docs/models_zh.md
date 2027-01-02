# 模型选择

[English](models.md) · 简体中文

根据是否已有参考录音，以及需要内置音色还是设计音色来选择模型。模型和当前引擎支持流式输出时，可在创作面板底部打开「边生成边试听」。生成结束后仍会保存完整音频。

| 模型 | 主要用途 | 输入要求 |
| --- | --- | --- |
| IndexTTS 2.0 / 2.5 | 音色克隆、情绪控制 | 必须提供参考音频；2.0 支持中英，2.5 增加日语、西班牙语、阿拉伯语 |
| VoxCPM2 | 声音设计、音色克隆 | 设计描述可选；精细克隆使用参考音频及其原文 |
| OmniVoice | 属性设计、音色克隆 | 设计使用预定义属性；克隆需音频和匹配原文 |
| Qwen3-TTS Base · 0.6B / 1.7B | 音色克隆 | 必须提供参考音频，原文可选 |
| Qwen3-TTS CustomVoice · 1.7B | 内置音色与演绎控制 | 音色 ID，可选风格描述 |
| Qwen3-TTS VoiceDesign · 1.7B | 声音设计 | 必须填写声音描述 |
| Breeze TTS 2 | 中英声音设计、音色克隆与演绎指导 | 设计描述可选；克隆需音频和完整原文；建议使用显卡 |
| Ming 3.0 TTS | 7 种语言的声音设计与音色克隆 | 设计描述可选；克隆需音频，原文可选；需要 v0.9.3 内核 |
| Voxtral 4B TTS | 9 种语言的 20 个内置音色 | 音色 ID，不支持参考音频或克隆；CC BY-NC 4.0；需要 v0.9.3 内核 |
| Plapre 3 | 丹麦语内置音色与音色克隆 | 音色 ID，或参考音频与可选原文；需要 v0.9.3 内核 |
| XTTS v2 | 17 种语言的音色克隆 | 6–30 秒参考音频与明确语言；Coqui Public Model License；需要 v0.9.3 内核 |
| Gradium Phonon | 轻量英文语音 | 仅默认音色，不支持参考音频或克隆；需要 v0.9.3 内核 |
| Drama 3 / Drama3-small | 说话人与事件标签、默认音色与克隆 | 克隆需参考音频及完整原文；Fish Audio Community License；需要 v0.9.3 内核 |
| Audio8 TTS Realistic | 11 种语言的默认音色与音色克隆 | 克隆需参考音频及完整原文；Apache-2.0；需要 v0.9.3 内核 |
| Fish Audio S2 Pro | 默认音色与音色克隆，正文里用方括号写语气 | 克隆需参考音频及完整原文；建议 12 GB 以上显存；Fish Audio 研究许可（非商业）；需要 v0.9.7 内核 |
| CosyVoice 3 | 多语言音色克隆，可用指令控制演绎与中文方言 | 始终需要参考音频，原文与指令可选；Apache-2.0；需要 v0.9.7 内核 |
| Kokoro | 轻量内置音色 | 音色 ID，无需参考音频 |

通过 `yovoice models list --json` 查询模型 ID、精度、文件大小、音色和高级参数定义。App 的设置中也可查看模型。引擎和模型下载见 [CLI 指南](cli_zh.md)。

## 导入已有本地模型

在“设置 › 模型”的“语音模型”“音乐模型”“编曲音色库”或“语音识别模型”子标签中，先选对应的型号、版本和精度，再点“导入本地模型”。选择 audio.cpp GGUF 文件（音色库为清单中支持的 SF2）；多文件包请选择主 GGUF，并保留配套文件的原始目录结构。模型原地使用，不复制，也不改变模型下载目录；移除时只解除登记，保留源文件。使用外置硬盘上的模型时，请保持硬盘连接。

点「扫描本地模型目录」可检查所选文件夹及最多三层子目录。应用根据 GGUF 元数据或目录清单的摘要建议型号和精度，确认后批量登记。无法唯一识别的文件由用户选择。IndexTTS 可识别的版本会在读取整份权重前与所选型号比对，读取校验时显示字节进度。多文件包及 SF2 须通过清单校验。

同一入口可发现 IndexTTS 2.0 和 2.5 的本地 PyTorch 检查点。选择「转换 IndexTTS 检查点」后可选 Q8 或 F16，并指定装有 PyTorch 2.6 或更新版本及 safetensors 的本地 Python，以及支持 IndexTTS 的 audio.cpp `audiocpp_gguf`。目录须包含主检查点、分词器和 `hf_cache` 下的辅助权重。转换在本机运行，生成的 GGUF 保存在模型下载目录并登记为本地模型。其他原始权重布局仍需相应转换器。

## 模型下载管理

通过目录下载的模型可更新到清单所示的版本。本地导入的模型继续使用原文件，校验值和清单不同也不会提示更新。要换成目录版本，可先解除登记，再发起下载。

「暂停」保留断点和所选版本。「继续下载」恢复同一任务，重启或修改默认下载目录后也一样。「取消下载」清理该任务的未完成文件。「移除模型」用于解除已安装的登记，仅对应用管理的下载同时删除文件。新模型包校验完整后才会切换登记，更新失败时仍保留原模型。旧版留下的暂停任务如果没有记录目标版本，可取消后重新选择版本下载。

## 模型版本与回退

模型目录更新后，已下载的模型会提示“有新版本”。在版本选择器中选“某日更新前”，会从当时的仓库提交下载旧版，并停止提示该模型更新。选回“最新版”即可切回，三个下载源都支持切换版本。

YoVoice 在独立目录下载并校验新包，再切换登记，随后删除没有被其他模型引用的旧托管包。在设置里重新选择已有的下载目录时，应用会在后台校验并恢复能识别的模型包。取消校验不会改动这些文件。

## 模型文件与硬件

| 模型 | 参数量 | 模型文件大小（按精度） | 核心能力 |
| --- | --- | --- | --- |
| IndexTTS 2.0 | — | Q8 · 3.63 GB<br>F16 · 4.65 GB<br>ORIG · 8.08 GB | 中英音色克隆、情绪控制、参考演绎 |
| IndexTTS 2.5 | — | Q8 · 3.50 GB<br>F16 · 4.55 GB<br>ORIG · 7.89 GB | 多语言音色克隆、情绪控制、发音调整 |
| VoxCPM2 | 2B | Q8 · 2.96 GB<br>BF16 · 4.77 GB<br>ORIG · 4.96 GB | 文字设计音色、音色克隆、参考原文辅助的精细克隆 |
| OmniVoice | 0.6B | Q8 · 1.35 GB<br>BF16 · 1.64 GB<br>F16 · 1.64 GB | 属性设计音色、音色克隆、非语言声音标签 |
| Qwen3-TTS Base | 0.6B | Q8 · 1.99 GB<br>BF16 · 2.52 GB | 参考音色克隆、可选原文辅助、多语言生成 |
| Qwen3-TTS Base | 1.7B | Q8 · 2.70 GB<br>BF16 · 4.20 GB<br>ORIG · 4.54 GB | 参考音色克隆、可选原文辅助、多语言生成 |
| Qwen3-TTS CustomVoice | 1.7B | Q8 · 2.82 GB<br>BF16 · 4.18 GB | 9 种内置音色、文字控制风格与情绪 |
| Qwen3-TTS VoiceDesign | 1.7B | Q8 · 2.82 GB<br>BF16 · 4.18 GB | 自然语言描述设计音色，无需参考音频 |
| Breeze TTS 2 | 约 3B | Q4 · 3.79 GB<br>Q8 · 5.08 GB<br>BF16 · 7.34 GB | 中英自然语言设计音色、音色克隆与演绎指导；建议使用显卡，需要 v0.9.1 内核 |
| Ming 3.0 TTS | 0.5B | Q8 · 1.74 GB<br>BF16 · 3.00 GB | 中英日韩德法西声音设计与音色克隆、44.1 kHz 输出；需要 v0.9.3 内核 |
| Audio8 TTS Realistic | 0.6B | Q8 · 1.43 GB<br>BF16 · 1.89 GB | 粤语、普通话、英、日、韩、德、法、西、意、荷、波兰语自动识别，默认音色与音色克隆、44.1 kHz 输出；需要 v0.9.3 内核 |
| Fish Audio S2 Pro | 4B + 0.4B | Q8 · 6.32 GB<br>BF16 · 10.23 GB | 80 多种语言的默认音色与音色克隆，正文里可用 `[whispering]` 这类方括号写语气、44.1 kHz 输出；建议 12 GB 以上显存，需要 v0.9.7 内核 |
| CosyVoice 3 | 0.5B | Q8 · 2.26 GB | 中、英、日、韩、德、西、法、意、俄语及粤语自动识别的音色克隆，可用指令控制方言、情绪与语速、24 kHz 输出；需要 v0.9.7 内核 |
| Kokoro-82M 1.0 Official | 82M | Q8 · 189.55 MB<br>BF16 · 211.95 MB | 49 种内置音色、多语言生成，不含日语 |
| Kokoro-82M 1.1-zh | 82M | Q8 · 255.32 MB | 100 种中文音色及 3 种英文音色；实验性 |
| ACE-Step 1.5 Turbo | — | Q8 · 6.19 GB<br>BF16 · 10.09 GB | 根据风格描述和歌词生成歌曲或纯音乐，支持 50 多种演唱语言；需要 v0.9.1 内核 |
| ACE-Step 1.5 XL Turbo | — | Q8 · 10.71 GB<br>BF16 · 15.28 GB | 更大的 ACE-Step 模型，歌曲与纯音乐质量更高；需要 v0.9.1 内核 |
| Stable Audio 3 Small Music | — | Q8 · 1.68 GB<br>F16 · 2.36 GB | 根据英文描述生成纯音乐，最长 2 分钟；可改编或局部重绘已生成的版本；需要 v0.9.1 内核 |
| Stable Audio 3 Small SFX | — | Q8 · 1.68 GB<br>F16 · 2.36 GB | 根据英文描述生成音效，最长 2 分钟；可改编或局部重绘已生成的版本；需要 v0.9.1 内核 |
| Stable Audio 3 Medium | — | Q8 · 3.58 GB<br>F16 · 5.83 GB | 更大的 Stable Audio 模型，纯音乐质量更高、可生成约 6 分钟以内的长曲；需要 v0.9.1 内核 |
| YuE2 3B | 3B | Q4 · 2.93 GB<br>Q8 · 4.53 GB<br>BF16 · 7.53 GB | 根据歌词和风格生成整首带人声歌曲，长度由歌词决定，也可按旋律谱生成纯音乐；需要 v0.9.1 内核 |
| MiniMax-Music3 | — | Q4 · 8.45 GB<br>Q8 · 13.54 GB | 根据风格和歌词生成演唱的歌曲（必须有歌词，不做纯音乐）；MiniMax-Music3 社区许可；需要 v0.9.7 内核 |
| MOSS-SoundEffect v2 | — | Q8 · 4.00 GB<br>BF16 · 6.63 GB | 根据中文或英文描述生成音效，最长 30 秒；48 kHz 输出；Apache-2.0；需要 v0.9.7 内核 |
| SheetSage2 | — | F32 · 2.71 GB | 把歌曲的旋律与和弦扒成谱，配合 YuE2 做翻唱；需要 v0.9.1 内核 |
| HTDemucs 6 轨（可选） | — | Q8 · 42 MB<br>F16 · 55 MB | 把歌曲分成鼓、贝斯、人声、吉他、钢琴和其他六轨；需要 v0.9.1 内核 |
| BS-RoFormer（可选） | — | Q8 · 173 MB | 高质量人声分离；装好后分轨时人声由 BS-RoFormer 分出，HTDemucs 只拆伴奏。歌词对齐模型包里已带这一份。 |
| MuScriptor Small（可选） | — | F32 · 412 MB | 把歌曲转为多乐器 MIDI，作为编曲作品打开；需要 v0.9.1 内核 |
| MuScriptor Medium（可选） | — | F32 · 1.2 GB | 同 Small，更准、更慢 |
| MuScriptor Large（可选） | — | F32 · 5.5 GB | 同 Small，最准、最慢 |
| Beat This! Small / Beat This!（可选） | — | F32 · 8 MB<br>F32 · 81 MB | 听出歌曲的节拍和小节线；“转为 MIDI”会自动使用（两个都装时用大的），不再从音符里推算；MIT；需要 v0.9.9 内核 |
| YingMusic-Singer-Plus（可选） | — | Q8 · 1.57 GB<br>F16 · 1.87 GB | 按已有的旋律、用参考音色唱新的中文或英文歌词；CC BY 4.0，另含 Stability AI 社区许可条款；需要 v0.9.9 内核 |
| Qwen3 ASR 0.6B（可选） | 0.6B | Q8 · 2.28 GB（含时间对齐模型） | 30 种语言的语音识别，加上 Qwen3 Forced Aligner 给出时间：用于语音转写页、“识别文字”和导出字幕；需要 v0.9.1 内核 |
| Qwen3 ASR 1.7B（可选） | 1.7B | Q8 · 3.60 GB（含时间对齐模型） | 同样 30 种语言，比 0.6B 更准、更慢；需要 v0.9.1 内核 |
| Parakeet TDT 0.6B v3（可选） | 0.6B | Q8 · 916 MB | 25 种欧洲语言的语音识别，自带逐词时间和标点；不支持中日韩；需要 v0.9.3 内核 |
| Confucius4-R2T2（可选） | 1.7B | Q8 · 3.61 GB（含时间对齐模型） | 网易有道基于 Qwen3 ASR 1.7B 微调，30 种语言；模型本身不给时间，识别后由包内的 Qwen3 Forced Aligner 补上逐词时间。遵循网易有道模型使用协议（包内带 LICENSE 与 NOTICE）；需要 v0.9.3 内核 |
| MOSS-Transcribe-Diarize（可选） | 0.9B | Q8 · 2.26 GB（含时间对齐模型） | OpenMOSS 的转写与说话人分离一体模型，50 多种语言：整段录音一次识别（每次最长 60 分钟），说话人编号（S01、S02……）前后一致，字幕每行标出说话人，导出 SRT / WebVTT 时一并写入；包内的 Qwen3 Forced Aligner 补上逐字时间，它对不上的语言按整句给时间。Apache-2.0；需要 v0.9.7 内核 |
| 歌词对齐（可选） | 0.6B | Q8 · 1.30 GB | BS-RoFormer 分离人声 + Qwen3 Forced Aligner：把歌词逐字对齐到生成的歌曲上，用于播放页逐字歌词和导出逐字 LRC（装了 HTDemucs 6-stem 时可在“设置 › 模型 › 默认模型”里把人声分离换成它，快很多，人声略不干净）；需要 v0.9.1 内核 |

| 创作场景 | 推荐配置 | 适用模型推荐 |
| --- | --- | --- |
| 🟢 **轻量极速朗读与旁白** | 任何 CPU / 4GB+ 内存 | **Kokoro-82M** (Q8 仅 189 MB，毫秒级合成，纯 CPU 也能飞快运行) |
| 🟡 **高音质克隆与声音设计** | 4GB ~ 6GB 显存 / Apple Silicon 8GB+ | **VoxCPM2** (2B, 48kHz)、**IndexTTS 2.0/2.5**、**Qwen3-TTS** |
| 🔴 **整首歌生成与伴奏演奏** | 12GB+ 显存 / Apple Silicon 16GB+ | **ACE-Step 1.5 Turbo** (Q8 6GB / BF16 10GB)、**ACE-Step 1.5 XL Turbo**、**YuE2 3B** |

## 音色克隆

```sh
yovoice generate --model index-2.5-q8 --text-file narration.txt --reference voice.wav --output index.wav
yovoice generate --model voxcpm2-q8 --text-file narration.txt --reference voice.wav --reference-text "参考音频中实际说出的内容。" --output vox.wav
yovoice generate --model omnivoice-q8 --text-file narration.txt --reference voice.wav --reference-text "参考音频中实际说出的内容。" --output omni.wav
yovoice generate --model qwen3-tts-base-0.6b-q8 --text-file narration.txt --reference voice.wav --output qwen.wav
yovoice generate --model breeze-tts-2-q8 --text-file narration.txt --reference voice.wav --reference-text "参考音频中实际说出的内容。" --voice-description "语速稍快，语气轻松" --output breeze.wav
yovoice generate --model ming3-tts-0.5b-q8 --text-file narration.txt --reference voice.wav --reference-text "参考音频中实际说出的内容。" --language zh --output ming.wav
```

VoxCPM2 省略 `--reference-text` 时使用普通克隆。Qwen3-TTS Base 添加准确原文后可进行原文辅助克隆。OmniVoice 与 Breeze TTS 2 克隆始终需要匹配的原文；Breeze 的 `--voice-description` 在克隆时作为演绎指导，保留音色并调整语速、情绪和语气。Ming 3.0 TTS 的原文可选：填写后同时使用声学前缀，省略时仅参考说话人音色。

参考录音宜清晰、只有一位说话人且背景噪声较少。桌面端可打开 1 秒至 10 分钟、最大 20 MB 的原录音，手动选起止点、试听，再保存 1–60 秒作为参考。长录音初始选中前 10 秒，两个端点都可移动到原录音里的其他位置。需要参考原文时，只填写保存选段里实际说出的内容。CLI 和 API 导入超过 60 秒的录音仍会自动选段。

各模型的时长依据如下，推荐长度和推理截断分别注明：

| 模型 | 参考音频时长 |
| --- | --- |
| IndexTTS 2.0 / 2.5 | 官方 Python 推理对音色和情绪参考都只取前 15 秒。可先选中真正想用的部分。[2.0 源码](https://github.com/index-tts/index-tts/blob/main/indextts/infer_v2.py) · [2.5 源码](https://github.com/index-tts/index-tts/blob/main/indextts/infer_v2_5.py) |
| VoxCPM2 | 官方克隆接口接受参考文件，未规定固定的秒数上限。[OpenBMB 指南](https://openbmb.cn/docs/en/guides/voxcpm/voxcpm-2) |
| Qwen3-TTS Base | 官方报告演示了 3 秒参考克隆。这是演示样本长度。[技术报告](https://arxiv.org/abs/2601.15621) |
| OmniVoice | 官方推荐 3–10 秒。Python 实现未收到参考原文时，可对超过 20 秒的录音自动裁剪。[官方实现](https://github.com/k2-fsa/OmniVoice/blob/master/omnivoice/models/omnivoice.py) |
| Breeze TTS 2 | YoVoice 建议 5–15 秒清晰人声，配逐字匹配的原文。官方开源权重说明未规定固定时长上限。[模型卡](https://huggingface.co/BreezeBlue/Breeze-TTS-2) |
| XTTS v2 | audio.cpp 建议 6–30 秒。Coqui 的 Python 配置默认最多用 10 秒作为解码器条件。[audio.cpp 指南](https://github.com/0xShug0/audio.cpp/blob/main/docs/community_models/xtts_v2.md) · [Coqui 配置](https://github.com/idiap/coqui-ai-TTS/blob/dev/TTS/tts/configs/xtts_config.py) |
| Ming 3.0、Plapre 3、Drama 3、Audio8、Fish Audio S2 Pro | 这些官方克隆示例未规定统一的固定时长上限。[Ming 3.0](https://github.com/inclusionAI/Ming-3.0-tts) · [Plapre](https://syv.ai/produkter/plapre) · [Drama 3](https://huggingface.co/fishaudio/drama-3) · [Audio8](https://huggingface.co/Edge0/Audio8-TTS-Realistic-0.6b) |
| CosyVoice 3 | 官方前端不为超过 30 秒的参考音频提取语音 token。[官方前端](https://github.com/FunAudioLLM/CosyVoice/blob/main/cosyvoice/cli/frontend.py) |

## 声音设计与内置音色

```sh
yovoice generate --model voxcpm2-q8 --voice-description "温暖平静的成年旁白" --text-file narration.txt --output vox-design.wav
yovoice generate --model omnivoice-q8 --voice-description "女, 青年, 中音调" --text-file narration.txt --output omni-design.wav
yovoice generate --model breeze-tts-2-q8 --voice-description "温暖的女声，语速平稳，吐字清晰" --text-file narration.txt --output breeze-design.wav
yovoice generate --model ming3-tts-0.5b-q8 --voice-description "温暖平静的成年旁白" --language zh --text-file narration.txt --output ming-design.wav
yovoice generate --model qwen3-tts-voicedesign-q8 --voice-description "低沉、富有磁性的成年旁白" --text-file narration.txt --output qwen-design.wav
yovoice generate --model qwen3-tts-customvoice-q8 --speaker Serena --voice-description "温柔轻声，语速舒缓" --language zh --text-file narration.txt --output custom.wav
```

Qwen3-TTS CustomVoice 的音色为 `Vivian`、`Serena`、`Uncle_Fu`、`Dylan`、`Eric`、`Ryan`、`Aiden`、`Ono_Anna`、`Sohee`。

OmniVoice 设计使用逗号分隔的预定义属性，不接受自由描述。同一类别最多选一个：

- 性别：男、女。
- 年龄：儿童、少年、青年、中年、老年。
- 音调：极低音调、低音调、中音调、高音调、极高音调。
- 发声方式：耳语。

描述留空时自动选择音色。Kokoro 音色和模型差异见下方 [Kokoro](#kokoro) 章节。

## 演绎与高级参数

IndexTTS 可通过 `--emotion-text`、`--emotion-reference` 或 `--emotion-vector` 选择演绎方式。情绪向量的八维顺序为高兴、愤怒、悲伤、害怕、厌恶、低落、惊讶、平静。`--emotion-strength` 控制强度，`--speed` 控制语速。IndexTTS 2.5 还支持正文中的发音标注。

VoxCPM2 通过声音描述表达语速、情绪和方言，也可使用 `--guidance-scale`、`--inference-steps`、`--seed` 调整生成。精细克隆沿用参考音频的演绎，不叠加设计描述。

VoxCPM2 以每秒 6.25 帧自回归生成，整段过长时音色会发散甚至爆音，长段内音高和音量也会逐渐下沉。YoVoice 默认每段 200 字、上限 400 字；默认的续写策略会把上一段作为下一段的提示，保持前后衔接。克隆时希望每段都直接对齐参考音频，可把“长文生成策略”改为“独立生成”（`stateless`）。

OmniVoice 支持 `--speed`、`--language`、`--guidance-scale`、`--inference-steps`，正文可插入 `[laughter]`、`[sigh]` 等声音标签。Qwen3-TTS 支持 `--language auto|zh|en|ja|ko|de|fr|ru|pt|es|it`。

Ming 3.0 TTS 支持 `--language auto|zh|en|ja|ko|de|fr|es`，高级设置可调整 `guidance_scale`、`temperature`、`trim_silence` 与长文分段。长文默认按中日韩 50 码点、其他语言 300 码点分段；无参考音色时后续段会锁定首段音色，YoVoice 不强制覆盖分段大小。

声音设计时可在“控制方式”中选择一种：声音描述、内置音色（部分音色可选情感）、情感、方言（粤语、川渝话，不使用目标语言）、语速 / 音高 / 音量或自由指令，每次生成只用一种。命令行用 `--option 'template_name="ip"' --speaker 灵风信_高兴`。正文可插入 `[Laughter]`、`[Sigh]` 等非语言声音标签，工作台的“非语言声音”可直接添加。

### Breeze TTS 2 与拖音

Breeze TTS 2 自然度高，但自回归生成在以下情况下容易拖音、重复或在句尾拖出长段静音，YoVoice 已按此调整默认值：

- **段落过长。** 模型以每秒 12.5 帧生成，官方上下文为 2048 帧；audio.cpp 默认每段 600 字、单段上限 1500 帧（120 秒），中文长段会超出训练长度。YoVoice 默认每段 160 字、单段上限 900 帧（约 72 秒），可在高级设置的 `text_chunk_size`、`max_tokens` 调整。
- **非 bf16 推理。** 官方实现全程以 bf16 运行，fp32 激活容易发音错误和重复。YoVoice 在 CUDA、Vulkan 和 Metal 上都开启 bf16 参考路径（Metal 约慢 20%）；CPU 后端无法开启，长文更容易拖音，建议使用显卡。
- **参考音频与原文。** 克隆参考宜为 5–15 秒、无背景噪声、不循环的干净人声，原文须逐字一致（重复的话也要写上）。
- **调教顺序。** 仍有拖音时，先缩短分段（如 80–120 字），再把 `temperature` 降到 0.6–0.8；需要更贴合描述时把 `guidance_scale` 调到 3–4（耗时约翻倍）。语速、情绪用描述表达，例如“语速稍快，语气轻松”，与正文使用同一种语言。

长文不带参考音频生成时，v0.9.1 内核会为每段单独挑选音色，前后音色可能不一致；需要稳定音色时，先用短句设计满意的声音，保存为音色后改用克隆。

App 在高级设置中展示可用参数。CLI 使用可重复的 `--option KEY=JSON`，具体参数及范围通过 `models list --json` 查询：

```sh
yovoice generate --model qwen3-tts-customvoice-q8 --speaker Serena --text-file narration.txt --option 'temperature=0.7' --option 'text_chunk_size=512' --output advanced.wav
```

## 其他 TTS 家族

### Voxtral 4B TTS

Q8（4.72 GB，默认）和 BF16（8.03 GB）提供覆盖 9 种语言的 20 个内置音色。用 `--speaker` 选择，默认 `casual_male`；不支持参考音频克隆。高级参数为 `num_inference_steps`、`guidance_scale`、`max_tokens`、`text_chunk_size`。模型权重与预设音色采用 CC BY-NC 4.0。

```sh
yovoice generate --model voxtral-tts-4b-q8 --speaker fr_female --text "Bonjour." --output voxtral.wav
```

### Plapre 3

Plapre 生成 24 kHz 丹麦语语音，提供 BF16（1.15 GB，默认）与 F32（2.28 GB）。可用 `--speaker tor|ida|liv|ask|kaj`，也可用参考音频和可选的准确原文克隆。高级参数覆盖采样、段间静音和长文分段。

```sh
yovoice generate --model plapre-3-bf16 --speaker tor --text "Hej." --output plapre.wav
yovoice generate --model plapre-3-bf16 --voice-mode clone --reference voice.wav --reference-text "Ordene i referenceoptagelsen." --text "I morgen kommer jeg igen." --output plapre-clone.wav
```

### XTTS v2

XTTS 支持 17 种语言，必须提供 6–30 秒参考音频。Q8（0.57 GB，默认）、Q4_K_M（0.37 GB）和原始包（1.75 GB）均包含 GPT、声码器和归一化数据。用 `--language en|es|fr|de|it|pt|pl|tr|ru|nl|cs|ar|zh-cn|hu|ko|ja|hi` 指定语言，默认 `zh-cn`。高级参数包括采样、重复惩罚和分段。权重采用 Coqui Public Model License。

```sh
yovoice generate --model xtts-v2-q8 --reference voice.wav --language en --text "Hello from XTTS." --output xtts.wav
```

### Gradium Phonon

英文 Q8 包（85.5 MB）包含模型和默认音色，不支持克隆。高级设置仅提供 `temperature`、`text_chunk_tokens` 和 `seed`。

```sh
yovoice generate --model gradium-phonon-31m-en-q8 --language en --text "Hello from Phonon." --output phonon.wav
```

### Fish Audio Drama 3

Drama3-small IQ3_XXS（10.46 GB，默认）、Drama 3 Q2_K（17.05 GB）和 Q4_K_S（24.60 GB）属于同一家族。默认音色无需参考；克隆必须提供音频及完整原文。正文支持 `<|speaker:0|>` 至 `<|speaker:15|>`，以及 `[laughs]`、`[sighs]` 等事件标签。高级参数为 `top_p`、`temperature`、`max_tokens`、`text_chunk_size`。CUDA“性能优先”会启用 `fish_drama3.perf_mode=cuda_perf`；磁盘专家与 CPU 专家卸载仍需显式开启。权重采用 Fish Audio Community License。

```sh
yovoice generate --model fish-drama3-small-iq3 --text "<|speaker:0|>Hello. [laughs]" --output drama.wav
yovoice generate --model fish-drama3-small-iq3 --voice-mode clone --reference voice.wav --reference-text "参考音频的逐字原文。" --text "<|speaker:0|>克隆的一段台词。" --output drama-clone.wav
```

### Audio8 TTS Realistic

0.6B 模型的 Q8（1.43 GB）与 BF16（1.89 GB），源自 Fish Audio S2。默认音色无需参考；克隆必须提供音频及完整原文。语言按正文自动识别。高级参数为 `temperature`、`top_p`、`top_k`、`max_tokens`、`text_chunk_size`；想让句与句之间语调更稳，可调低温度。权重采用 Apache-2.0。

```sh
yovoice generate --model audio8-tts-0.6b-q8 --text "欢迎回来。" --output audio8.wav
yovoice generate --model audio8-tts-0.6b-q8 --reference voice.wav --reference-text "参考音频的逐字原文。" --text "克隆的一段台词。" --output audio8-clone.wav
```

### Fish Audio S2 Pro

v0.9.8 内核起默认分窗解码，长段落解码的显存从约 4.5 GB 降到约 0.5 GB。可在“设置 › 推理引擎”的模型会话参数里改窗口大小，设为 0 则整段一次解码。

Q8（6.32 GB，推荐）与 BF16（10.23 GB）。默认音色无需参考；克隆必须提供音频及完整原文。语言按正文自动识别。正文里可用方括号写语气，如 `[whispering]`、`[laughing]`、`[warm and happy]`，不限固定列表；长文分段不会把方括号切开。高级参数为 `temperature`、`top_p`、`top_k`、`max_tokens`、`text_chunk_size`。YoVoice 默认每段 120 字：中文每段 200 字会接近 1024 步的单段上限而被截断。12 GB 及以下显卡用 Q8。权重采用[Fish Audio 研究许可](https://huggingface.co/fishaudio/s2-pro/blob/main/LICENSE.md)，仅限研究与非商业用途；Built with Fish Audio。

```sh
yovoice generate --model fish-s2-pro-q8 --text "[whispering] 欢迎回来。" --output s2.wav
yovoice generate --model fish-s2-pro-q8 --reference voice.wav --reference-text "参考音频的逐字原文。" --text "克隆的一段台词。" --output s2-clone.wav
```

### CosyVoice 3

**换音色**：v0.9.9 内核起，同一个模型还能给现成的录音换音色。语音版本菜单里的“换音色”（历史页也可以选 20 MB 以内的录音）保留内容、语气和节奏，只把说话人换成参考音频库里的音色，不需要原文。录音最长 10 分钟，参考音频取前 30 秒。命令行用 `yovoice convert-voice`。

Fun-CosyVoice3 0.5B 的 Q8（2.26 GB）。每次都克隆参考音色，所以始终需要参考音频。填写逐字原文（`--reference-text`）更贴近参考音频；不填只取音色，也适合正文和参考音频语言不同的情况。`--voice-description` 是演绎指令，如“请用广东话表达。”“请用尽可能慢的语速说。”，填写后不使用原文。语言按正文自动识别。高级参数为 `speed`（0.5–2）、`top_k`、`num_inference_steps`、`text_chunk_size`。权重采用 Apache-2.0。

```sh
yovoice generate --model cosyvoice3-0.5b-q8 --reference voice.wav --reference-text "参考音频的逐字原文。" --text "克隆的一段台词。" --output cosyvoice.wav
yovoice generate --model cosyvoice3-0.5b-q8 --reference voice.wav --voice-description "请用广东话表达。" --text "今日天气几好。" --option speed=1.1 --output cosyvoice-yue.wav
```

## Kokoro

Kokoro 使用内置音色生成语音，不需要参考录音。

### 选择模型

| 模型 ID | 大小 | 音色与语言 | 安装方式 |
| --- | --- | --- | --- |
| `kokoro-82m-q8` | 约 190 MB | 49 个音色，支持日语以外的多种语言 | 下载 |
| `kokoro-82m-bf16` | 约 212 MB | 音色与 Q8 相同 | 下载 |
| `kokoro-1.1-zh-q8` | 约 255 MB | 100 个中文和 3 个英文音色，实验性支持 | 下载 |

官方模型支持中文、英语（美式与英式）、西班牙语、法语、印地语、意大利语和巴西葡萄牙语。1.1-zh 的音色 ID 与 1.0 不通用。

第一次下载 Kokoro 模型时会一并下载发音库（eSpeak NG 与 MeCab，约 10 MB），下载源为 Hugging Face 时取自 PyPI，ModelScope 或镜像源时取自阿里云 PyPI 镜像；所有 Kokoro 模型共用。

### 生成语音

```sh
yovoice models download kokoro-82m-q8
yovoice generate --model kokoro-82m-q8 --speaker zf_xiaobei --text "你好，欢迎使用。" --output hello.wav
```

通过 `yovoice models list --json` 查看可用音色 ID。语言随音色选择；官方模型的中文音色可用 `zf_xiaobei`，1.1-zh 可用 `zf_001`。

默认按 64 个字符分段，需要时可通过 `--option 'text_chunk_size=120'` 调整；单段仍受引擎音素数量上限限制。

Kokoro 不支持音色克隆或文字情绪控制。请保留 CLI 安装包中的 `tools/` 目录。安装引擎和模型后，生成过程可离线运行。完整多语言模型首次加载可能较慢。

## 音乐生成

桌面端的“音乐生成”作品可用 ACE-Step 1.5 Turbo 或 XL Turbo 生成歌曲与纯音乐，用 YuE2 3B 生成歌曲和按谱演奏的纯音乐，用 Stable Audio 3 生成纯音乐，或用 MiniMax-Music3 生成演唱的歌曲；独立的“音效”标签用 Stable Audio 3 Small SFX 或 Medium 根据英文描述、或用 MOSS-SoundEffect v2 根据中文或英文描述生成短音效，默认 5 秒。ACE-Step、YuE2 与 Stable Audio 需要 v0.9.1 及以上的推理内核，MiniMax-Music3 与 MOSS-SoundEffect v2 需要 v0.9.7。

- **风格**：一句描述加若干标签，例如 `city pop, warm synths, chill, female vocals`，最多 512 字（YuE2 最多 2000 字，可以再写几句歌曲怎样展开，例如 `piano and flute open, the vocal enters softly, drums join in the second verse, ends on a fade`）。
- **歌词**：用 `[verse]`、`[chorus]`、`[bridge]` 等标记段落，最多 4000 字；打开“纯音乐”后只生成伴奏，歌词仍会保留。
- **时长与语言**：时长可选自动或 10–300 秒；演唱语言需与歌词一致。
- **编曲细节**：速度（30–300 BPM）、调性、拍号默认由模型规划，也可手动指定。

Stable Audio 3（Small Music、Small SFX、Medium）只根据英文描述生成纯音乐或音效，没有歌词和演唱语言。Small 最长 2 分钟，Medium 约 6 分钟（默认 30 秒）。在“生成方式”里还可以以本作品已生成的某个版本为起点：

- **改编**：用新的描述重写整段；“改动幅度”（0–1）越小越接近原版本。
- **局部重绘**：只重新生成选定的时间区间，其余部分保持原样。

Stable Audio 3 权重采用 Stability AI 社区许可：年收入低于 100 万美元可免费使用。

MiniMax-Music3 按你描述的风格演唱歌词，必须有歌词，没有纯音乐模式。时长（默认 60 秒）是给模型的生成预算，不是精确长度，歌曲可能提前一点结束。高级设置里有推理步数、引导强度、旋律引导强度和 Top K。权重采用 [MiniMax-Music3 社区许可](https://huggingface.co/MiniMaxAI/MiniMax-Music3/blob/main/LICENSE)：使用处要显示 MiniMax-Music3 的名字，年收入超过 2000 万美元需书面授权，公开发布的作品要注明由 AI 生成。

“音效”标签里的 MOSS-SoundEffect v2 能理解中文或英文描述，最长 30 秒、48 kHz；高级设置里有推理步数和引导强度。权重采用 Apache-2.0。

ACE Music V1 Flash 与 YuE2 RS-FTW 4.6B 需要 audio.cpp v0.9.9，即本版本内置的内核。ACE Music 根据风格和歌词生成歌曲（歌词留空即纯音乐），最长 5 分钟、48 kHz 立体声；其[社区许可](https://huggingface.co/ACE-Music/ACE-Music-V1-Flash/blob/main/LICENSE)要求在使用处显示 [ACE Music](https://acemusic.ai) 链接。RS-FTW（v2 权重）是 YuE2 的 4.6B 扩展版，用法和 YuE2 3B 一样，但不能加载 YuE2-3B 的风格包和 LoRA，另有单独的歌词引导强度；权重为 CC BY-NC-SA 4.0。ACE Music 占内存较多，不够时在“设置 › 推理引擎”的模型参数里把 `mem_saver_level` 调到 1 或 2。

YuE2 生成带人声的歌曲时必须填写歌词，歌曲长度由歌词决定。它也可以按一份可编辑的旋律谱生成：

- **先写旋律谱**：YuE2 先按歌词写出人声旋律与和弦（ABC 谱），暂不演唱。可以在轨道视图或 ABC 谱面里查看和修改，调整速度、只保留旋律、导入 `.abc` 文件，或让创作助手改谱（需要接入 AI 服务）。之后按谱生成：带和弦时保留你定的和声，只有旋律时由 YuE2 自由编配伴奏。
- **重写一段旋律**：对谱里某几小节不满意时，在谱面上方的旋律线上拖动选中它们，或点段落名选整段，再点“重写这一段”。YuE2 接着前面的谱重新写这几小节，其余的音不动。每写一版都留着，可以只听这一段，在原来和各版之间来回比较；撤回一次就回到重写前。没有人声的前奏、间奏只重写伴奏，和弦照旧。写的时候只参考前面的谱，不看后面；同名的其他段落不会跟着改。已经唱好的版本可以接着用“局部重唱”。
- **从歌曲提取（翻唱）**：安装 SheetSage2 后选择一首 10 分钟以内的歌曲，扒出旋律、去掉原曲和弦，YuE2 按你写的风格和歌词重新演唱；不保留原唱的音色和唱法。
- **哼一段**：安装 SheetSage2 后，录一段哼唱或清唱（最长 2 分钟），走和翻唱相同的扒谱流程，得到旋律谱，由 YuE2 按你写的风格编配。
- **看图取风格**：接入支持看图的 AI 服务后，选一张图片，读出的英文风格标签会加进风格栏。
- **纯音乐**：YuE2 先写谱，再把人声旋律交给乐器演奏，和弦、速度和调不变。歌词可以不填，写 `[Verse]`、`[Chorus]` 等段落标记可以安排结构；已有的谱也按同样方式转换，旋律谱菜单里可以直接转好。
- **生成方式**：“按旋律谱”按谱生成（没有谱时先写谱）；“自由发挥”不经过谱直接生成，结果没有可编辑的谱。高级设置里可以调推理步数以及写谱和演唱的采样参数。
- 每个版本都保存当时用的谱，复用版本时一并恢复。
- **局部重唱**：改了旋律谱或某一段歌词后，在版本菜单里选“按当前谱局部重唱”。YuE2 先用改好的谱和这一版的种子整首唱一遍，再只把改动的小节（改歌词时是整段）截下来换进原版本，这些小节以外的采样一点都不变。YuE2 的实际节奏和谱面有出入，所以两版先逐帧对齐，接缝挪到附近最安静的地方，并在改动范围内做短淡入淡出。改了速度、调、小节数或段落数时仍需整首重新生成。结果存成新版本，标出重唱的小节。
- **换个音色重新渲染**：YuE2 先把整首歌写成语义 token（旋律、编曲和唱法），再渲染成声音。每个版本都在音频旁存着这串 token，版本菜单里选“换个音色重新渲染”时把它交回去，不重新作曲，只用新的种子和作品当前的推理步数再渲染一遍。可以先用 8 步定稿，再把步数调到 32 重新渲染出最终版。歌一个音都不变，只换音色和杂音。结果存成新版本，标为“重新渲染”。这个功能之前生成的版本没有 token，不能重新渲染。
- **候选数**：高级设置里可以一次生成最多 4 版，每版换下一个种子。每一版都记下实际用的种子，种子栏留空时也一样。
- **LoRA**：在「设置 › 模型 › LoRA」导入 YuE2 的 `.safetensors` LoRA（或 LoKr），或下载风格包；在音乐的高级设置里为两个阶段选用。每个 LoRA 只作用于一个阶段：作曲（旋律与编排风格）或音色（音质与人声质感）；导入时会识别阶段并放进对应列表。两个阶段装在一个文件里的（如为 ComfyUI 的 YuE 节点做的 LoRA）会拆成作曲、音色两份，同名出现在两个列表；ntc-ai 的滑杆文件也会转换。无法对应的结构会被拒绝并说明原因。两个阶段各自调强度。文件会复制进数据目录，移走原文件不影响作品；换 LoRA 时推理内核会重新启动。
- **风格包**：*YuE2 Instrumental*（作曲；无人声，歌词只写段落标记）、*YuE2 Real Audio*（音色；更像真实录音）、*Ethio-Music-YuE2*（作曲；埃塞俄比亚风格）、*YuE2 Male Voice* / *YuE2 Female Voice*（作曲；让主唱偏向一位成年男声或女声）、*YuE2 Instrumental KTO*（作曲；让纯音乐不出人声，强度 2 对应作者的设置）、*GRVL Thunder*（一个文件含两个阶段；沙哑有力的女声摇滚与灵魂乐，歌词用英文，触发词 `grvl`）。由社区制作，固定到某个仓库版本，下载后按 SHA-256 校验；都是 CC BY-NC 4.0，做出的音乐只能非商业使用。点「使用」会设好阶段和推荐强度，歌词为空时填上包里的段落标记，包有触发词时补到风格开头。
- **嗓音与调**：YuE2 按人声线所在的音区唱，风格里写男声也不会让高音区的旋律变成男声。旋律谱菜单可以把人声升降一个八度（伴奏和和弦不动），也可以从列表里给整首换调（音、和弦和调一起移，最多 ±24 半音；每个调取让人声留在常用音区的移动方向；只改 `K:` 会改变旋律）。“统一重复段落的和弦”让后面的副歌等重复段落改用第一次出现时的和弦。人声中位音超出 YuE2 写谱常用的 C4–A#5 时，旋律谱区会提示。
- **作曲 LoRA 写坏的谱**：作曲 LoRA 强度过大时，YuE2 可能写出没有调号、拍号的谱，唱出来也不成样子。用了作曲 LoRA 又没给谱时，yovoice 先让 YuE2 只写谱并检查，谱头坏了就在演唱前停下，提示调低 LoRA 强度。谱面正常就直接按这份谱演唱（和一次跑完结果相同）；只是小节里有小问题的，照原样一次跑完。不用作曲 LoRA 时没有变化。
- **风格写法**：写出谁在演奏，而不是谁不要（`only piano, double bass and drums`）。`no …`、`without …`、`avoid …` 挡不住乐器，社区实测还会让演唱发闷；YuE2 的风格里有两个及以上这类词时，风格栏下方会提示。
- **歌词节拍尺**：某一行比同段（主歌、副歌……）其他行长出一截时，多出的字只能挤进同一段旋律，唱起来会赶。这样的行会列在歌词下方并显示音节数，点一下选中那一行。所有演唱歌词的模型都有。
- **推理步数**：音色阶段默认 8 步；官方发布用 32 步，更细，但 CPU 上这一段约多花 4 倍时间。

播放页的歌词时间默认按混音里的人声自动定位，可逐行校准。下载可选的歌词对齐模型后，“智能对齐”会先分离人声，去掉间奏和长停顿，再把歌词逐字对齐到演唱上（最长 20 分钟；对齐模型一次处理约 100 秒人声，更长的歌按句分组、在人声停顿处切段；同一版本重新对齐时复用已分离的人声）；结果随版本保存，和手动校准以最近一次为准。对齐后仍有偏差的字，可在“歌词工具 › 调整歌词时间”里修正：播放时点一句即锚定到当前播放位置，也可整句提前或推后（可选后面跟着移或只改这一句），单字可拖动字块或边听边跟唱打点。以上入口都在播放页顶栏的“歌词工具”菜单里。

安装 HTDemucs 6 轨后，音乐版本菜单里的“分离音轨”把一首歌（最长 10 分钟）分成鼓、贝斯、人声、吉他、钢琴和其他六轨，装有 BS-RoFormer（单独下载，或歌词对齐包里带的）时，人声由 BS-RoFormer 分出，HTDemucs 只拆伴奏，人声更干净、不串轨。“其他”是原曲减去其余各轨，六轨相加即还原原曲。HTDemucs 的六类是固定的，吉他和钢琴两轨效果最弱（常互相串或混进“其他”）；想要按乐器分的轨道请用“转为 MIDI”。每轨作为同一作品的版本排在原版本后面，可以试听、导出或加到时间线。分离完成后会打开“分轨工作台”（之后从版本菜单的“打开分轨”进入）：原曲和各轨并排，统一播放和播放头，每轨有波形、音量、静音和独奏；原曲默认静音作参照，独奏原曲即可和分轨对比。工作台或版本菜单里的“重新分离”在新分轨就绪后才替换旧分轨，“删除分轨”删掉分轨、保留原曲；有分轨在时间线上时两者都会被拒绝。“导出全部分轨”（在工作台里）把原混音和各轨存进新建的文件夹，按 DAW 习惯命名（如 `歌名 - 01 Vocals.wav`），各轨采样率相同、都从 0 秒开始，拖进 DAW 就是对齐的。安装 MuScriptor 后，“转为 MIDI”把一个版本扒成新的编曲作品，每种乐器一轨，打开时一并进入分轨工作台：用编曲音色库逐轨渲染，可单独试听每种乐器或和原曲对比；另有一条默认静音的“节拍器”轨，打开就能听出小节和原曲对不对得上。开始前可以选模型（装了几个时，默认最大的）、只转听得到的几组乐器（避免凭空多出声部），以及是否把音对齐节拍，这些选择会记住。节拍、拍号和调性从音符里找出，第一小节从歌曲开头算起，小节跟着歌走（忽快忽慢时带速度变化）。结果不对时，编曲页的“节拍与小节”面板可以把速度减半或加倍、直接设速度或拍号、把小节线提前或推后一拍、改对齐方式；每次调整都重新读取原始转写（会覆盖对音符的修改，撤销可找回）。在编曲页改过后可用“分轨试听”再次打开。

装了 Beat This! 后，节拍和小节线直接从录音里听出来，轻柔、切分多或没有鼓的音乐也更稳；“节拍与小节”面板的修正方式不变。

歌曲版本菜单里的“改词换唱”（版本记录页也可以选 20 MB 以内的歌曲文件）保留旋律、换掉歌词：BS-RoFormer 分出人声，YingMusic-Singer-Plus 按这条旋律用参考音频库里的音色唱新歌词，再按原人声的响度叠回伴奏。歌词每行一句，长度接近原词最合拍。参考音频要有逐字原文，旋律加参考音频最长 185 秒。录音本来就只有人声时勾选“录音里只有人声”，不分离也不叠伴奏。英文歌词用 eSpeak NG 注音，第一次用到时下载（和 Kokoro 共用）。结果是同一作品的新版本，暂时不能分享到社区。

续写和局部重绘暂未开放。

## 编曲音色库

“编曲”作品与 `yovoice score render` 使用 MuseScore General 音色库（`musescore-general-sf2`，SF2 · 约 216 MB），包含 128 种 General MIDI 乐器和鼓组；另可选 GeneralUser GS（`generaluser-gs-sf2`，约 32 MB）和 SGM-V2.01（`sgm-v2-sf2`，约 247 MB）。不需要推理内核。用法见[编曲](score_zh.md)。

## 使用协议

OmniVoice 权重使用 CC-BY-NC 协议，YuE2 权重使用 CC BY-NC 4.0 协议，均仅限非商业用途。[YuE2 RS-FTW 4.6B v2](https://huggingface.co/goldhub/YuE2-RS-FTW-4.6B_v2) 由 Ruach Studio 在 YuE2-3B 基础上制作，权重使用 CC BY-NC-SA 4.0 协议，同样仅限非商业用途。MuScriptor 权重同样是 CC BY-NC；HTDemucs 和 Beat This! 是 MIT。YingMusic-Singer-Plus 是 CC BY 4.0（需署名），其中的 Stable Audio 部分遵循 Stability AI 社区许可，年收入超过 100 万美元需另外取得许可。Breeze TTS 2 权重使用 [BreezeBlue 研究与非商业许可](https://huggingface.co/BreezeBlue/Breeze-TTS-2)，生成结果同样不可商用。Fish Audio S2 Pro 权重采用[Fish Audio 研究许可](https://huggingface.co/fishaudio/s2-pro/blob/main/LICENSE.md)，仅限研究与非商业用途，商用需另向 Fish Audio 取得许可；Built with Fish Audio。IndexTTS 有独立的[模型协议](../web/public/model-license.txt)。商业使用前请确认所选模型发布方的使用条款。

## 运行参数与流式试听

引擎运行参数位于「设置 › 推理引擎 › 运行参数」，对本机所有模型生效。CPU 线程数为 0 时沿用应用默认值；GPU 设备编号从 0 开始。模型默认空闲五分钟后卸载，设为 0 可保持加载。没有正在进行的任务时，可用「卸载模型并清空缓存」释放当前会话。修改后下一次任务会按新参数重新加载模型。

「模型会话参数」默认收起，按已安装引擎的模型清单列出各模型支持的缓存、精度与执行设置；为旧引擎保存、当前引擎已不支持的参数会在这里提示，并可一键清除。

「边生成边试听」随作品保存，只在引擎为所选模型提供流式输出时出现。IndexTTS 在每段生成完成后开始试听；其他模型可按各自实现返回更小的片段。生成结束后仍会保存完整音频；停止试听不会取消生成。VoxCPM2 流式模式会关闭已经输出片段的质量重试。引擎声明支持时，VoxCPM2、Breeze TTS 2、Qwen3-TTS 和 Ming 3.0 还可调整片段节奏和帧数。

IndexTTS 每段 Token 上限和 IndexTTS 2.5 的文本规范化开关需要引擎明确声明支持。规范化开关控制 audio.cpp 自带的文本处理。官方 Python 实现可选的 NeMo 规则、PyTorch 开关和 DeepSpeed 配置不属于 audio.cpp 的会话参数。
