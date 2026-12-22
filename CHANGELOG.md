# Changelog

各版本的重要更新记录。日常改动记入 `Unreleased`；发布前合并重复项，整理为简短的功能、改进和修复说明。

## [Unreleased]

### English

- YuE2 with a composition LoRA: the score is written and checked before singing. If the LoRA made YuE2 write a broken score (no key or meter), generation stops before spending minutes singing it and asks you to lower the LoRA strength. A good score is sung as before.
- Lyric meter: lines much longer than the other lines of the same section are listed under the lyrics with their syllable count, because they tend to sound rushed. Click one to select it.
- YuE2: the style field warns when the style piles up `no …` / `without …` / `avoid …` words, which don't keep instruments out and can make the singing sound choked. Ocho and the yovoice skill now name the instruments that play instead.
- Fixed the macOS app freezing with the window stuck and one CPU core at 100% (often right after switching pages) on macOS 26.0 and 26.1. That WebKit version loops forever working out styles when a page holding tooltips or menus is hidden; the app now avoids the pattern that triggers it (#275).
- YuE2 style packs: download *YuE2 Instrumental* (songs with no vocals), *YuE2 Real Audio* (a sound closer to a real recording) or *Ethio-Music-YuE2* (Ethiopian styles) under Settings › Models › LoRA, then click Use in Music › Advanced › LoRA to load them with the recommended strength. The packs are community-made and licensed CC BY-NC 4.0, so music made with them is for non-commercial use only.
- Importing a YuE2 LoRA detects whether it is for the composition or timbre stage and lists it there. Files it cannot map are rejected with the reason instead of failing at generation. Imported LoRAs can be deleted.
- Downloading style packs, importing and deleting LoRAs moved to a new LoRA tab under Settings › Models. The music inspector keeps only the composition and timbre LoRA pickers and their strengths; *Manage* opens the tab. Downloaded packs are listed in the pickers, and picking one applies its recommended strength and trigger word (and its other stage, if that stage has no LoRA yet).
- Style packs share the download queue with models: while another model or pack is downloading, a pack you download shows Queued and starts once the ones ahead finish. You can also cancel it while it waits.
- Melody score: move the vocal up or down an octave, or transpose the whole score by a semitone (notes, chords and key together). YuE2 sings in the register the vocal is written in, so switching between a male and a female voice needs the octave move; the score warns when the vocal sits outside YuE2's usual range, and Ocho suggests the move when the style's voice and the register disagree.
- Style packs *YuE2 Male Voice* and *YuE2 Female Voice* (composition stage, CC BY-NC 4.0) lean the lead toward one adult man or woman.
- LoRAs that hold both stages in one file, such as those made for ComfyUI's YuE nodes, and ntc-ai's slider files now import: both-stage files are split into a composition and a timbre LoRA with the same name.
- Melody score: pick a new key from a list instead of stepping by semitones. Each key moves up or down, whichever keeps the vocal in YuE2's usual range; transposing now reaches ±24 semitones. *Match chords of repeated sections* gives later choruses and other repeated sections the chords of their first appearance, moved to the section's key when it changed.
- Style packs *YuE2 Instrumental KTO* (composition, keeps instrumentals free of singing) and *GRVL Thunder* (both stages, a raspy female rock and soul voice), both CC BY-NC 4.0. Packs that need a trigger word show it, and *Use* adds it to the start of the style. LoRAs whose factors are named `lora_a` / `lora_b` now import.
- *Re-render the timbre* in a YuE2 version's menu renders the same song again with a new seed: the melody, arrangement and phrasing stay exactly as they were and only the sound changes, for a take whose composition you like but whose audio came out muddy or noisy. It works for versions generated from this release on.
- The yovoice skill has YuE2 tips from official docs and community tests: what style tags actually change, why `instrumental` in the style doesn't stop the vocals, matching syllables to notes, and when to use a LoRA.
- *Community Music* in the sidebar (below My Voices) lists songs shared to the yovoice community. Click a sleeve to play it on a 3D turntable: drag the tonearm to seek, hold the record to scratch, and drag the background to look around. A readout under the deck shows the groove passing under the stylus, with speed, radius, level and time. Aligned lyrics follow the song word by word, and clicking a line plays from there. Sort by newest or most played, filter by tag or title, like songs, and after signing in under Settings › Community show only your own shares.
- Community Music keeps the songs you've played on this computer, so playing one again, seeking or switching back starts right away without downloading it again. The cache stays under 512 MB, removes the songs not played for the longest first, and counts as Cache under Settings › General › Storage.
- Ocho and the yovoice skill know more music theory for melody scores: chords in each key, common pop progressions (including the 4536251 and canon progressions), colour chords, melody shape, a last-chorus key lift, and how to fit Mandarin tones to the melody so words stay clear. Ocho can also write in the manner of 2000s Mandopop (China-wind pop, piano R&B, soulful R&B, opera-fused hip-hop, soaring ballads, clear-voiced band pop) from those styles' musical traits, without naming or imitating any singer.
- AI requests no longer time out: a long chat with Ocho that takes many steps, or a slow writing or image request, is no longer cut off after 10 minutes. Stop one yourself if it gets stuck.
- When a model or engine download can't reach its source (for example, the site is blocked or points to this computer), the error now names the address and suggests checking the network, proxy or hosts file, instead of showing an unknown error.
- If yovoice was force-quit, or the computer restarted or lost power, the next start no longer reports it as a crash or prompts you to file one. The feedback dialog and the prefilled issue call it an unclean exit; only an exit that left crash output counts as a crash.
- XTTS v2 now speaks Chinese: the text is converted to tone-numbered pinyin first, as the original XTTS does, and numbers are read out in Chinese. Before, it produced only a few drawn-out sounds and stopped. A character with several readings can still be misread inside a word. Japanese and Korean are no longer offered for XTTS, because their speech came out wrong.
- Share to community dialog: the community terms checkbox now stays pinned in the footer beside the Share button instead of scrolling out of view on shorter windows, and the default title uses the work's current name after renaming.
- The model picker warns when the chosen model is close to or larger than your GPU's memory, with the model size and the memory the engine reported. A model that doesn't fit can make a take run for hours and then fail. New music works default to ACE-Step 1.5 Turbo Q8 (6.19 GB) instead of BF16 (10.09 GB), which is too big for a 10 GB card. GPU memory is read when the engine starts on CUDA.
- History shows the reference voice each take used, and exporting a take adds the voice name to the default file name.
- New speech model Fish Audio S2 Pro (Q8 6.32 GB / BF16 10.23 GB): default voice and voice cloning in 80+ languages, 44.1 kHz output. Write directions such as [whispering] or [laughing] in square brackets in the text; long text is never split inside a bracket. Cloning requires the reference transcript. 12 GB+ VRAM is recommended, and the weights are for research and non-commercial use only. Built with Fish Audio.
- New music model MiniMax-Music3 (Q4 8.45 GB / Q8 13.54 GB): sung songs from a style description and lyrics, 10–300 seconds. It needs lyrics and has no instrumental mode. Its community licence asks that published songs be labelled as AI-generated.
- New sound effect model MOSS-SoundEffect v2 (Q8 4.00 GB / BF16 6.63 GB): sound effects from a Chinese or English description, up to 30 seconds.
- YuE2 gains the *Guidance scale* and *Lyrics guidance scale* options under Music › Advanced; lyrics guidance scale appears once the engine supports it.
- Inference engine upgraded to audio.cpp v0.9.9. Click Upgrade to v0.9.9 in Settings › Inference engine; downloaded models do not need downloading again.
- New music models ACE Music V1 Flash (songs or instrumentals up to 5 minutes; requires visible ACE Music attribution; lower memory use with `mem_saver_level` under Settings › Inference engine) and YuE2 RS-FTW 4.6B v2 (a larger YuE2, non-commercial; YuE2 3B style packs and LoRAs don't load on it).
- *Change voice*: replace the speaker in a speech take or an uploaded recording with a voice from your reference library, keeping the words, tone and timing. It uses the CosyVoice 3 download you may already have; no transcript needed. Also `yovoice convert-voice`.
- *Sing new lyrics*: give a song new Chinese or English lyrics on the same melody, sung in a voice from your reference library over the original backing track. Needs the new optional model YingMusic-Singer-Plus (Q8 1.57 GB / F16 1.87 GB; CC BY 4.0 plus Stability AI Community License terms) and BS-RoFormer; song plus reference up to 185 seconds. These versions can't be shared to the community yet. Also `yovoice relyric`.
- New optional model Beat This! (8 MB or 81 MB, MIT): *Transcribe to MIDI* hears the beats and bar lines from the song itself instead of working them out from the notes. It is used automatically once installed.
- Fish Audio S2 Pro uses far less VRAM when decoding long passages: about 0.5 GB instead of 4.5 GB, by decoding in windows. Set *codec_window_frames* to 0 under Settings › Inference engine for the previous behaviour.
- Fixed CosyVoice 3 skipping sentences in long text: it now splits at about 300 English characters or 80 Chinese characters instead of 600.
- Settings › General › Features can now hide *Community music* on its own. Sharing your songs to the community still works. Hiding *Music generation* hides Community music too.
- Songs YuE2 sang from a melody score now get word-by-word lyric timing on the playback page without the Lyric Aligner. Each line is matched to its notes in the score (YuE2 sings one syllable per note), its start is taken from the vocals heard in the song or from your line sync, and the words inside follow the notes' rhythm, keeping held notes, syncopation and rests. Auto-align still takes priority when you run it.
- Songs with lyrics must now be shared with aligned lyrics: the *Share without lyrics* option is gone, and a song whose lyrics aren't aligned (with Auto-align, line sync or word editing) can't be shared until they are. Instrumentals are shared as before.
- Community Music now stays in sync with the server: coming back to the page or to the window fetches the latest songs, likes and play counts without interrupting what's playing. Before, the list only changed when you changed the sort or filters.
- *Transcribe to MIDI* now asks a few things first: which MuScriptor model to use (new optional *Medium*, 1.2 GB, and *Large*, 5.5 GB, are more accurate and slower; the largest installed is the default), whether to transcribe only the instrument groups you can hear so it doesn't invent parts, and whether to snap notes to the beat. Your choices are remembered.
- Transcribed MIDI now follows the song's beat: the tempo, meter and key are found from the notes, bar 1 starts with the song, and a song that speeds up or slows down gets a tempo change per bar instead of drifting off the bar lines. Before, every transcription came out at one fixed tempo in 4/4.
- A *Beats and bars* panel on transcribed score projects fixes a wrong guess: halve or double the tempo, type it, pick the meter, move the bar line a beat earlier or later, or change the snapping. Each change re-reads the original transcription, and Undo goes back one step.
- Beats and bars now follow MuScriptor's options. When the playing speeds up and slows down, choose *Follow the playing* (a tempo change per bar) or *One tempo* (the whole song at one tempo, for a song that should be steady). A *Tidy notes* row snaps to the grid (the new default *Auto* picks the grid the notes already lean toward, from quarter notes to thirty-second notes and triplets), sets how far notes move toward it, closes short rests, and drops the empty bars before the first note. When bars are dropped, the stem preview skips the same stretch of the original so it still lines up. The CLI gets `--quantize auto`, `--quantize-strength`, `--fill-gaps`, `--trim-leading-bars`, `--fixed-tempo` and `--meter`.
- Score projects can be exported as sheet music: *Export › Sheet music PDF (MuseScore)* in the desktop app, or `yovoice score sheets`, engraves the score with MuseScore 4 into a folder with a full score, a PDF per part, tablature for guitar and bass, MusicXML and MIDI. MuseScore 4 is not bundled; install it from musescore.org.
- The stem studio for a transcription has a muted *Metronome* track: unmute it to hear whether the bars line up with the original.
- `yovoice to-midi` gains `--model`, `--instruments`, `--quantize` and `--bpm`, and its output follows the detected beat too.
- Settings › AI services adds Rapid-MLX, a local server for Apple silicon Macs, next to Ollama and LM Studio. It defaults to `http://127.0.0.1:8000/v1`, needs no key and syncs its model list.
- New optional speech recognizer *MOSS-Transcribe-Diarize* (Settings › Models › Speech recognition, 2.26 GB): transcribes 50+ languages and tells speakers apart. The whole recording is recognized in one pass, so the labels (S01, S02, …) stay consistent; each subtitle line in the transcript editor shows its speaker, and SRT / WebVTT export, copy and `yovoice transcribe` include it. Lines start a new subtitle where the speaker changes (#284).

### 简体中文
- 新增可选语音识别模型 *MOSS-Transcribe-Diarize*（设置 › 模型 › 语音识别，2.26 GB）：50 多种语言，能区分说话人。整段录音一次识别，说话人编号（S01、S02……）前后一致；转写编辑页每行字幕标出说话人，导出 SRT / WebVTT、复制文字和 `yovoice transcribe` 都会带上。说话人切换处另起一行字幕（#284）。

- YuE2 用作曲 LoRA 时，先写谱并检查再演唱。LoRA 让 YuE2 写出坏掉的谱（缺调号或拍号）时，在演唱前停下，不再花几分钟把乱谱唱出来，并提示调低 LoRA 强度；谱面正常时和以前一样。
- 歌词节拍尺：比同段其他行长出一截的行会列在歌词下方并显示音节数，这样的行唱起来容易赶。点一下选中那一行。
- YuE2：风格里堆了 `no …`、`without …`、`avoid …` 这类否定词时，风格栏会提示：这些词挡不住乐器，还可能让演唱发闷。Ocho 和 yovoice 技能改为直接写出要哪些乐器。
- 修复 macOS 26.0、26.1 上应用卡死、窗口不响应、一个 CPU 核满载的问题（常在切换页面后出现）。这个版本的 WebKit 在隐藏含提示或菜单的页面时，样式计算会陷入死循环；应用现在避开了触发它的写法（#275）。
- YuE2 风格包：在“设置 › 模型 › LoRA”下载 *YuE2 Instrumental*（无人声的纯音乐）、*YuE2 Real Audio*（更像真实录音）或 *Ethio-Music-YuE2*（埃塞俄比亚风格），再在“音乐 › 高级设置 › LoRA”点“使用”按推荐强度挂上。风格包由社区制作，许可为 CC BY-NC 4.0，做出的音乐只能非商业使用。
- 导入 YuE2 LoRA 时会识别它属于作曲还是音色阶段，放进对应列表；无法对应的文件会直接说明原因拒绝，不再到生成时才失败。导入的 LoRA 可以删除。
- 下载风格包、导入和删除 LoRA 移到“设置 › 模型”新增的 LoRA 标签页。音乐检查器里只留作曲和音色两个 LoRA 下拉框和强度，点“管理”打开这个标签页。已下载的风格包直接在下拉框里选，选中时套用包的推荐强度和触发词（包里另一个阶段还没选时一起选上）。
- 风格包和模型共用一个下载队列：别的模型或风格包在下载时，点下载的风格包会显示“排队中”，等前面的下完自动开始，也可以取消排队。
- 旋律谱：人声可以升降一个八度，整首可以升降半音（音、和弦、调一起移）。YuE2 按人声线所在的音区唱，换男女声要移八度；人声超出 YuE2 常用音区时旋律谱会提示，风格里的人声和音区对不上时 Ocho 会建议移八度。
- 新增风格包 *YuE2 Male Voice*、*YuE2 Female Voice*（作曲阶段，CC BY-NC 4.0），让主唱偏向一位成年男声或女声。
- 两个阶段装在一个文件里的 LoRA（如为 ComfyUI 的 YuE 节点做的）和 ntc-ai 的滑杆文件现在可以导入：双阶段文件会拆成同名的作曲、音色两个 LoRA。
- 旋律谱：换调改成从列表里选调，不用再一个半音一个半音地点。每个调往上还是往下移，取让人声留在 YuE2 常用音区的方向；移调范围扩到 ±24 半音。新增“统一重复段落的和弦”：后面的副歌等重复段落改用第一次出现时的和弦，段落换了调时按调移过去。
- 新增风格包 *YuE2 Instrumental KTO*（作曲阶段，让纯音乐不出人声）和 *GRVL Thunder*（两个阶段，沙哑有力的女声摇滚与灵魂乐），都是 CC BY-NC 4.0。需要触发词的包会显示触发词，点“使用”时补到风格开头。因子名写成 `lora_a` / `lora_b` 的 LoRA 现在可以导入。
- YuE2 版本菜单里新增“换个音色重新渲染”：用新的种子把同一首歌再渲染一遍，旋律、编曲和唱法完全不变，只换声音。适合作曲满意、但声音发糊或有杂音的版本。从这个版本起生成的歌曲可以使用。
- yovoice skill 补充了来自官方文档和社区对照测试的 YuE2 经验：哪些风格词真正起作用、为什么风格里写 `instrumental` 挡不住人声、字数与音符对齐、什么时候该用 LoRA。
- 侧栏“我的声音”下面新增“社区音乐”，列出分享到 yovoice 社区的歌。点封套在 3D 唱机上播放：拖唱臂跳到别处，按住唱片可以搓碟，拖空白处转视角。唱机下面的读数显示唱针下正经过的纹路，以及转速、半径、电平和时间。对齐过的歌词逐字跟着走，点一句从那里放。可以按新到或热门排序，按标签和歌名筛选，喜欢一首歌；在“设置 › 社区”登录后可以只看自己的分享。
- 社区音乐会把放过的歌存在本机：再放、拖动或切回来都能马上放，不用重新下载。缓存最多占 512 MB，超出时先删最久没放的，算在“设置 › 常规 › 存储”的“缓存”里。
- Ocho 和 yovoice skill 写旋律谱时懂更多乐理：各调的和弦、常用流行进行（含 4536251、卡农进行）、离调与借用和弦、旋律走向、最后一遍副歌升调，以及怎样让旋律顺着普通话声调走、不倒字。也能按 2000 年代华语流行的做法写歌（中国风、钢琴 R&B、灵魂 R&B、融合京剧的嘻哈、高音域抒情、清亮乐队流行），只借音乐手法，不写歌手名、不模仿嗓音。
- AI 请求不再设超时：和 Ocho 对话时步骤多的长任务、较慢的写作或生成图片请求，不会再到 10 分钟就被打断。卡住时可以手动停止。
- 下载模型或引擎时连不上下载源（比如网站被屏蔽，或被指到了本机），现在会说清连不上哪个地址，并提示检查网络、代理或 hosts，不再显示未知错误。
- yovoice 被强制结束、电脑重启或断电后，下次启动不再当作崩溃提示反馈。反馈窗口和预填的 issue 会写成“没有正常退出”，只有留下崩溃输出的才算崩溃。
- XTTS v2 能念中文了：正文先按原版 XTTS 的做法转成带声调的拼音，数字读成中文。之前只会念出几个拖长的音就停下。多音字在词里仍可能读错。XTTS 不再提供日语和韩语，这两种语言念出来不对。
- 分享到社区弹窗：社区条款勾选框固定在底栏“分享”按钮左侧，窗口较矮时不再被滚出视野导致看不出按钮为何置灰；作品改名后分享旧版本，默认标题改用作品当前名称。
- 选模型时，如果所选模型接近或超过显卡显存，模型下方会提示，并给出模型大小和推理内核报告的显存。装不下的模型可能一首歌跑好几个小时，最后还失败。新建音乐作品的默认模型从 ACE-Step 1.5 Turbo BF16（10.09 GB）改为 Q8（6.19 GB），BF16 对 10 GB 显卡太大。显存在 CUDA 推理内核启动时读取。
- 历史记录显示每一版用的参考音色，导出时默认文件名会带上音色名。
- 新增语音模型 Fish Audio S2 Pro（Q8 6.32 GB / BF16 10.23 GB）：80 多种语言的默认音色与音色克隆，44.1 kHz 输出。正文里可用方括号写语气，如 [whispering]、[laughing]，长文分段不会切开方括号。克隆需填写参考原文。建议 12 GB 以上显存，权重仅限研究与非商业用途。Built with Fish Audio。
- 新增音乐模型 MiniMax-Music3（Q4 8.45 GB / Q8 13.54 GB）：按风格描述和歌词生成演唱歌曲，时长 10–300 秒。必须填歌词，不能生成纯音乐。它的社区许可要求公开发布的歌曲注明由 AI 生成。
- 新增音效模型 MOSS-SoundEffect v2（Q8 4.00 GB / BF16 6.63 GB）：用中文或英文描述生成音效，最长 30 秒。
- YuE2 在“音乐 › 高级”里新增*引导强度*和*歌词引导强度*；歌词引导强度要等引擎支持后才显示。
- 推理内核升级到 audio.cpp v0.9.9。在“设置 › 推理引擎”点“升级到 v0.9.9”即可，已下载的模型不用重新下载。
- 新增音乐模型 ACE Music V1 Flash（歌曲或纯音乐，最长 5 分钟；使用处需注明 ACE Music；内存不够时在“设置 › 推理引擎”调 `mem_saver_level`）和 YuE2 RS-FTW 4.6B v2（更大的 YuE2，仅限非商业使用；YuE2 3B 的风格包和 LoRA 不能加载在它上面）。
- 换音色：把语音版本或上传录音里的说话人换成参考音频库里的音色，内容、语气和节奏不变。用的就是 CosyVoice 3 模型，已下载的不用重下，也不需要原文。命令行为 `yovoice convert-voice`。
- 改词换唱：给一首歌填上新的中文或英文歌词，按原旋律用参考音频库里的音色唱，再叠回原伴奏。需要新增的可选模型 YingMusic-Singer-Plus（Q8 1.57 GB / F16 1.87 GB；CC BY 4.0，另含 Stability AI 社区许可条款）和 BS-RoFormer；歌曲加参考音频最长 185 秒。这样的版本暂时不能分享到社区。命令行为 `yovoice relyric`。
- 新增可选模型 Beat This!（8 MB 或 81 MB，MIT）：“转为 MIDI”直接从歌里听出节拍和小节线，不再从音符里推算。装好后自动使用。
- Fish Audio S2 Pro 念长段落时，解码显存从约 4.5 GB 降到约 0.5 GB（分窗解码）。想恢复原来的方式，在“设置 › 推理引擎”把 *codec_window_frames* 设为 0。
- 修复 CosyVoice 3 念长文本时漏句：分段从 600 字符改为英文约 300 字符、中文约 80 字。
- 现在可以在“设置 › 常规 › 功能显示”里单独隐藏“社区音乐”。隐藏后仍可把歌曲分享到社区。隐藏音乐生成时，社区音乐也一并隐藏。
- YuE2 按旋律谱唱的歌，不装歌词对齐模型也有逐字歌词时间。每句歌词先对到谱上的音符（YuE2 一个音唱一个音节），句子从哪里开始以歌里听到的人声或你的逐行校准为准，句内的字按音符节奏走，长音、切分和休止都保留。用过一键对齐时仍以对齐结果为准。
- 有歌词的歌现在必须带着对齐过的歌词分享到社区：去掉了“不带歌词分享”，歌词没对齐（一键对齐、逐行校准或逐字编辑都算）时不能分享。纯音乐照常分享。
- 社区音乐会和服务端同步了：切回这一页或窗口回到前台时会取一次最新的歌、喜欢和播放次数，不打断正在放的歌。以前只有换排序或筛选时列表才会变。
- “转为 MIDI”开始前会先问几件事：用哪个 MuScriptor 模型（新增可选的 *Medium* 1.2 GB 和 *Large* 5.5 GB，更准也更慢；默认用装了的最大那个）、是否只转听得到的几组乐器（避免凭空多出声部）、是否把音对齐节拍。这些选择会记住。
- 转出的 MIDI 现在跟着歌曲的节拍走：速度、拍号和调性从音符里找出，第一小节从歌曲开头算起，忽快忽慢的歌每小节带自己的速度，不再越走越偏离小节线。以前一律按固定速度、4/4 拍排。
- 转写来的编曲作品多了“节拍与小节”面板，用来纠正判错的地方：速度减半或加倍、直接输入速度、选拍号、把小节线提前或推后一拍、改对齐方式。每次调整都重新读取原始转写，撤销可以退回一步。
- 节拍整理对齐 MuScriptor 的选项。演奏忽快忽慢时，可以选“跟着演奏”（每小节一个速度）或“一个速度”（整首按一个速度排，适合本该稳定的歌）。新增“整理音符”一行：对齐网格（新的默认“自动”会挑音符本来最贴近的网格，从四分到三十二分音符和三连音）、对齐力度、补齐短休止、去掉开头空小节。去掉空小节后，分轨试听里的原曲也跳过同一段，仍然对得上。命令行新增 `--quantize auto`、`--quantize-strength`、`--fill-gaps`、`--trim-leading-bars`、`--fixed-tempo` 和 `--meter`。
- 编曲作品可以导出乐谱：桌面端“导出 › 乐谱 PDF（MuseScore）”或 `yovoice score sheets` 用 MuseScore 4 排版到一个文件夹，含总谱、各声部 PDF、吉他和贝斯的六线谱、MusicXML 和 MIDI。MuseScore 4 不随 yovoice 附带，需从 musescore.org 安装。
- 转写结果的分轨工作台多了一条默认静音的“节拍器”轨，打开就能听出小节和原曲对不对得上。
- `yovoice to-midi` 新增 `--model`、`--instruments`、`--quantize` 和 `--bpm`，输出同样按检测到的节拍排小节。
- “设置 › AI 服务”新增 Rapid-MLX（Apple 芯片 Mac 上的本地服务），与 Ollama、LM Studio 并列。默认地址 `http://127.0.0.1:8000/v1`，无需密钥，可同步模型列表。

## [0.10.0] - 2026-12-01

### English

- New voice model CosyVoice 3 (0.5B, Q8 2.26 GB): clones a reference voice in Chinese, English, Japanese, Korean, German, Spanish, French, Italian, Russian and Cantonese. Add the reference transcript to stay closer to the original, or write a delivery instruction such as "请用广东话表达。" to change dialect, emotion or pace. Speed is under Advanced.
- Inference engine upgraded to audio.cpp v0.9.7 (required by CosyVoice 3). The Linux build works again on Ubuntu 24.04 and other systems with glibc 2.38 or later, and the `.deb` now declares that requirement so `apt` refuses older systems up front. Click Upgrade to v0.9.7 in Settings › Inference engine; downloaded models do not need downloading again.
- Model downloads queue up: clicking Download while another model is downloading adds it to the queue, and queued downloads can be paused or cancelled.
- Report a problem: after the app or engine stops unexpectedly, yovoice offers to report it on next launch. Settings › Logs › Report a problem exports a diagnostics package with the engine's error output and system crash reports, and opens a pre-filled GitHub issue.
- macOS and Windows check for updates through a small file published with each release instead of the GitHub API, so shared networks that hit GitHub's hourly limit no longer fail to update.
- New AI services OpenCode Zen (pay as you go) and OpenCode Go (subscription); the model list only shows models the selected protocol can call when the gateway says so.
- Songs with unaligned lyrics show Align lyrics in the player bar; if the alignment model is missing, it opens Settings to download it.
- Windows: the title bar, menus and native dialogs follow the active theme, including dark themes and system appearance changes, and launch without a white flash.
- Fixes: Transcribe to MIDI now says no notes were recognized instead of reporting an unreadable MIDI file.

### 简体中文

- 新增语音模型 CosyVoice 3（0.5B，Q8 2.26 GB）：克隆参考音色，支持中、英、日、韩、德、西、法、意、俄语和粤语。填写参考原文更贴近原声，也可以写演绎指令（如“请用广东话表达。”）改变方言、情绪或语速；语速在“高级”里调。
- 推理内核升级到 audio.cpp v0.9.7（CosyVoice 3 需要）。Linux 版在 Ubuntu 24.04 等 glibc 2.38 及以上的系统上恢复可用，`.deb` 也声明了这一要求，旧系统在 `apt` 安装时就会提示。在“设置 › 推理引擎”点“升级到 v0.9.7”即可，已下载的模型不用重新下载。
- 模型下载可以排队：一个模型在下载时点别的“下载”会加入队列，排队中的任务可以暂停或取消。
- 反馈问题：应用或推理引擎意外退出后，下次启动会提示反馈。“设置 › 日志 › 反馈问题”导出带引擎错误输出和系统崩溃报告的诊断包，并打开已填好信息的 GitHub issue。
- macOS 和 Windows 改为从每个版本附带的小文件检查更新，不再依赖 GitHub 接口，多人共用网络用光 GitHub 每小时查询次数时也能正常更新。
- 新增 AI 服务 OpenCode Zen（按量计费）和 OpenCode Go（订阅套餐）；网关标明接口时，模型列表只显示当前协议能调用的模型。
- 有歌词、还没对齐的歌曲在播放栏直接显示“对齐歌词”；没下载对齐模型时点它会带你去设置下载。
- Windows：标题栏、菜单和原生对话框跟随当前主题（包括深色主题和系统外观切换），启动时不再闪白。
- 修复：“转为 MIDI”没听出音符时改为提示没有识别出音符，不再误报无法读取 MIDI 文件。

## [0.9.0] - 2026-11-22

### English

- Fix data loss: generating speech no longer deletes older takes after ten versions. API history and completed story takes are also kept until you delete them.
- New speech model Audio8 TTS Realistic 0.6B (Q8 / BF16): default voice and voice cloning in 11 languages with automatic detection, 44.1 kHz output; cloning needs the reference transcript.
- Ming 3.0 TTS adds control modes: built-in voices from a list (some with emotion variants), emotion, dialect (Cantonese, Sichuan-Chongqing), speed / pitch / volume and free-form instructions, plus tags such as [Laughter] in the text. Qwen3 CustomVoice labels its optional instructions as style guidance.
- Reference audio: drag in a file or pick generated speech from history, audition it, select an excerpt and edit its transcript. Saved references keep their source and still work after the original generation is deleted. The picker says when the library is empty or a search finds nothing.
- Generation history shows model tags and a read-only view of the saved text, time, seed and parameters, with JSON export.
- Story narration evens out each line's loudness as it is generated. Importing a book recognizes “Name: line” scripts and casts each name as a role, and Import book is also in the New project menu.
- Sharing a song to the community can skip lyrics, so unaligned lyrics no longer hold up sharing.
- Scores: exporting large scores to MIDI is faster, stem export refuses to overwrite existing files, and cancelling rendering stops promptly without saving a WAV.
- CLI model downloads use the saved download source; a failed download no longer changes it.
- macOS: switching the interface language relabels the whole menu bar right away. Windows: when GitHub rate-limits update checks, the app says so and when to try again.
- Fixes: Linux freezing on WebKitGTK 2.50 when opening the Model menu or leaving Settings, and the first-run tour spotlight on Linux; the microphone staying on after quickly cancelling a recording or leaving the page; dropped characters when typing fast in a draft; enabling the Local API right after changing its port; clipped labels in Expression options, the Speech sidebar and Settings › Assets tables; errors when switching pages quickly.

### 简体中文

- 修复音频丢失：语音生成不再在十个版本后删除较早的版本；接口历史和已完成的故事逐句版本也一直保留，直到你自己删除。
- 新增语音模型 Audio8 TTS Realistic 0.6B（Q8 / BF16）：默认音色与音色克隆，自动识别 11 种语言，44.1 kHz 输出；克隆需填写参考原文。
- Ming 3.0 TTS 新增控制方式：从列表选内置音色（部分可选情感）、情感、方言（粤语、川渝话）、语速 / 音高 / 音量和自由指令，正文可插入 [Laughter] 等标签。Qwen3 CustomVoice 的可选指令改称“风格指导”。
- 参考音频：可以拖入文件，或从生成历史里选语音，试听、截取节选并编辑原文；保存的样本保留来源，删除原生成记录后仍可使用。参考音频库为空或搜索没有结果时会提示。
- 生成历史显示模型标签，可查看保存的文字、时间、随机种子与参数，并导出 JSON。
- 故事配音逐句生成时统一响度；导入小说能识别“角色：台词”格式的剧本并按名字分角色，“新建作品”菜单里也能直接导入小说。
- 分享歌曲到社区时可以不带歌词，歌词没对齐也能直接分享。
- 编曲：大谱子导出 MIDI 更快，分轨导出不再覆盖已有文件，取消渲染后及时停止、不保存 WAV。
- 命令行下载模型沿用已保存的下载来源，下载失败不再改动它。
- macOS 切换界面语言后整个菜单栏立即换成新语言；Windows 上 GitHub 限制更新检查时，会说明原因和可重试的时间。
- 修复：Linux 在 WebKitGTK 2.50 上打开模型菜单或离开设置时卡死，以及首次引导的聚光遮罩错位；快速取消录音或离开页面后麦克风仍开着；快速输入作品正文时丢字；改完本地接口端口后马上开启不生效；演绎选项、语音侧栏和“设置 › 资源”表格的文字被截断；快速切换页面时报错。

### 贡献者 / Contributors

@leemysw @david-bowiegxw

## [0.8.0] - 2026-11-15

### English

- Share songs to the yovoice community from the player or version menu: sign in through your browser, add a title, tags and a license, and the version goes up for review with its aligned lyrics. Reference voices are never included. Ocho offers to share a song once it finishes, and Settings › Community lists what you have shared and its review status.
- Song covers are drawn from the song's own loudness, the same as on the community page, and are embedded in exported FLAC and M4A files and used for library records.
- Keyboard shortcuts: a new Settings › Keyboard shortcuts tab lists every shortcut by area. Change keys, see conflicts and system-reserved keys, restore defaults, turn areas off, and export or import with a preview. Press ⌘/ (Ctrl+/) to see the shortcuts for the current page. Shortcuts no longer fire behind dialogs, swallow ⌥ / AltGr characters or interfere with typing, and some defaults moved off system and input-method keys.
- Six themes in Settings › General › Appearance: Paper, Ink, Lagoon, Sand, Sage and Abyss. Match system uses Paper or Ink, and the macOS title bar follows the theme.
- Transcribing a video keeps the picture: it plays on top with the current subtitle, the lines scroll below. Transcript editing gains continuous playback that skips long silences, undo and redo, and Delete at the end of a line to join the next one.
- New speech recognition models: Qwen3 ASR 1.7B, Confucius4-R2T2 and Parakeet TDT 0.6B v3 (the last two need engine v0.9.3). Settings › Models brings all model kinds into one tab and opens on a Defaults sub-tab, where you choose the recognizer and the vocal separation used for lyric alignment — HTDemucs 6-stem is a much faster option than the default BS-RoFormer.
- Smart lyric alignment is faster and more accurate: aligning again reuses separated vocals, long songs no longer drift toward the end, and bracketed notes in lyrics such as sound effects are skipped (songs with such notes need aligning again).
- Story narration can even out role volumes when exporting a track, and Balance role levels keeps the differences you set between lines of the same role.
- The song player's top bar is lighter, with a stop button on the lyric tools while aligning. The bottom player is tidier, and in single-track projects the buttons beside play switch to the previous or next version.
- Speech generation shows loading, synthesis and saving separately, with model residency, idle unloading and streamed audio duration.
- Fixes: Windows updates no longer leave `.yovoice-update.*` folders behind; the sidebar button no longer stays in the macOS title bar over the player; long style tags in the music inspector wrap instead of overflowing; dialog backgrounds are no longer blurred into blocks on macOS.

### 简体中文

- 修复修改本机接口端口后直接点击启用无效的问题，现在单击即可在新端口启动接口。
- 加快大型乐谱导出 MIDI 的速度，导出内容保持不变。
- 可以从播放器或版本菜单把歌曲分享到 yovoice 社区：在浏览器里登录，填写标题、标签和使用许可后连同对齐过的歌词提交审核，参考音色不会上传。歌曲生成好后 Ocho 会提示分享；设置 › 社区里可以查看分享过的作品和审核状态。
- 歌曲封面按这首歌自己的响度起伏来画，和社区页一致；导出的 FLAC、M4A 和作品库唱片封套都用这张封面。
- 快捷键：设置新增“快捷键”标签，按功能区列出全部快捷键，可修改、提示冲突与系统占用、恢复默认、按功能区关闭，导入导出时先预览变化；任意页面按 ⌘/（Ctrl+/）查看当前页可用的快捷键。快捷键不再作用到弹窗背后、不再吞掉 ⌥ / AltGr 打的字符或妨碍打字，部分默认按键避开了系统和输入法。
- 设置 › 常规 › 外观新增纸白、夜墨、青岸、宣纸、苔绿、深海 6 套主题，默认跟随系统用纸白或夜墨，macOS 标题栏也跟着换色。
- 转写视频时保留画面：上面播放画面并叠加当前字幕，下面滚动字幕。转写编辑支持连续播放并跳过长静音、撤销重做，以及在行尾按 Delete 合并下一行。
- 新增语音识别模型 Qwen3 ASR 1.7B、Confucius4-R2T2 和 Parakeet TDT 0.6B v3（后两个需要 v0.9.3 内核）。“设置 › 模型”把各类模型合到一个标签，首先打开“默认模型”子页，可选语音识别模型和歌词对齐用的人声分离；HTDemucs 6-stem 比默认的 BS-RoFormer 快很多。
- 歌词“智能对齐”更快更准：再次对齐直接用已分离的人声，长歌后半段不再错位，歌词里括号括起来的音效等注释不参与对齐（有这类注释的歌需要重新对齐）。
- 故事配音导出音轨时可以统一各角色音量；“均衡角色音量”保留同一角色几句之间手动调的差别。
- 歌曲播放页顶栏更轻，对齐时歌词工具按钮变成停止按钮；底部播放器更紧凑，单轨作品里播放键两侧改为切换上一版、下一版。
- 语音生成分别显示加载、合成和保存阶段，以及模型驻留、空闲卸载和流式收到的音频时长。
- 修复：Windows 更新不再留下 `.yovoice-update.*` 文件夹；macOS 播放页标题栏不再残留侧栏按钮；音乐检查器里较长的风格标签换行，不再超出面板；macOS 上弹窗背后的页面不再糊成方框。

### 贡献者 / Contributors

@leemysw @zoyluoblue @david-bowiegxw

## [0.7.0] - 2026-11-11

### English

- Transcripts are saved and listed like your other work. Edit subtitles as plain text: Enter splits a line, Backspace at the start joins it, with find and replace, undo and line playback; changes save automatically. You can record on the Transcribe page, pick the track of multi-track files, and turn on loudness normalization or vocal isolation for quiet recordings or background music.
- Transcribe accepts audio and video up to 4 GB and 1 hour by default; the limits and how lines are split can be changed in Settings › General › Transcribe. Lines no longer leave the last characters of a sentence on their own.
- Local models: scan a folder and register the matching models in one step, or convert IndexTTS 2.0 / 2.5 checkpoints on your device. Imports show verification progress and catch a wrong IndexTTS version early.
- Model downloads can be paused, resumed and cancelled one by one and keep their version. Updates verify the whole new package before replacing the old one, and choosing an existing download folder recovers verified packages in the background.
- Starting with the next update, macOS and Windows download a much smaller patch when you are on the previous stable version; if the patch can't be applied, the full package is used.
- CLI: `yovoice generate` now makes songs and sound effects with ACE-Step, YuE2 and Stable Audio 3, and new `yovoice transcribe`, `yovoice separate` and `yovoice to-midi` commands turn audio into subtitles, stems and MIDI. The Agent Skill covers them all.
- YuE2 songs vary more: a new seed for every score, more song forms for instrumentals, styles up to 2000 characters, and a new Song shape section for language, tempo and structure. Ocho steers new songs away from the genre and tempo of earlier ones.
- With ModelScope as the download source, YuE2, SheetSage2, Ming 3.0 TTS, Phonon and ACE-Step 1.5 XL Turbo (BF16) download from ModelScope too.
- Progress bars follow the app theme and no longer show step counts as file sizes.
- Fixes: custom data folders with Chinese characters on Windows; choosing PNG, JPEG and WebP images for “Style from image” on macOS, with each import dialog filtering its own formats; a `host.log` check of the local service when the macOS window fails to load.

### 简体中文

- 语音转写结果像作品一样保存和列出。像改文档一样编辑字幕：回车拆分、行首退格合并，可查找替换、撤销、点行试听，改动自动保存。转写页可直接录音；多音轨文件可选择音轨；可选响度归一化和预先提取人声，应对音量偏小或带背景音乐的录音。
- 语音转写默认支持 4 GB、1 小时以内的音频和视频，上限和字幕断行方式可在“设置 › 常规 › 语音转写”调整；不再把一句话最后一两个字单独断成一行。
- 本地模型：扫描目录后一次确认并登记匹配的模型，也可在本机把 IndexTTS 2.0 / 2.5 检查点转换为可用模型。导入时显示校验进度，并提前提示 IndexTTS 版本选错。
- 模型下载可逐个暂停、继续和取消，并保留所选版本。更新完整校验新包后才替换旧包；重新选择已有的下载目录时，会在后台校验并恢复已有模型包。
- 从下一次更新起，macOS 和 Windows 在上一正式版上升级只需下载体积小得多的差分包；补丁无法应用时自动改用完整更新包。
- 命令行：`yovoice generate` 支持用 ACE-Step、YuE2 和 Stable Audio 3 写歌和生成音效；新增 `yovoice transcribe`、`yovoice separate` 和 `yovoice to-midi`，把音频转成字幕、分轨和 MIDI。Agent Skill 同步说明。
- YuE2 歌曲更多变：每次写谱换新种子，纯音乐曲式更丰富，风格描述最多 2000 字，新增“歌曲展开”可选语言、速度和结构；Ocho 写新歌时会避开已有作品的流派和速度。
- 下载来源选 ModelScope 时，YuE2、SheetSage2、Ming 3.0 TTS、Phonon 和 ACE-Step 1.5 XL Turbo（BF16）也从 ModelScope 下载。
- 进度条统一使用应用主题，不再把段数显示成文件大小。
- 修复：Windows 含中文的自定义数据目录启动时被误报为不存在；macOS「看图取风格」无法选择 PNG、JPEG 和 WebP，各导入窗口改按自身支持的格式筛选；macOS 窗口加载失败时把本地服务检查结果写入 `host.log`。

### 贡献者 / Contributors

@leemysw @david-bowiegxw

## [0.6.0] - 2026-11-09

### English

- Speech recognition and subtitles with the optional Qwen3 ASR 0.6B model (30 languages): a new Transcribe page turns audio or video into timed subtitles (SRT / WebVTT); “Recognize text” fills in a reference transcript; speech versions can export aligned subtitles.
- Stems: “Separate stems” splits a music version into drums, bass, vocals, guitar, piano and other (HTDemucs, with optional BS-RoFormer for cleaner vocals). The new full-screen stem studio plays all stems in sync with per-track waveform, volume, mute and solo. Stems can be exported to a folder with DAW-friendly names, separated again or deleted, and songs up to 10 minutes now separate reliably.
- “Transcribe to MIDI” (optional MuScriptor model, non-commercial) turns a music version into a score project with one track per instrument and sensible levels, so the lead melody is no longer buried.
- YuE2: hum a melody into a score, edit or hand-write the melody score in a large editor, re-sing only the changed bars, make up to 4 candidate takes, apply LoRAs, take style tags from an image, and tune Top P / Top K / repetition penalty.
- Export audio as FLAC or M4A as well as WAV, with title, lyrics, cover and an AI-generated note in the tags; version exports can also target audiobook, podcast or video loudness.
- “Listen while generating” for models that support streaming; Settings › Engine › Runtime sets threads, GPU device, idle unload and model-specific options. Kokoro gets a speaking-rate control.
- Long reference recordings open a section picker with the clearest part preselected.
- Import existing local GGUF models and SF2 sound fonts without copying them; models replaced by a catalog update can be rolled back to the earlier version.
- Interface: smoother transitions, a resizable side panel, Transcribe moved under Text to speech, simpler Settings copy, less CPU when idle, and a smaller install with a faster first screen.
- Reliability: automatic restore from backup, safer media deletion and data-folder moves, resumable downloads that survive network hiccups, no hang on quit, errors shown where they happen (Ocho panel, music player, dialogs), and a clear message instead of a blank window when the macOS window fails to load.

### 简体中文

- 可选语音识别模型 Qwen3 ASR 0.6B（支持 30 种语言）：新增“语音转写”页，把音频或视频转成带时间的字幕（SRT / WebVTT）；“识别文字”自动填写参考原文；语音版本可导出对齐的字幕。
- 分轨：“分离音轨”把音乐版本分成鼓、贝斯、人声、吉他、钢琴和其他六轨（HTDemucs，可选 BS-RoFormer 让人声更干净）；新的全屏分轨工作台统一播放各轨，每轨有波形、音量、静音和独奏。分轨可按 DAW 习惯命名导出到文件夹，也可重新分离或删除；10 分钟以内的歌都能稳定分离。
- “转为 MIDI”（可选 MuScriptor 模型，仅限非商业用途）：把音乐版本转成编曲作品，每种乐器一轨并按角色定电平，主旋律不再被伴奏盖住。
- YuE2：哼一段扒成旋律谱，旋律谱可放大编辑或手写，按改动只重唱变化的小节，一次最多生成 4 个候选，支持 LoRA，可看图取风格，并可调写谱阶段的 Top P / Top K / 重复惩罚。
- 导出音频新增 FLAC 和 M4A，标签里写入标题、歌词、封面并注明 AI 生成；版本导出也可选有声书、播客或视频平台的目标响度。
- 支持流式的模型可“边生成边试听”；“设置 › 推理引擎 › 运行参数”可设置线程、GPU 设备、空闲卸载和模型专属参数；Kokoro 新增语速调节。
- 较长的参考录音先选段，已预先选中最清楚的一段。
- 可原地导入本机已有的 GGUF 模型和 SF2 音色库；经目录更新替换过的模型可以回退到旧版本。
- 界面：过渡更连贯，右侧面板可调宽，语音转写移到语音生成下方，设置页文案更简洁，空闲更省 CPU，安装包更小、首屏更快。
- 更可靠：状态库丢失时自动从备份恢复，删除素材和迁移数据目录更稳妥，下载遇网络抖动自动续传，退出不再卡住，错误在出错的地方就地提示（Ocho 面板、音乐播放页、各对话框），macOS 窗口加载失败时给出原因而不是白屏。

### 贡献者 / Contributors

@leemysw @zoyluoblue @david-bowiegxw

## [0.5.0] - 2026-10-28

### English

- Six new speech models: Ming 3.0 TTS, Voxtral TTS, Plapre 3, XTTS v2, Gradium Phonon and Fish Audio Drama 3, covering built-in voices, voice design and multilingual voice cloning; Drama 3 also takes speaker and event tags. Each story-narration role can use them separately. They need the audio.cpp v0.9.3 engine.
- Music generation adds Stable Audio 3 (Small Music, Small SFX, Medium; Q8 / F16): generate instrumentals from an English description, up to 2 minutes with Small and about 6 with Medium, remix a whole existing version, or redraw part of it. New "Sound effects" generates 1–30 s effects from a description. Stable Audio 3 uses the Stability AI Community License (free below US$1M annual revenue).
- The engine is upgraded to audio.cpp v0.9.3: fixes occasional wrong results on Metal and CUDA and speeds up several models. Engines v0.7.4 and later keep working; update from Settings. A new CUDA "Performance first" mode speeds up ACE-Step, Qwen3-TTS, YuE2, VoxCPM2 and Drama 3 at the cost of more VRAM.
- Kokoro can blend two voices of the same language, set per story-narration role.
- Downloaded models show "Update available" in Settings when upstream releases a new version, with one-click update and a dismissible sidebar notice; old versions keep working.
- Audio check after every generation: clipping, clicks, cut-off endings, long silences, near-silence or low volume are flagged in the player and next to the affected story lines, with details and timestamps on hover. Ocho checks audio before handing it over and regenerates only the faulty story lines.
- Export to a target loudness: audiobook −18, podcast −16 or video platforms −14 LUFS, with peaks kept under −1 dBTP.
- Reference recordings up to 10 minutes: clips over 60 s are trimmed to the clearest 5–15 s of speech automatically, and "Auto pick" is available when trimming.
- Story narration can add yovoice-generated speech, sound effects and music straight to a track; Ocho can add sound effects to a story, update models and turn on "Performance first".
- Smoother background-music ducking: it dips before speech starts, holds through short pauses and recovers smoothly.
- The Settings › Resources table is simpler and fits on one screen, with row actions in a "More" menu; narrow windows scroll sideways.
- Clearer errors: picking a ChatGPT subscription in the Ocho panel explains right away that the assistant can't use it and lets you switch back; an engine crash mid-generation now says "The inference engine exited unexpectedly" with the reason, instead of a network-like error.
- Interface polish: the asset dialog in story narration keeps a stable height when switching types, and the editor scrollbar sits against the divider.

### 简体中文

- 新增 6 个语音模型：Ming 3.0 TTS、Voxtral TTS、Plapre 3、XTTS v2、Gradium Phonon 和 Fish Audio Drama 3，覆盖内置音色、声音设计与多语言音色克隆，Drama 3 还支持说话人和事件标签；故事配音的每个角色可分别使用，需要 audio.cpp v0.9.3 内核。
- 音乐生成支持 Stable Audio 3（Small Music、Small SFX、Medium，Q8 / F16）：按英文描述生成纯音乐，Small 最长 2 分钟、Medium 约 6 分钟，可以已生成的版本为起点整体改编或局部重绘；新增“音效生成”，按描述生成 1–30 秒音效。模型采用 Stability AI 社区许可，年收入低于 100 万美元可免费使用。
- 推理内核升级到 audio.cpp v0.9.3：修复 Metal 与 CUDA 上偶发的计算错误，多个模型生成更快；已装 v0.7.4 及以上内核的仍可使用，设置页可选更新。CUDA 新增“性能优先”模式，为 ACE-Step、Qwen3-TTS、YuE2、VoxCPM2 和 Drama 3 加速，但占用更多显存。
- Kokoro 支持按比例混合两种同语言音色，故事配音的每个角色可分别设置。
- 已下载的模型在上游发布新版本后，设置里标出“有新版本”并可一键更新，侧栏给出一次可关闭的提示；旧版本仍可使用。
- 生成后自动体检音频：发现爆音、咔哒声、结尾截断、长静音、几乎无声或音量过小时，在播放栏和故事配音对应句子旁提醒，悬停可看问题和时间位置；Ocho 交付前也会检查，故事配音只重新生成有问题的句子。
- 导出时可选目标响度：有声书 −18、播客 −16、视频平台 −14 LUFS，峰值不超过 −1 dBTP。
- 参考音频支持最长 10 分钟的录音：超过 60 秒时自动截取人声最清楚的 5–15 秒，裁剪时也可点“自动挑选”。
- 故事配音可直接把 yovoice 生成的语音、音效和音乐加到音轨；Ocho 能给故事配音加音效、更新模型和开启“性能优先”。
- 背景音乐压低更自然：说话前提前让位，句间短停顿不再忽高忽低，说完后平滑恢复。
- 设置“资源”页表格精简，一屏放下，每行操作收进“更多”菜单；窄窗口可左右滚动。
- 提示更清楚：Ocho 面板选中 ChatGPT 订阅时直接说明助手用不了并可就地切回；推理引擎中途崩溃时提示“推理引擎意外退出”并附上原因，不再显示像网络故障的报错。
- 界面细节：故事配音素材弹窗切换类型时高度保持稳定，作品编辑区滚动条贴靠右侧分割线。

## [0.4.1] - 2026-10-21

### English

- Fix macOS auto-update always failing after download with "Update verification failed (codesign) … invalid requirement specification". The bug is in the updater of 0.3.0–0.4.0 itself, so on macOS please download and install 0.4.1 manually once; later updates will install automatically.

### 简体中文

- 修复 macOS 自动更新下载完成后总是提示“更新校验失败（codesign）……invalid requirement specification”、无法安装的问题。问题出在 0.3.0–0.4.0 自带的更新程序里，macOS 用户请手动下载安装一次 0.4.1，之后即可正常自动更新。

## [0.4.0] - 2026-10-21

### English

- New Linux x64 desktop app: `.deb` (Debian/Ubuntu) and `.tar.gz` with `install.sh`. It runs on the bundled CPU engine, can download a Vulkan GPU engine in Settings, and needs WebKitGTK 4.1; auto-update is not available on Linux yet.
- Word-by-word lyrics on the music playback page: each word lights up as it is sung, timed from the vocals. A new one-line-per-screen "Glow" style flies words in and lights them up, good for screen recording. Export word-level LRC.
- Optional lyric alignment model (BS-RoFormer vocal separation + Qwen3 Forced Aligner, about 1.3 GB): "Smart align" separates the vocals, skips interludes and long pauses, and aligns the lyrics word by word, line by line; results are saved with the version.
- Refreshed playback page: an immersive title bar on macOS, a "Lyric tools" menu for calibration, alignment and export, reworked "Glow" motion and backdrop, and smoother lyric scrolling. "Adjust lyric timing" anchors a line to the playhead or nudges it by 0.1/0.5 s (←/→), with or without shifting later lines; drag single words on a timeline or tap along while listening.
- Smaller installers: the Kokoro pronunciation data (about 10 MB) now downloads together with the Kokoro model.
- Settings › General › "Features" lets you hide story narration, music generation and the Ocho assistant; AI service settings hide when both Ocho and music are off.
- Faster launch and a smoother interface: fixes launch stalling on the splash screen when recent work includes 20–30 minute audio; pages load on first open; generation, downloads and Ocho replies no longer redraw the whole interface.
- Fix exporting longer music (about two minutes or more) doing nothing on Windows and Linux; long timeline exports are no longer limited either. The player toolbar now has "Show in folder", with export under "More".
- Fix model downloads from ModelScope failing size checks after the mirror was refreshed.
- The Windows installer now supports Windows 10 1809 (17763) and later.
- On upgrade, saved projects, assistant chats and engine records are converted to the new format once, with a database backup made first.

### 简体中文

- 新增 Linux x64 桌面版：提供 `.deb`（Debian/Ubuntu）和附 `install.sh` 的 `.tar.gz`，开箱使用内置 CPU 内核，可在设置中下载 Vulkan GPU 内核；需要系统提供 WebKitGTK 4.1，暂不支持自动更新。
- 音乐播放页逐字点亮歌词：按音频里的人声分出每个字的时间；新增一句一屏的“浮光”样式，字随演唱逐个飞入亮起，适合录屏；可导出逐字 LRC。
- 新增可选下载的歌词对齐模型（BS-RoFormer 人声分离 + Qwen3 Forced Aligner，约 1.3 GB）：“智能对齐”先分离人声，去掉间奏和长停顿，再按句把歌词逐字对到演唱上，结果随版本保存。
- 音乐播放页焕新：macOS 上标题栏与背景融为一体；校准、对齐、导出收进“歌词工具”菜单；“浮光”动效和背景重做，歌词滚动更顺滑。新增“调整歌词时间”：把一句锚定到当前播放位置，或整句提前、推后 0.1/0.5 秒（←/→），可选后面跟着移或只改这一句；单字可在时间轴上拖动，也可边听边跟唱打点。
- 安装包变小：Kokoro 发音库（约 10 MB）改为第一次下载 Kokoro 模型时一并下载。
- 设置 › 通用新增“功能显示”，可分别隐藏故事配音、音乐生成和 Ocho 助手；Ocho 与音乐生成都关闭时一并隐藏 AI 服务设置。
- 启动更快、界面更流畅：修复最近作品里有二三十分钟长音频时启动停在启动画面的问题；各页面第一次打开时才加载；生成、下载和 Ocho 回复过程中不再重绘整个界面。
- 修复 Windows 和 Linux 上导出约两分钟以上的音乐时点击没有反应的问题，时间线导出长音频也不再受限；播放器工具栏改为“打开位置”，导出移到“更多”菜单。
- 修复 ModelScope 镜像刷新后，从该来源下载模型时大小校验失败的问题。
- Windows 安装包最低系统要求放宽到 Windows 10 1809（17763）。
- 升级时一次性把旧版本保存的作品、助手对话和内核记录转换为新格式，转换前自动备份数据库。

## [0.3.1] - 2026-10-19

### English

- Fix a crash on launch on macOS 26 caused by the sidebar button in the title bar.
- Fix long pages on Windows being covered by a large black block; main scroll areas now show a thin, light scrollbar.

### 简体中文

- 修复 macOS 26 上标题栏侧边栏按钮导致应用启动后闪退的问题。
- 修复 Windows 上内容超过一屏的页面被一大片黑色遮住的问题；主要滚动区域显示细的浅色滚动条。

## [0.3.0] - 2026-10-19

### English

- Meet Ocho, the built-in AI assistant (⌘J / Ctrl+J): create and edit projects, write lyrics and scores, pick voices, tune parameters and start generations by chatting. It sees your selection and recent results, remembers preferences, and asks before anything destructive.
- YuE2 songs can start from a melody score: write or extract the melody and chords, view them as staff notation, tracks or ABC, preview with a sound font (notes light up as they play), edit, undo, export `.abc`, then generate from the score. Adds instrumental songs, covers via SheetSage2, and song forms that vary from song to song.
- Novel import for story narration (TXT, Markdown, EPUB), SRT/WebVTT subtitle export, LRC lyrics export, and side-by-side comparison of song versions on the playback page.
- New settings pages: Resources to find and clean up unused audio, Logs with diagnostic bundles, separate Speech and Music model pages with one row per model and a precision switch, and ChatGPT (Codex) as an AI provider.
- The interface now speaks Traditional Chinese, Japanese, Korean, Spanish, French, German, Portuguese (Brazil), Russian, Italian and Vietnamese, with an opening animation, a feature tour and smoother motion throughout.
- New projects default to downloaded models; `yovoice serve` serves interactive API docs at `/docs/`; Score projects move under Music as "Score generation".

### 简体中文

- 新增 AI 助手 Ocho（⌘J / Ctrl+J）：用对话新建和修改作品、写词写谱、挑音色、调参数、发起生成；能看到你的选中内容和最近结果，记住偏好，删除等操作先确认再执行。
- YuE2 歌曲可以先写旋律谱：按歌词写谱或从歌曲提取，用五线谱、轨道或 ABC 查看，用音色库试听（谱面跟随高亮）、修改、撤回、导出 `.abc`，再按谱生成整首歌；新增纯音乐、SheetSage2 翻唱，写词时按曲风选择不同曲式。
- 故事配音支持导入小说（TXT、Markdown、EPUB）和导出 SRT/WebVTT 字幕；音乐播放页可导出 LRC 歌词，并在同一作品的各版本间对比试听。
- 设置新增“资源”页（查找并清理未使用的音频）、“日志”页（可导出诊断包），模型分为“语音模型”和“音乐模型”两页，每个模型一行、切换精度下载；AI 服务新增 ChatGPT (Codex)。
- 界面新增繁體中文、日本語、한국어、Español、Français、Deutsch、Português (Brasil)、Русский、Italiano 和 Tiếng Việt，加入开场动画、功能引导和更顺滑的动效。
- 新建作品默认使用已下载的模型；`yovoice serve` 在 `/docs/` 提供交互式 API 文档；「编曲」更名为「编曲生成」并入「音乐生成」。

## [0.2.1] - 2026-10-16

### English

- Add direct Kokoro-82M 1.1-zh downloads from Hugging Face and ModelScope, and simplify model management to downloads from the app or CLI.
- Add first-run preparation guidance, faster speech generation, batch reference-audio deletion, readable generated-audio filenames, and safer shared-file cleanup.
- Add a full music playback page with synchronized lyrics, vocal alignment and calibration, plus improved score limits, AI naming, and style editing.
- Move projects, voices, models and settings to transactional SQLite storage with backups, migration from `state.json`, storage relocation, recovery, and lifecycle cleanup.
- Improve desktop reliability across Windows and macOS, including service recovery, process cleanup, tray behavior, narrow-window layouts, localized Windows UI, signing checks, and automatic updates.
- Add Breeze TTS 2, text and subtitle file import, local MCP and API integration improvements, OrcaRouter, and clearer audio, migration, disk, and save-error handling.

### 简体中文

- 新增从 Hugging Face 和 ModelScope 直接下载 Kokoro-82M 1.1-zh，模型统一通过应用或 CLI 下载，并自动识别模型目录中的完整模型。
- 新增首次生成准备清单、快速语音合成、参考音频批量删除、可读的生成音频文件名和更安全的共享文件清理。
- 新增带歌词同步、人声定位与校准的音乐播放页，改进编曲时长限制、AI 自动命名和风格编辑。
- 作品、音色、模型和设置迁移到带事务与备份的 SQLite，支持从 `state.json` 迁移、存储位置迁移、故障恢复和生命周期清理。
- 提升 Windows 与 macOS 桌面可靠性，涵盖本地服务恢复、进程清理、托盘行为、窄窗口布局、Windows 界面本地化、签名校验和自动更新。
- 新增 Breeze TTS 2、文本与字幕文件导入，改进本机 MCP 与 API、OrcaRouter，以及音频、迁移、磁盘和保存失败提示。

## [0.2.0] - 2026-10-11

### English

- New Music projects: set the style with tags, write lyrics with section markers or go instrumental, and generate full songs with ACE-Step 1.5 Turbo / XL Turbo or YuE2 3B (vocal songs whose length follows the lyrics; CC BY-NC 4.0, non-commercial). Each take is kept as a version you can preview, compare, reuse and export. Models made of several files can now be downloaded.
- New Score projects: write notes per track by bar and beat, import MIDI, or let an agent compose, then render every track with a General MIDI sound font and mix by role. The track area spans the bottom of the window with sections on the timeline, zoom, scrolling and a playhead; export MIDI or score JSON. Choose MuseScore General, GeneralUser GS or SGM-V2.01. The CLI adds `yovoice score render|midi|from-midi` with stems, MCP adds `render_score`, and the Agent Skill adds a score guide.
- Optional AI providers (DeepSeek, Qwen, Zhipu, Kimi, Doubao, MiniMax, OpenAI, Anthropic, OpenRouter, coding plans, local and custom endpoints) write a whole score or song style, lyrics and title from one sentence, run in the background, and can switch models on the spot.
- A refreshed interface: ticket-style project lists with record and cassette covers, grouped settings, a separate sound font page, side panel toggles in the title bar (the right panel toggle only appears in a workspace), and hover hints only for truncated text or icon buttons.
- The audio.cpp engine is upgraded to v0.9.1 and updates separately from the app; new Windows CUDA 12.4 and 13.3 installers.
- Fixes for long AI requests timing out, saving on exit, Windows time-zone saves, timeline menus, deleting the last project, and clearer error messages and diagnostic logs.

### 简体中文

- 新增“音乐生成”：用标签定风格，写带段落标记的歌词或改为纯音乐，由 ACE-Step 1.5 Turbo / XL Turbo 或 YuE2 3B（带人声、长度随歌词，CC BY-NC 4.0 仅限非商业）生成整首歌曲；每次生成保留为版本，可试听、对比、复用和导出。支持下载由多个文件组成的模型。
- 新增“编曲”：按小节和拍写各声部音符，或导入 MIDI、让 Agent 写谱，用 General MIDI 音色库逐声部渲染并按角色混音。轨道区横跨窗口底部，段落标在时间轴上，可缩放、滚动并显示播放指针；可导出 MIDI 或乐谱 JSON。音色库可选 MuseScore General、GeneralUser GS 或 SGM-V2.01。CLI 新增 `yovoice score render|midi|from-midi`（含分轨），MCP 新增 `render_score`，Agent Skill 新增编曲参考。
- 可选接入 AI 服务（DeepSeek、通义千问、智谱、Kimi、豆包、MiniMax、OpenAI、Anthropic、OpenRouter、编程套餐、本地与自定义接口），一句话写出整份编曲或歌曲的风格、歌词和标题，在后台进行，可随时切换模型。
- 界面焕新：票根式作品列表配唱片与磁带封面，设置页分组，音色库单独成页，左右面板开关集成到标题栏（右侧面板开关只在工作区显示），悬浮提示只在文字被截断或图标按钮需要说明时出现。
- 推理内核升级到 audio.cpp v0.9.1，与应用分开更新；新增 Windows CUDA 12.4 与 13.3 安装包。
- 修复长 AI 请求超时、退出保存、Windows 时区作品保存、时间线菜单、删除最后一个作品等问题，错误提示和诊断日志更具体。

## [0.1.7] - 2026-10-05

### English

- Run a remote speech service with HTTP API and MCP support. Submit, query, cancel, and download generation tasks with authentication, retry deduplication, and configurable timeouts.
- Use the Agent Skill with either a local CLI or a remote service. User guides and CLI packages now include separate English and Chinese documentation.
- Fix Windows save-error reporting and allow a recovery backup when saving on exit fails. Improve diagnostic logs for saving and generation failures.

### 简体中文

- 新增 HTTP API 与 MCP 远程语音服务，支持任务提交、查询、取消和音频下载，提供认证、重试去重与可配置超时。
- Agent Skill 支持本地 CLI 和远程服务；用户指南与 CLI 安装包提供独立中英文文档。
- 修复 Windows 保存错误提示，退出保存失败时可备份作品；完善保存和生成失败的诊断日志。

## [0.1.6] - 2026-10-01

### Added

- 角色支持保存多种演绎方式，每种演绎可独立选择模型和参数，故事台词和语音项目可分别选用。

### Fixed

- 统一演绎选择框与新增、更多按钮的尺寸和对齐。
- 修复音轨面板调高区域遮挡播放按钮的问题，拖拽仅在顶部横线附近触发，横线贴近面板上边线外侧，并缩小播放控制图标。
- 移除应用图标底板边缘的光带，清理透明轮廓杂点，并校准 macOS 图标的主体边界和小尺寸留白。

## [0.1.5] - 2026-09-29

### Added

- 新增故事配音与语音生成两类作品，支持字幕导入、分段生成和可编辑音轨。
- 新增音轨裁剪、撤销与重做、混音及 WAV 导出，支持作品归档导入导出与状态恢复。
- 新增 Kokoro 官方 BF16 模型下载。
- 新增版本变更日志，发布时自动将对应版本的说明展示到 GitHub Release 页面。

### Changed

- 移除待处理台词批量生成，播放时正文始终自动跟随。

### Fixed

- 优化音轨缩放、滚动、片段拖动与磁吸裁剪交互，统一单人和多人播放指针样式。
- 修复旧版 WebKit 下拉浮层样式，通知展示不再挤动工作台布局。
- 改进 Windows 窗口尺寸适配与位置保存，以及 macOS 应用启动和图标边距。

## [0.1.4] - 2026-09-26

### Added

- 新增角色库，保存并复用音色与声音设置；声音库与创作流程共用编辑能力。
- 新增 Kokoro 官方 Q8 模型下载及 49 个内置音色，支持实验性多语言和中文版本导入。

### Changed

- 优化声音库、生成历史、参考音频片段与原文管理，统一搜索、头像、音频试听和弹窗交互。

### Fixed

- 修复 macOS 麦克风权限回调崩溃，兼容旧版 macOS 的下拉选择器。
- 修复 VoxCPM2 长参考音频的编码器容量问题。
- 修复服务退出时未等待清理完成的问题，并保留 Windows 界面兼容修复。

## [0.1.3] - 2026-09-19

### Changed

- 优化 Windows 窗口边框、滚动、原生菜单与应用对话框。
- 新增代理开关和设置自动保存，调整下拉菜单定位。

### Fixed

- 修复 Windows 下载归档目录路径处理，完善 .NET 8 构建兼容性。

## [0.1.2] - 2026-09-18

### Added

- 新增 OmniVoice 与 Qwen3-TTS 模型及对应的声音设计、克隆和生成参数。
- 新增英文界面，支持语言偏好及 macOS 菜单、提示本地化。

### Changed

- 整理偏好设置、模型目录操作与生成控制面板。

### Fixed

- 修复 macOS 自动更新时 `lipo` 架构校验参数顺序错误。

## [0.1.1] - 2026-09-16

### Added

- 新增 VoxCPM2 Q8 / BF16，支持声音设计、音色克隆和参考原文辅助克隆，App 与 CLI 均可使用。
- 新增声音描述、引导强度、推理步数和随机种子设置。

### Changed

- 优化模型管理布局与按钮，下载期间可移除其他模型的登记。
- 简化 `make app-run`，分离日常启动与安装包制作；采用完整生成后播放。

### Fixed

- 修复 macOS 麦克风权限归属，改用原生权限请求。

## [0.1.0] - 2026-09-16

### Added

- 首个公开版本，提供 macOS Apple Silicon 与 Windows 桌面安装包。
- 支持 IndexTTS 2.0 / 2.5 本地生成、模型下载及 GGUF 导入。
- 支持参考音色、参考演绎、情绪调节、文字引导和参考音频录制。
- 提供声音库、作品历史、版本管理与音频试听。
- 提供 macOS、Windows、Linux 独立 CLI 与 Agent Skill，内置精简 FFmpeg 处理常见音频格式。
