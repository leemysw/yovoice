# 第三方组件

- Astryx 0.6.1：https://astryx.atmeta.com/ ，保留 npm 包中的许可。
- audio.cpp v0.9.9：https://github.com/0xShug0/audio.cpp ，Apache-2.0，Copyright 2026 ShugoAI LLC。macOS 包内置 Metal 服务，Windows 包内置 CPU 服务及 DLL；原始 LICENSE 随 engine 目录分发；其他运行包从官方发行页下载并保留许可。
- IndexTTS：https://github.com/index-tts/index-tts ，模型不随应用分发。中文模型协议原文保存在 web/public/model-license.txt，下载和使用模型须遵守该协议。
- React、Vite、TypeScript、Lucide、StyleX、WebView2 的许可与版权声明以对应依赖包为准。

- FFmpeg 8.1.2：https://ffmpeg.org/ ，LGPL-2.1-or-later。构建时从校验摘要的官方源码裁剪，保留音轨探测、音频解码、WAV 输出与 FLAC / AAC（M4A）导出编码，ffmpeg 与 ffprobe 作为独立可执行程序随 App/CLI 分发。许可证与构建参数位于安装包 `tools/FFmpeg-LICENSE.txt`、`tools/build.json`（macOS App 为 `Contents/Resources/tools/`）；对应源码与构建脚本随 Release 的 `yovoice-<版本>-ffmpeg-source.tar.gz` 提供。

- ocho（https://github.com/leemysw/ocho-release ）：Apache-2.0，源码不公开，以二进制形式的独立可执行程序随 yovoice 分发、作为子进程运行；许可随包位于 `tools/ocho/LICENSE.txt`（macOS App 为 `Contents/Resources/tools/ocho/`）。同目录附带 ripgrep 15.1.0（https://github.com/BurntSushi/ripgrep ，MIT 或 Unlicense），供助手在命令行里搜索文件；它和 ocho 所用 Go 组件的许可见 `THIRD_PARTY_LICENSES.txt`。

