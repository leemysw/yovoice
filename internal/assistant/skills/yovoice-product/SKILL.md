---
name: yovoice-product
description: yovoice product knowledge — which model fits which job, model parameters and hardware, where every page and setting lives, and what each error code means and how to fix it. Use when the user asks which model or voice to use, why something failed, where a feature is, or how a setting works.
---

# yovoice product guide

yovoice runs every model locally through its inference engine. Models and the engine are downloaded in Settings; generation happens on this machine and works offline afterwards.

## Pages (open_page keys)

| Key | Page | What it is for |
| --- | --- | --- |
| text | 语音生成 Voice | One script read by one voice. Model, voice and advanced options sit in the right inspector. |
| story | 故事配音 Story | Multi-speaker dubbing: speakers, lines (cues) and a timeline. Each line can be regenerated alone. Novels and subtitle files can be imported. |
| music | 音乐 Music | Songs or instrumentals from a style prompt and lyrics (ACE-Step, YuE2), instrumental music from an English description (Stable Audio 3), or sung songs that need lyrics (MiniMax-Music3, no instrumentals). YuE2 can write an editable melody score first or extract one from a song (cover). For YuE2 the right panel also has 歌曲展开 Song shape chips (sung language, tempo, opening, development, ending) that add phrases to the style. A version's menu can separate stems or transcribe to MIDI; both results open in the 分轨工作台 stem studio (play all tracks together with mute/solo/volume; reopen via 打开分轨 Open stems, or 分轨试听 Preview tracks on a score project). Stems are a fixed six (drums, bass, vocals, guitar, piano, other; guitar/piano are weak); with the optional BS-RoFormer model vocals come out cleaner. For per-instrument parts suggest 转为 MIDI. |
| score | 编曲 Arrangement | Multi-track score rendered through a SoundFont. |
| sfx | 音效 Sound effects | Short sound effects from an English description (Stable Audio 3 Small SFX or Medium, rework or inpaint an existing take) or a Chinese or English one (MOSS-SoundEffect v2, up to 30 s), default 5 s. |
| characters | 我的声音 Voice library | Saved characters: designed or cloned voices with a preview, reusable across works. |
| voices | 参考音色 References | Uploaded reference recordings (≤ 20 MB, one clean speaker). Recordings longer than 60 s (up to 10 min) are trimmed automatically to the clearest 5–15 s; the crop dialog's Auto pick does the same for an existing reference. |
| history | 历史 History | Every generated take; play, reuse settings, save as a voice. |
| settings | 设置 Settings | Tabs: 常规 General (language, proxy, download source, storage location, 功能显示 Features: hide 故事配音 Story, 音乐生成 Music, 社区音乐 Community Music (hidden with Music too; sharing still works), 语音转写 Transcribe or Ocho), 模型 Models (one tab with sub-tabs 默认模型 Defaults (which speech recognizer is used, and whether lyric alignment separates vocals with BS-RoFormer or a downloaded HTDemucs 6-stem, which is faster), 语音模型 Voice models, 音乐模型 Music models (ACE-Step, YuE2, MiniMax-Music3, Stable Audio 3, MOSS-SoundEffect v2, SheetSage2, optional Lyric Aligner), 编曲音色库 SoundFonts and 语音识别模型 Speech recognition (Qwen3 ASR, Confucius4-R2T2, Parakeet); download/remove), 推理引擎 Engine (install, compute device, 运行参数 Runtime: threads, GPU device, idle unload, model session options), AI 服务 AI provider (also the model Ocho uses), 资源 Assets (files and cleanup), 日志 Logs (filter, export diagnostics), 本机接口 Local API (HTTP/MCP for other apps). |

The assistant opens with ⌘J / Ctrl+J, the launcher in the corner, or the title bar button.

## Choosing a voice model

| Model | Best for | Needs |
| --- | --- | --- |
| IndexTTS 2.0 / 2.5 | Cloning with emotion control (emotion text, emotion reference or 8-value vector: happy, angry, sad, afraid, disgusted, low, surprised, calm). 2.5 adds Japanese, Spanish, Arabic and pronunciation marks. | Reference audio |
| VoxCPM2 (2B, 48 kHz) | Highest fidelity; voice design from a description or cloning; 30 languages. Description also steers speed, emotion, dialect. | Optional description; transcript only for transcript-assisted cloning |
| OmniVoice (0.6B) | Light design from fixed attributes (gender, age, pitch, whisper) or cloning; sound tags like [laughter] [sigh]. | Attributes, or audio + matching transcript |
| Qwen3-TTS Base 0.6B / 1.7B | Plain cloning, 10 languages | Reference audio; transcript optional |
| Qwen3-TTS CustomVoice | 9 built-in voices (Vivian, Serena, Uncle_Fu, Dylan, Eric, Ryan, Aiden, Ono_Anna, Sohee) with style instructions | Speaker |
| Qwen3-TTS VoiceDesign | Voice from a natural-language description | Description |
| Breeze TTS 2 (~3B) | Very natural Chinese/English design, cloning and voice direction; non-commercial licence; GPU recommended | Cloning needs 5–15 s clean audio and a word-for-word transcript |
| Kokoro-82M | Fastest, tiny, CPU friendly; built-in voices only, no cloning or emotion. 1.1-zh has 100 Chinese voices. | Speaker |

Speech recognizers (optional, not generation models; Settings › Models › Speech recognition): Qwen3 ASR 0.6B / 1.7B and Confucius4-R2T2 (NetEase Youdao fine-tune of Qwen3 ASR 1.7B; its bundled aligner adds the timing) — 30 languages incl. Chinese, Japanese, Korean — Parakeet TDT 0.6B v3 (25 European languages, needs engine v0.9.3), and MOSS-Transcribe-Diarize (50+ languages, needs engine v0.9.7; recognizes the whole recording in one pass and labels each subtitle line with its speaker, S01, S02 …, which SRT / WebVTT export and copy include). With several installed, the user picks one under Settings › Models › Defaults; otherwise the first installed is used. the 识别 Recognize button next to a reference transcript field, or in the voice editor, turns the selected voice sample into text. A sample with no transcript keeps the recognized text. The 语音转写 Transcribe page (sidebar) turns uploaded audio or video, or a recording made there (录音 Record), up to 1 hour and 4 GB by default (video works too; both limits and the subtitle line rules — max characters, max seconds per line, pause length — are adjustable in 设置 › 常规 › 语音转写 Settings › General › Transcribe), into text with word timing. Transcripts are saved in a list; opening one edits the subtitles (edit text, split at the cursor, merge with the next line, delete, find and replace, undo, play a line from the saved audio), saves automatically, and exports SRT / WebVTT or copies the text. 导出字幕 Export subtitles on a speech version aligns its known text to the audio (the ASR package or the lyric aligner package works) and saves SRT / WebVTT. Needs inference engine v0.9.1 or later.

Changing the voice of an existing recording: 换音色 Change voice in a speech version's menu, or 给录音换音色 on the 历史生成 page for an audio file, keeps the words, tone and timing and swaps the speaker for a voice from 参考音色. It uses the CosyVoice 3 model (engine v0.9.9 or later) and needs no transcript. Neither this nor 改词换唱 can be started from chat; tell the user where to click.

Hardware rule of thumb: Kokoro runs on any CPU; cloning models want 4–6 GB VRAM or 8 GB+ Apple Silicon; music models want 12 GB+ VRAM or 16 GB+ Apple Silicon. Q8 is the smallest precision with near-original quality; BF16/F16/ORIG are larger and slightly better.

Recommend in this order: what the user already has installed (list_models), then the lightest model that does the job.

## Music and arrangement models