- VoxCPM2：https://github.com/OpenBMB/VoxCPM ，模型不随应用分发，使用 Apache-2.0 许可：https://github.com/OpenBMB/VoxCPM/blob/main/LICENSE 。
- [Confucius4-R2T2](https://github.com/netease-youdao/Confucius4-R2T2)：网易有道，[网易有道模型使用协议](https://github.com/netease-youdao/Confucius4-R2T2/blob/master/MODEL_LICENSE)：使用者或其关联方的产品上一个自然月月活超过 1 亿，或上一年营收超过 10 亿元人民币时，须另向网易有道申请许可。GGUF 转换版来自 [davidxifeng/Confucius4-R2T2-gguf](https://huggingface.co/davidxifeng/Confucius4-R2T2-gguf)，下载时随模型保存协议原文 LICENSE / LICENSE_zh 与 NOTICE，不随应用安装包分发。本衍生品中对原始模型所做的任何修改，均未获得原始模型权利人的认可、保证或担保，原始模型权利人对与本衍生品相关的所有责任予以免责。
- [MOSS-Transcribe-Diarize](https://huggingface.co/OpenMOSS-Team/MOSS-Transcribe-Diarize)：OpenMOSS，Apache-2.0。GGUF 转换版来自 [audio-cpp/audio.cpp-gguf](https://huggingface.co/audio-cpp/audio.cpp-gguf)，模型不随应用安装包分发。

## OmniVoice and Qwen3-TTS

- [OmniVoice](https://huggingface.co/k2-fsa/OmniVoice): code Apache-2.0, pretrained weights CC-BY-NC (non-commercial), as stated by the model author.
- [Qwen3-TTS 12Hz 1.7B Base](https://huggingface.co/Qwen/Qwen3-TTS-12Hz-1.7B-Base): Apache-2.0.
- Weights are downloaded separately from audio.cpp GGUF repositories and are not included in yovoice installers.

## ACE-Step

- [ACE-Step 1.5](https://huggingface.co/ACE-Step/Ace-Step1.5)：MIT，音乐生成模型。权重从 audio.cpp GGUF 仓库单独下载，不随应用安装包分发。

## ACE Music

- [ACE Music](https://acemusic.ai) V1 Flash：TimeDomain，[ACE Music v1 Flash Community License Agreement](https://huggingface.co/ACE-Music/ACE-Music-V1-Flash/blob/main/LICENSE)，音乐生成模型，使用处须显示链接到 https://acemusic.ai 的“ACE Music”。GGUF 转换版来自 [audio-cpp/ACE-Music-V1-Flash-GGUF](https://huggingface.co/audio-cpp/ACE-Music-V1-Flash-GGUF)，权重单独下载，不随应用安装包分发。
- ACE Music v1 Flash is licensed under the ACE Music v1 Flash Community License Agreement, Copyright © 2026 TimeDomain, Inc. All Rights Reserved.

## YuE2

- [YuE2-3B](https://huggingface.co/m-a-p/YuE2-3B)：M-A-P，[CC BY-NC 4.0](https://huggingface.co/m-a-p/YuE2-3B/blob/main/LICENSE)，歌曲生成模型，仅限非商业用途。
- [YuE2 RS-FTW 4.6B v2](https://huggingface.co/goldhub/YuE2-RS-FTW-4.6B_v2)：Ruach Studio，[CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/)，在 YuE2-3B 基础上扩展并继续训练，仅限非商业用途。
- GGUF 转换版均来自 [audio-cpp/Yue2-3B-GGUF](https://huggingface.co/audio-cpp/Yue2-3B-GGUF)，权重单独下载，不随应用安装包分发。

## Stable Audio 3

- [Stable Audio 3 Small Music](https://huggingface.co/stabilityai/stable-audio-3-small-music)、[Small SFX](https://huggingface.co/stabilityai/stable-audio-3-small-sfx)、[Medium](https://huggingface.co/stabilityai/stable-audio-3-medium)：[Stability AI Community License](https://huggingface.co/stabilityai/stable-audio-3-small-sfx/blob/main/LICENSE.md)，使用者及其关联方年收入低于 100 万美元时可免费使用（含商用），超过需向 Stability AI 申请企业许可；商用须向 Stability AI 登记并标注“Powered by Stability AI”。文本编码器 T5Gemma 另受 Gemma 使用条款约束。权重从 audio.cpp GGUF 仓库单独下载，不随应用安装包分发。Powered by Stability AI.

## MiniMax-Music3

- [MiniMax-Music3](https://huggingface.co/MiniMaxAI/MiniMax-Music3)：[MiniMax-Music3 Community License](https://huggingface.co/MiniMaxAI/MiniMax-Music3/blob/main/LICENSE)，使用处须显示“MiniMax-Music3”；使用者年收入超过 2000 万美元需取得 MiniMax 书面授权；公开发布的生成内容须注明由 AI 生成。权重从 audio.cpp GGUF 仓库单独下载，不随应用安装包分发。

## Beat This! 与 YingMusic-Singer-Plus

- [Beat This!](https://github.com/CPJKU/beat_this)：MIT，节拍检测模型。GGUF 转换版来自 [shiwano/beat-this-gguf](https://huggingface.co/shiwano/beat-this-gguf)，模型不随应用安装包分发。
- [YingMusic-Singer-Plus](https://github.com/ASLP-lab/YingMusic-Singer-Plus)：ASLP-lab，CC BY 4.0，改词换唱模型；其中的 Stable Audio 部分遵循 [Stability AI Community License](https://stability.ai/community-license-agreement)。GGUF 转换版来自 [audio-cpp/audio.cpp-gguf](https://huggingface.co/audio-cpp/audio.cpp-gguf)，模型不随应用安装包分发。

## MOSS-SoundEffect

- [MOSS-SoundEffect v2](https://huggingface.co/OpenMOSS-Team/MOSS-SoundEffect-v2.0)：Apache-2.0，音效生成模型。权重从 audio.cpp GGUF 仓库单独下载，不随应用安装包分发。

## 编曲

- [go-meltysynth](https://github.com/sinshu/go-meltysynth)（提交 05d311382fc4）：MIT，Copyright (C) 2021–2022 Nobuaki Tanaka，纯 Go SoundFont 合成器，编译进 yovoice 服务与 CLI，见[原始许可](https://github.com/sinshu/go-meltysynth/blob/main/LICENSE.txt)。
- [MuseScore General](https://ftp.osuosl.org/pub/musescore/soundfont/MuseScore_General/) 0.2：MIT，Copyright (c) S. Christian Collins，General MIDI 音色库。用户在设置或 CLI 中单独下载，不随应用安装包分发。

## Kokoro 与发音资源

- [Kokoro-82M](https://huggingface.co/hexgrad/Kokoro-82M) 和 [Kokoro-82M-v1.1-zh](https://huggingface.co/hexgrad/Kokoro-82M-v1.1-zh)：Apache-2.0，模型单独下载，不随应用安装包分发。
- [eSpeak-ng 1.52.0](https://github.com/espeak-ng/espeak-ng/tree/4870adfa25b1a32b4361592f1be8a40337c58d6c)：GPL-3.0-or-later。原生库与数据来自 espeakng-loader 0.2.4 的 PyPI wheel，下载 Kokoro 模型时由应用从 PyPI（或阿里云 PyPI 镜像）获取到用户数据目录，不随应用安装包分发。完整对应源码见[固定版本源码](https://github.com/espeak-ng/espeak-ng/archive/4870adfa25b1a32b4361592f1be8a40337c58d6c.tar.gz)，构建方法见[上游构建脚本](https://github.com/thewh1teagle/espeakng-loader/blob/e5e9200dc3fd894b7415942c2602fc31526d60fc/build.sh)。由独立 audio.cpp 进程加载，Go 服务不链接该库。
- [MeCab](https://taku910.github.io/mecab/)：BSD / LGPL / GPL 多许可；原生库来自 fugashi 1.5.2 的 PyPI wheel，与 eSpeak-ng 一样在下载 Kokoro 模型时获取，不随应用安装包分发。
- [Misaki](https://github.com/hexgrad/misaki)：Apache-2.0；[jieba](https://github.com/fxsjy/jieba) 和 [pypinyin](https://github.com/mozillazg/python-pinyin)：MIT。模型中的字词发音映射由这些组件生成，对应许可内嵌在模型资源中。
- [go-pinyin v0.21.0](https://github.com/mozillazg/go-pinyin/tree/v0.21.0)：MIT，Copyright (c) 2016 mozillazg，纯 Go 汉字转拼音，编译进 yovoice 服务与 CLI，XTTS v2 念中文前用它把正文转成拼音，见[原始许可](https://github.com/mozillazg/go-pinyin/blob/v0.21.0/LICENSE)。

## 标题字体

- [Noto Serif SC](https://github.com/notofonts/noto-cjk)：SIL Open Font License 1.1，Copyright (c) Google Inc. / Adobe，标题用的中文衬线字体，经 `@fontsource/noto-serif-sc` 随应用打包。
- [Newsreader](https://github.com/productiontype/Newsreader)：SIL Open Font License 1.1，Copyright 2020 The Newsreader Project Authors，标题用的西文衬线字体，经 `@fontsource-variable/newsreader` 随应用打包。
- 许可原文在 `web/public/licenses/noto-serif-sc.txt` 与 `web/public/licenses/newsreader.txt`，随应用分发。

## MCP

- [MCP Go SDK v1.8.0](https://github.com/modelcontextprotocol/go-sdk/tree/v1.8.0)：官方 Model Context Protocol 实现，Apache-2.0 / MIT，见[原始许可](https://github.com/modelcontextprotocol/go-sdk/blob/v1.8.0/LICENSE)。
- SDK 的 Go 依赖版本锁定在 `go.mod` / `go.sum`，包括 google/jsonschema-go、yosida95/uritemplate、segmentio/encoding 与 asm，以及 golang.org/x 下的 oauth2、sync、sys、time；各组件保留上游许可。

## 社区音乐

- [vinyl](https://github.com/rauchg/vinyl)：MIT，Copyright (c) Guillermo Rauch。社区音乐页的 3D 唱机渲染（WebGL2 着色器、几何与绘制），改为透明背景以跟随应用主题；唱机下面的唱针读数参照它的 HUD 重写；许可原文在 `web/src/features/community-music/vinyl/LICENSE`。