- ACE-Step 1.5 Turbo / XL Turbo: songs or instrumentals from style (≤ 512 chars) + lyrics (≤ 4000 chars, [verse] [chorus] tags). Duration auto or 10–300 s. XL is higher quality and much larger.
- YuE2 3B: vocal songs (length follows the lyrics) or instrumentals (writes a score, then instruments play the vocal melody; lyrics optional), non-commercial licence. Can plan an ABC melody score first or cover a song via SheetSage2 (yovoice-music skill).
- Stable Audio 3 Small Music / Small SFX / Medium: instrumental music (Small Music, Medium) or sound effects (Small SFX) from an English description; no lyrics or vocals. Duration 1–120 s (Small) or up to 380 s (Medium), default 30 s for music and 5 s for sound effects. The 生成方式 setting can also start from an existing take of the same work: 改编 Rework (`edit` = `init_audio`, `init_noise_level` 0–1, lower stays closer) or 局部重绘 Inpaint (`edit` = `inpaint_audio`, `inpaint_start`/`inpaint_end` seconds), with `sourceGenerationId` naming the take. Stability AI Community License (free under USD 1M yearly revenue).
- MiniMax-Music3 (Q4 / Q8): sung songs from a style description + lyrics (lyrics required, no instrumentals). Duration 10–300 s is a budget; the song may end earlier. Community licence: the name MiniMax-Music3 must be shown, and published songs must be labelled as AI-generated.
- MOSS-SoundEffect v2 (Q8 / BF16): sound effects from a Chinese or English description, 0.1–30 s. Apache-2.0.
- SheetSage2: extracts melody and chords from a song for YuE2 covers.
- Lyric Aligner (optional): on the playback page, Auto-align separates the vocals and aligns the lyrics word by word to a generated song; saved with the version. Without it, songs YuE2 sang from a score still get word timing from the score's notes (line starts from the detected vocals or line sync).
- Beat This! (optional, 8 MB / 81 MB, MIT): once installed, 转为 MIDI Transcribe to MIDI hears the beats and bar lines from the song itself instead of guessing them from the notes. Nothing to switch on.
- YingMusic-Singer-Plus (optional, Q8 / F16): 改词换唱 Sing new lyrics in a song version's menu, or 给歌曲改词换唱 on the 历史版本 page for a song file, keeps the melody and backing track and sings new Chinese or English lyrics in a voice from 参考音色. Needs BS-RoFormer (unless the recording is vocals only) and the voice's exact transcript; song plus reference at most 185 s. CC BY 4.0 plus Stability AI Community License terms. The resulting version cannot be shared to the community yet.
- SoundFonts (MuseScore General, GeneralUser GS, SGM-V2.01) render arrangements on the score page.
- All music models need inference engine v0.9.1 or later.

## Common fixes

- Dragging, repeating or trailing silence on long text (Breeze, VoxCPM2): shorten text_chunk_size in Advanced, then lower temperature to 0.6–0.8.
- Voice changes between chunks without a reference: design the voice on a short line, save it to the voice library, then clone from it.
- Cloning sounds wrong: use one clear speaker, little noise, 5–15 s; transcripts must match word for word for OmniVoice and Breeze.
- Audio check warnings (shown on a take, a story line or in `inspect_audio`): clipping / clicks / cutoff / silence / silent → regenerate that take or line; quiet → pick a target loudness when exporting (Audiobook −18, Podcast −16, Video −14 LUFS), no need to regenerate; dc → ignore.
- Story roles at very different volumes (common when roles use different models or cloned voices): in Export track tick “Even out role volumes” (shown with two or more roles; only the exported file changes), or use “Balance role levels” in the timeline menu to change the clips themselves. No need to regenerate.
- Slow or out of memory: pick Q8 or a smaller model, close other GPU apps, or switch compute device in Settings › Engine.
- Model missing or engine too old: the user installs it in Settings › Models (sub-tabs Voice models, Music models with ACE-Step, YuE2, Stable Audio 3, SheetSage2, SoundFonts, Speech recognition) or Settings › Engine; you can propose it with propose_action.
- A model got worse after updating: models replaced by a catalog update have a 模型版本 Model version picker in their settings row. Choosing “… 更新前 Before … update” re-downloads the earlier file and stops the update prompt; “最新版 Latest” switches back.

## Error codes

Errors reach you as stable codes (in <ui_context>, get_generation_status, get_recent_errors). The list below is the exact text the user sees in Chinese; explain it in the user's language and give the fix.

<!-- errors:begin -->
- `timeline.packageInvalid` 工程文件无效或素材不完整。
- `timeline.packageLimit` 工程超过 500 MB，请分章备份。
- `timeline.importDuration` 音频时长需在 0.01 秒至 1 小时之间。
- `timeline.invalid` 音轨设置无效，请检查片段范围；最多 32 条音轨、2000 个片段及 24 小时。
- `timeline.inUse` 这段音频正在作品音轨中使用，请先移除对应片段。
- `subtitle.invalid` 字幕格式或内容无效。支持 SRT、VTT、ASS/SSA，最多 2 MB、2000 句、100 位说话人和 12000 字；请检查时间和说话人设置。
- `error.voiceReferenced` 参考音频正在被「{names}」使用，请先替换或移除引用。
- `error.voiceInUse` 此音色正在被角色使用，请先在角色中替换或解除引用。
- `error.characterInvalid` 角色或音色信息无效，请检查名称、台词长度及记录是否存在。
- `error.omniReferenceRequired` OmniVoice 克隆需要填写参考音频原文。
- `error.referenceTextRequired` {model} 克隆需要填写参考音频的完整原文。
- `error.xttsReferenceDuration` XTTS v2 需要 6–30 秒的参考音频。
- `error.voiceDescriptionRequired` 请填写声音描述。
- `error.omniAttributes` OmniVoice 仅接受预定义音色属性，同一类别只能选择一个。
- `error.speakerInvalid` 请选择有效的内置音色。
- `community.loginRequired` 请先登录社区账号。
- `community.network` 连不上社区服务：{detail}
- `community.rejected` 社区没有接受这次请求：{message}
- `community.tooLarge` 这首歌超过了社区的大小上限（{limit} MB）。
- `community.sourceInvalid` 只有完整的歌曲版本可以分享。
- `community.adaptedUnsupported` 改词换唱的版本暂时不能分享到社区。
- `community.lyricsUnaligned` 有歌词的歌要先对齐歌词才能分享。可以在播放页一键对齐，或逐行校准。
- `community.reason.emailUnverified` 请先在 leemysw 账号里验证邮箱，再来分享。
- `community.reason.dailyLimit` 今天的分享次数已用完，明天再来。
- `community.reason.pendingLimit` 待审核的分享太多了，等审核完成后再提交。
- `community.reason.tags` 标签最多 8 个，每个不超过 24 个字。
- `community.reason.packInvalid` 分享包没有通过社区的检查，请重新生成这一版后再试。
- `community.reason.unavailable` 社区暂时不可用，请稍后再试。
- `community.reason.notFound` 这个作品已经不在社区里了。
- `error.busy` 请等待当前操作结束，或先取消。
- `error.proxyURL` 请输入有效的 HTTP、HTTPS 或 SOCKS5 代理地址及端口，不包含路径或账号密码。
- `error.modelDirAbsolute` 模型目录必须是绝对路径。
- `error.modelDirSpace` 模型目录磁盘空间不足。
- `error.downloadHTTP` 下载失败（HTTP {status}），请检查网络或更换来源。
- `error.downloadRange` 下载源返回了错误的断点范围。
- `error.downloadSize` 下载源的文件大小不匹配。
- `error.downloadIncomplete` 下载未完成，可重试续传。
- `error.downloadStale` 断点已失效，请重试下载。
- `error.downloadChecksum` 文件校验未通过，请更换下载来源后重试。
- `error.downloadOversized` 下载文件超出声明大小。
- `error.downloadNetwork` 连不上 {host}：{detail}。请检查网络、代理或 hosts 设置后重试。
- `error.generateFailed` 生成失败，请检查模型、显存和参考音频。可在设置中打开日志。
- `error.paramsOutOfRange` 生成参数超出范围。
- `error.stateSaveFailed` 状态保存失败。
- `error.stateCorrupt` 本地记录无法读取。
- `error.audioPathInvalid` 音频路径无效。
- `error.audioPathSymlink` 音频路径不能是符号链接。
- `error.audioMissing` 没有找到音频。
- `error.audioKindInvalid` 音频类型无效。
- `error.audioIDInvalid` 音频编号无效。
- `error.audioTooLarge` 参考音频需小于 20 MB。
- `error.audioDuration` 请选择 1 秒到 10 分钟的音频；超过 60 秒的录音会自动截取最清楚的一段。
- `error.audioFormat` 请选择有效的单声道或双声道 PCM / Float WAV 音频。
- `error.audioDecode` 无法解码音频，请检查文件是否损坏、加密或缺少音轨。
- `error.audioEncode` 导出音频编码失败，可改用 WAV 或其他格式重试。
- `error.audioConverterMissing` 安装包缺少音频转换器，请重新安装完整的 yovoice 安装包。
- `error.nameLength` 名称需为 1–120 个字符。
- `error.draftLimits` 作品内容超出限制。
- `error.draftIDInvalid` 作品编号无效。
- `error.textRequired` 请输入 1–12000 字的正文。
- `error.titleLength` 作品名称需为 1–120 字。
- `error.languageUnsupported` 当前模型不支持此语言。
- `error.modeInvalid` 表达方式无效。
- `error.emotionInvalid` 情绪参数无效。
- `error.emotionStrength` 情绪强度需为 0–1。
- `error.emotionTextRequired` 请输入情绪描述，或选择理解正文。
- `error.emotionVoiceRequired` 请添加情绪参考音频。
- `error.voiceRequired` 请先添加音色参考音频。
- `error.voiceBusyDelete` 请等待生成结束后再删除声音。
- `error.streamingRetry` VoxCPM2 流式生成不支持失败重试，请关闭重试或流式输出。
- `error.modelOptionUnsupported` 当前推理引擎不支持参数 {name}。请使用兼容的引擎，或移除此设置。
- `error.localModelProtected` 切换模型来源前，请先移除当前模型的登记。
- `error.localModelVersion` 这个文件是 IndexTTS {actual}。请选择对应的 {actual} 型号导入，当前选的是 {expected}。
- `error.modelConversion` 本地模型转换失败。{detail}
- `error.localModelInvalid` 请选择与所选模型家族匹配的 audio.cpp GGUF，或受支持的 SF2。PyTorch／MLX 原始权重须先转换。
- `error.localModelIncomplete` 模型包缺少文件或校验不符。请选择主 GGUF，并保留全部配套文件的原目录结构。
- `error.modelRequired` 请先在设置中下载或导入模型。
- `error.modelUnsupported` 不支持的模型。
- `error.modelMoved` 模型文件已移动，请重新导入。
- `error.modelForgetBlocked` 此模型暂不可移除，请先结束相关操作。
- `error.downloadSource` 请选择有效的下载来源。
- `error.runtimeRequired` 请先安装或更新当前设备对应的推理内核。
- `error.runtimeMissing` 请先在设置中安装推理引擎。
- `error.runtimeUnique` 运行库未包含唯一的推理服务。
- `error.runtimeArchivePath` 压缩包包含非法路径。
- `error.runtimeArchiveLink` 运行库包含不支持的链接或特殊文件。
- `error.runtimeArchiveSize` 运行时解压体积异常。
- `error.engineStartFailed` 引擎启动失败，请检查运行库或更换计算设备。
- `error.engineStartTimeout` 引擎启动超时，请打开日志查看详情。
- `error.engineNoAudio` 引擎没有返回音频。
- `error.engineCrashed` 推理引擎在生成时意外退出，可以直接重试；反复出现时请关闭占用内存或显卡的程序，或换用更小的模型。（{detail}）
- `error.cpuBundleInvalid` 内置内核不是有效文件。
- `error.backendUnsupported` 不支持的计算设备或平台。
- `error.platformArch` 不支持的平台架构。
- `error.macBackend` macOS 支持 CPU 或 Metal。
- `error.macAppleSilicon` 仅支持 M 系列 Mac（Apple Silicon arm64）。
- `error.requestInvalid` 请求参数无效。
- `error.methodUnsupported` 不支持的操作。
- `error.voxModeInvalid` VoxCPM2 生成方式无效。
- `error.voxTextLimits` 声音描述或参考原文超出限制。
- `error.voxReferenceRequired` 精细克隆需要参考音频的原文。
- `error.voxParams` VoxCPM2 生成参数超出范围。
- `error.legacyRestore` 旧数据无法读取。
- `error.jobMissing` 任务不存在或已过期。
- `error.jobConflict` 任务 ID 已用于不同参数，或推理服务繁忙。
- `error.musicStyle` 请用 1–{max} 字描述风格。
- `error.musicLyrics` 歌词最多 4000 字。
- `error.musicParams` 音乐参数超出当前模型的范围，请检查时长、速度或重绘区间。
- `error.musicLyricsRequired` YuE2 生成带人声的歌曲需要歌词；不写歌词可以切到纯音乐。
- `error.musicSourceRequired` 请选择本作品已生成的一个版本作为改编或重绘的起点，或切回文字生成。
- `error.scoreInvalid` 乐谱格式不正确：请检查速度、拍号、声部和音符位置（最多 512 小节、32 个声部、20000 个音符、10 分钟）。
- `error.scoreTooLong` 乐谱太长：最多 {minutes} 分钟、{bars} 小节，请删减小节或调快速度后再试。
- `error.midiInvalid` 无法读取这个 MIDI 文件，请使用含音符的标准类型 0 或 1 MIDI。
- `error.melodyInvalid` 旋律谱有误：{issue}
- `error.melodyEmpty` 模型没有写出旋律谱，请重试或调整歌词。
- `error.melodyGarbled` 作曲 LoRA 让 YuE2 写出了坏掉的谱（缺调号或拍号），没有开始演唱。请调低作曲 LoRA 的强度后重试。
- `error.coverModelRequired` 从歌曲提取旋律需要 SheetSage2 模型，请在“设置 › 模型 › 音乐模型”中下载。
- `error.melodySoundFontRequired` 试听旋律谱需要一个音色库，请在“设置 › 模型 › 编曲音色库”中下载。
- `error.alignModelRequired` 请先在设置的音乐模型里下载歌词对齐模型
- `error.recognizeModelRequired` 请先在“设置 › 模型 › 语音识别模型”里下载一个语音识别模型
- `error.recognizeEmpty` 没有识别出文字，请换一段人声更清晰的样本
- `error.transcribeVocalModel` 预先提取人声需要安装 BS-RoFormer 或歌词对齐模型。
- `error.transcribeNoTrack` 这个文件没有音轨。
- `error.transcribeTrackInvalid` 所选音轨不存在。
- `error.transcribeTrackExpired` 上传文件已失效，请重新选择文件。
- `error.transcribeEmpty` 没有识别出文字，请确认音频里有清晰的人声
- `error.transcribeTooLarge` 音视频文件需小于 {size}。可以在“设置 › 语音转写”里调整上限。
- `error.transcribeDuration` 音视频时长需在 {minutes} 分钟以内。可以在“设置 › 语音转写”里调整上限。
- `error.transcriptMissing` 这份转写已删除或字幕文件丢失
- `error.alignText` 这个版本没有可对齐的正文
- `error.alignTextEmpty` 没能把正文对上音频，请重试或换一个版本
- `error.stemModelRequired` 分离音轨需要 HTDemucs 6 轨模型，请先在设置的模型里下载。
- `error.stemSource` 这个版本是分轨或片段，不能再分离音轨。
- `error.stemsMissing` 这个版本还没有分轨，请先分离音轨。
- `error.midiModelRequired` 转为 MIDI 需要 MuScriptor 模型，请先在设置的模型里下载。
- `error.midiEmpty` 没有从这段音频里识别出音符。
- `error.midiSourceMissing` 这个编曲的原始转写结果已经不在了，不能再调整节拍。
- `error.convertModelRequired` 换音色需要 CosyVoice 3 模型，请先在设置的模型里下载。
- `error.relyricModelRequired` 改词换唱需要 YingMusic-Singer-Plus 模型，请先在设置的模型里下载。
- `error.relyricSeparatorRequired` 从歌曲里分出人声需要 BS-RoFormer 模型，请先在设置的模型里下载；录音里只有人声时可以不装。
- `error.relyricDuration` 旋律加参考音频不能超过 {seconds} 秒，请先剪短歌曲。
- `error.relyricNoVocals` 这首歌里没有听到人声，没有旋律可以跟着唱。请换一首有人声的歌。
- `error.adaptSource` 这个版本不能这样处理，请选择完整的语音或歌曲版本。
- `error.museScoreMissing` 导出乐谱需要 MuseScore 4。请从 musescore.org 安装，或用 YOVOICE_MUSESCORE 指向它的程序。
- `error.sheetExport` MuseScore 没写出乐谱：{detail}
- `error.adapterMissing` 这个作品用的 LoRA 已被删除，请重新选择或导入。
- `error.adapterInvalid` 这不是有效的 safetensors 文件，请选择 YuE2 的 LoRA 文件。
- `error.adapterUnsupported` 这个 LoRA 改的是 YuE2 没有的层（{detail}）。为 ComfyUI 的 YuE 节点做的 LoRA 不能在这里用，请选择为 YuE2 作曲或音色阶段训练的 LoRA。
- `error.adapterMixed` 这个文件同时包含作曲和音色两个阶段的权重。请使用只针对一个阶段的 LoRA。
- `error.adapterWrongPart` 这个 LoRA 属于另一个阶段，请在另一个列表里选择。
- `error.resingSource` 只有 YuE2 按旋律谱生成的版本能局部重唱，而且当前作品也要有旋律谱。
- `error.resingWhole` 速度、调、小节数或段落数改了，没法只换一段，请整首重新生成。
- `error.resingNoChange` 谱和歌词都和这一版一样，没有要重唱的地方。
- `error.imageInvalid` 请选择 JPEG、PNG 或 WebP 图片，大小不超过 8 MB。
- `error.resingAlign` 新唱的和原版差别太大，接不上。请整首重新生成，或换个种子再试。
- `error.replaySource` 只有用当前版本应用生成的 YuE2 版本才能重新渲染，请先重新生成一次。
- `error.alignLyrics` 这个版本没有可对齐的歌词
- `error.alignEmpty` 没能从人声里对上歌词，可以手动校准
- `error.engineUpgradeRequired` 该模型需要 {version} 及以上的推理内核，请在设置中更新内核。
- `error.aiProviderInvalid` AI 服务配置无效，请检查地址、名称和模型。
- `error.aiNotConfigured` 还没有可用的 AI 服务，请在“设置 › AI”中添加服务并选择模型。
- `error.aiAuth` AI 服务拒绝了密钥（HTTP {status}），请检查 API 密钥。
- `error.aiRateLimit` AI 服务暂时限流或额度不足。免费模型使用的人多时容易限流，请等一两分钟再试，或在写作栏换一个模型。
- `error.aiNetwork` 无法连接 AI 服务：{detail}
- `error.aiResponse` AI 服务返回错误（HTTP {status}）：{detail}
- `error.aiModelsPath` 这个服务没有模型列表，请直接填写模型名。
- `error.aiResultInvalid` AI 的结果无法使用：{detail}。请重试或换个说法。
- `error.aiTimeout` AI 服务在 {seconds} 秒内没有写完。
- `error.assistantMissing` 当前安装包未包含 AI 助手运行时，AI 写谱与写词暂不可用。
- `error.assistantProvider` 当前 AI 服务（ChatGPT 订阅）不能用于助手，请在设置里换用接口类服务。
- `error.codexMissing` 未找到 Codex CLI。请先安装 Codex（npm i -g @openai/codex 或 brew install codex），再点“检测”。
- `error.codexLoggedOut` Codex 尚未登录。点“用 ChatGPT 登录”，在浏览器中完成登录后再试。
- `error.codexFailed` Codex 运行失败：{detail}
- `error.codexLimit` ChatGPT 订阅的 Codex 用量已达上限或请求过于频繁，请稍后再试。
- `error.codexNoImage` Codex 没有生成图片：{detail}
- `error.aiFreeRate` 免费模型的使用次数暂时用完了，约 {seconds} 秒后会恢复，到时再试一次即可。
- `error.aiFreeBusy` 免费模型现在用的人太多，请稍等片刻再试，或在写作栏换一个模型。
- `error.aiFreePromptCap` 这次内容超过了免费模型单次请求的长度上限，重试也不会成功。可以缩短描述，或在 OrcaRouter 领取额度（orcarouter.ai/offers）或充值后换用付费模型。
- `error.aiFreeAccess` OrcaRouter 需要账号绑定一个注册较久的 GitHub 账号才能使用免费模型。请在 OrcaRouter 个人设置中绑定 GitHub，或充值后再用。
- `error.traceNotRunning` Trace Engine 没有运行。请安装或打开它，然后重试。
- `error.traceDenied` 请求在 Trace Engine 中被拒绝。
- `error.traceExpired` 请求没有及时获得批准，请重试。
- `error.traceFailed` Trace Engine 没有接受请求，请重试。
- `error.localApiPort` 端口需在 1024–65535 之间。
- `error.localApiPortInUse` 端口 {port} 已被其他程序占用，请换一个端口。
- `error.storageInsideApp` 数据目录不能放在应用安装目录内，避免更新时丢失。
- `error.storageTargetNotEmpty` 目标目录已存在且不为空，请选择空文件夹。
- `error.storageSame` 所选目录与当前数据目录相同。
- `error.storageInsideData` 新目录不能位于当前数据目录内，也不能包含当前数据目录。
- `error.storageRestartRequired` 数据目录已迁移，请完全退出 yovoice 并重新打开后再继续操作。
- `error.dataRootMissing` 数据目录已不存在或无法访问：{path}。如果在外置磁盘上请重新连接；目录被删除时请退出后重新打开 yovoice 选择处理方式。
- `error.diskFull` 磁盘空间不足，内容未能保存。请清理磁盘空间，或在“设置 › 存储”中清理残留、把数据目录迁移到空间更大的磁盘后重试。
- `error.unknown` 出了点问题，请重试。
<!-- errors:end -->
