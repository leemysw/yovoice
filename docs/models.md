# Model selection

English · [简体中文](models_zh.md)

Choose a model based on whether you have a reference recording or want a built-in or designed voice. When the model and the installed engine support streaming, turn on **Listen while generating** at the bottom of the creation inspector to hear audio while synthesis is running. The final file is still saved when generation finishes.

| Model | Main use | Required input |
| --- | --- | --- |
| IndexTTS 2.0 / 2.5 | Voice cloning and emotion control | Reference audio; 2.0 supports Chinese/English, 2.5 adds Japanese, Spanish, and Arabic |
| VoxCPM2 | Voice design and cloning | A description for designed voices is optional; transcript-assisted cloning uses reference audio and its transcript |
| OmniVoice | Attribute-based voice design and cloning | Predefined attributes for design; audio and a matching transcript for cloning |
| Qwen3-TTS Base · 0.6B / 1.7B | Voice cloning | Reference audio; transcript optional |
| Qwen3-TTS CustomVoice · 1.7B | Built-in voices with style instructions | Speaker ID; optional style description |
| Qwen3-TTS VoiceDesign · 1.7B | Voice design | A voice description |
| Breeze TTS 2 | Chinese and English voice design, cloning, and voice direction | A description is optional for designed voices; cloning requires reference audio and its full transcript; a GPU is recommended |
| Ming 3.0 TTS | Voice design and cloning in 7 languages | A description is optional for design; cloning requires audio, with an optional transcript; requires engine v0.9.3 |
| Voxtral 4B TTS | 20 built-in voices in 9 languages | Speaker ID; no reference audio or cloning; CC BY-NC 4.0; requires engine v0.9.3 |
| Plapre 3 | Danish built-in voices and cloning | Speaker ID, or reference audio with an optional transcript; requires engine v0.9.3 |
| XTTS v2 | Voice cloning in 17 languages | 6–30 seconds of reference audio and an explicit language; Coqui Public Model License; requires engine v0.9.3 |
| Gradium Phonon | Lightweight English speech | Default voice only; no reference audio or cloning; requires engine v0.9.3 |
| Drama 3 / Drama3-small | Speaker/event tags, default voice and cloning | Cloning requires reference audio and its full transcript; Fish Audio Community License; requires engine v0.9.3 |
| Audio8 TTS Realistic | Default voice and cloning in 11 languages | Cloning requires reference audio and its full transcript; Apache-2.0; requires engine v0.9.3 |
| Fish Audio S2 Pro | Default voice and cloning, directions in square brackets | Cloning requires reference audio and its full transcript; 12 GB+ VRAM recommended; Fish Audio Research License (non-commercial); requires engine v0.9.7 |
| CosyVoice 3 | Multilingual cloning with delivery instructions and Chinese dialects | Always needs reference audio; transcript and instruction are optional; Apache-2.0; requires engine v0.9.7 |
| Kokoro | Lightweight built-in voices | Speaker ID; no reference audio |

Use `yovoice models list --json` for model IDs, available precisions, file sizes, voices, and advanced parameter definitions. The app lists models in Settings. See the [CLI guide](cli.md) to download an engine and model.

## Import existing local models

In Settings → Models, on the Voice models, Music models, Score sound fonts or Speech recognition sub-tab, choose the matching model/version and precision, then click **Import local model**. Select the audio.cpp GGUF file (or a supported catalog SF2); for a multi-file package select its main GGUF and keep the companion files in the package's original layout. Files remain at their existing location and the model download directory stays unchanged. Removing an imported model only unregisters it, preserving its files. Keep external drives connected while using their models.

Choose **Scan for local models** to inspect a folder and up to three levels of subfolders. The app suggests a slot when it can identify a GGUF's family, variant and precision, or match a catalog checksum. Confirm the results before importing. For ambiguous files choose the slot yourself. IndexTTS files with a recognized version are checked against the chosen slot before the full checksum, and progress is shown while reading the files. Multi-file packages and SF2 must match their catalog checksums.

The same folder picker can find complete local IndexTTS 2.0 and 2.5 PyTorch checkpoint directories. Select **Convert IndexTTS checkpoint** and choose Q8 or F16. Supply a local Python executable with PyTorch 2.6 or newer and safetensors, and an audio.cpp `audiocpp_gguf` executable that supports IndexTTS. The folder must include the base checkpoints, tokenizer and local auxiliary weights in `hf_cache`. Conversion runs on the device, stores the new GGUF in the model download folder and registers it as a local model. Other raw checkpoint layouts still need their matching converter.

## Model downloads

A downloaded model can be updated to the package shown in the catalog. An imported model stays linked to its own file, even when its checksum differs from the catalog. To switch an imported model to a catalog download, remove its registration and start a new download.

**Pause** keeps the downloaded bytes and the selected version. **Resume download** continues the same task, including after restarting or changing the default download folder. **Cancel download** removes the unfinished files for that task. **Remove model** removes an installed registration and deletes the installed files only for an app-managed download. The new package is checked before replacing a model registration, so a failed update leaves the previous package intact. If an old paused task does not identify its target version, cancel it and start the intended version again.

## Model versions and rollback

When the model catalog updates, downloaded models show **Update available**. In the version picker, choose **Before <date> update** to download the earlier package from its pinned repository commit and stop update prompts for that model. Choose **Latest** to switch back. All three download sources support version switching.

YoVoice downloads and verifies the new package separately, then switches the registration and removes the previous app-managed package if no other model uses it. Selecting an existing download folder in Settings verifies and recovers recognized packages in the background. You can cancel verification without changing their files.

## Model files and hardware

| Model | Parameters | Model file size by precision | Core capabilities |
| --- | --- | --- | --- |
| IndexTTS 2.0 | — | Q8 · 3.63 GB<br>F16 · 4.65 GB<br>ORIG · 8.08 GB | Chinese/English voice cloning, emotion control, reference performance |
| IndexTTS 2.5 | — | Q8 · 3.50 GB<br>F16 · 4.55 GB<br>ORIG · 7.89 GB | Multilingual voice cloning, emotion control, pronunciation editing |
| VoxCPM2 | 2B | Q8 · 2.96 GB<br>BF16 · 4.77 GB<br>ORIG · 4.96 GB | Text-guided voice design, voice cloning, transcript-assisted cloning |
| OmniVoice | 0.6B | Q8 · 1.35 GB<br>BF16 · 1.64 GB<br>F16 · 1.64 GB | Attribute-based voice design, voice cloning, non-verbal sound tags |
| Qwen3-TTS Base | 0.6B | Q8 · 1.99 GB<br>BF16 · 2.52 GB | Reference voice cloning, optional transcript guidance, multilingual speech |
| Qwen3-TTS Base | 1.7B | Q8 · 2.70 GB<br>BF16 · 4.20 GB<br>ORIG · 4.54 GB | Reference voice cloning, optional transcript guidance, multilingual speech |
| Qwen3-TTS CustomVoice | 1.7B | Q8 · 2.82 GB<br>BF16 · 4.18 GB | 9 built-in voices, text-guided style and emotion |
| Qwen3-TTS VoiceDesign | 1.7B | Q8 · 2.82 GB<br>BF16 · 4.18 GB | Voice design from natural-language descriptions, no reference audio required |
| Breeze TTS 2 | ~3B | Q4 · 3.79 GB<br>Q8 · 5.08 GB<br>BF16 · 7.34 GB | Chinese and English voice design, cloning and voice direction; GPU recommended, requires the v0.9.1 engine |
| Ming 3.0 TTS | 0.5B | Q8 · 1.74 GB<br>BF16 · 3.00 GB | Voice design and cloning in Chinese, English, Japanese, Korean, German, French and Spanish; 44.1 kHz output; requires engine v0.9.3 |
| Audio8 TTS Realistic | 0.6B | Q8 · 1.43 GB<br>BF16 · 1.89 GB | Default voice and cloning with automatic language detection across Cantonese, Mandarin, English, Japanese, Korean, German, French, Spanish, Italian, Dutch and Polish; 44.1 kHz output; requires engine v0.9.3 |
| Fish Audio S2 Pro | 4B + 0.4B | Q8 · 6.32 GB<br>BF16 · 10.23 GB | Default voice and cloning in 80+ languages with free-form directions in square brackets such as `[whispering]`; 44.1 kHz output; 12 GB+ VRAM recommended; requires engine v0.9.7 |
| CosyVoice 3 | 0.5B | Q8 · 2.26 GB | Voice cloning in Chinese, English, Japanese, Korean, German, Spanish, French, Italian, Russian and Cantonese with automatic language detection; delivery instructions for dialect, emotion and pace; 24 kHz output; requires engine v0.9.7 |
| Kokoro-82M 1.0 Official | 82M | Q8 · 189.55 MB<br>BF16 · 211.95 MB | 49 built-in voices, multilingual speech excluding Japanese |
| Kokoro-82M 1.1-zh | 82M | Q8 · 255.32 MB | 100 Chinese and 3 English voices; experimental |
| ACE-Step 1.5 Turbo | — | Q8 · 6.19 GB<br>BF16 · 10.09 GB | Songs and instrumentals from a style prompt and lyrics, 50+ vocal languages; requires engine v0.9.1 |
| ACE-Step 1.5 XL Turbo | — | Q8 · 10.71 GB<br>BF16 · 15.28 GB | Larger ACE-Step model for higher-quality songs and instrumentals; requires engine v0.9.1 |
| Stable Audio 3 Small Music | — | Q8 · 1.68 GB<br>F16 · 2.36 GB | Instrumental music from an English description, up to 2 minutes; rework or inpaint an existing take; requires engine v0.9.1 |
| Stable Audio 3 Small SFX | — | Q8 · 1.68 GB<br>F16 · 2.36 GB | Sound effects from an English description, up to 2 minutes; rework or inpaint an existing take; requires engine v0.9.1 |
| Stable Audio 3 Medium | — | Q8 · 3.58 GB<br>F16 · 5.83 GB | Larger Stable Audio model for higher-quality, longer instrumentals (about 6 minutes); requires engine v0.9.1 |
| YuE2 3B | 3B | Q4 · 2.93 GB<br>Q8 · 4.53 GB<br>BF16 · 7.53 GB | Full vocal songs from lyrics and style, length follows the lyrics; instrumentals via a melody score; requires engine v0.9.1 |
| MiniMax-Music3 | — | Q4 · 8.45 GB<br>Q8 · 13.54 GB | Sung songs from a style prompt and lyrics (lyrics required, no instrumentals); MiniMax-Music3 Community License; requires engine v0.9.7 |
| MOSS-SoundEffect v2 | — | Q8 · 4.00 GB<br>BF16 · 6.63 GB | Sound effects from a Chinese or English description, up to 30 seconds; 48 kHz output; Apache-2.0; requires engine v0.9.7 |
| SheetSage2 | — | F32 · 2.71 GB | Transcribes a song's melody and chords into a score, used for YuE2 covers; requires engine v0.9.1 |
| HTDemucs 6-stem (optional) | — | Q8 · 42 MB<br>F16 · 55 MB | Splits a song into drums, bass, vocals, guitar, piano and other; requires engine v0.9.1 |
| BS-RoFormer (optional) | — | Q8 · 173 MB | High-quality vocal separation; with it installed, stem separation takes the vocals from BS-RoFormer and splits only the accompaniment with HTDemucs. The Lyric Aligner package already contains it. |
| MuScriptor Small (optional) | — | F32 · 412 MB | Transcribes a song into multi-instrument MIDI that opens as a score project; requires engine v0.9.1 |
| MuScriptor Medium (optional) | — | F32 · 1.2 GB | Same as Small, more accurate and slower |
| MuScriptor Large (optional) | — | F32 · 5.5 GB | Same as Small, the most accurate and the slowest |
| Beat This! Small / Beat This! (optional) | — | F32 · 8 MB<br>F32 · 81 MB | Hears a song's beats and bar lines; **Transcribe to MIDI** uses it automatically (the larger one when both are installed) instead of working the beat out from the notes; MIT; requires engine v0.9.9 |
| YingMusic-Singer-Plus (optional) | — | Q8 · 1.57 GB<br>F16 · 1.87 GB | Sings new Chinese or English lyrics to an existing melody in a reference voice; CC BY 4.0 plus Stability AI Community License terms; requires engine v0.9.9 |
| Qwen3 ASR 0.6B (optional) | 0.6B | Q8 · 2.28 GB (with its aligner) | Speech recognition in 30 languages plus Qwen3 Forced Aligner timing: the Transcribe page, “Recognize text” and subtitle export; requires engine v0.9.1 |
| Qwen3 ASR 1.7B (optional) | 1.7B | Q8 · 3.60 GB (with its aligner) | Same 30 languages, more accurate than 0.6B and slower; requires engine v0.9.1 |
| Parakeet TDT 0.6B v3 (optional) | 0.6B | Q8 · 916 MB | Speech recognition in 25 European languages with native word timing and punctuation; no Chinese, Japanese or Korean; requires engine v0.9.3 |
| Confucius4-R2T2 (optional) | 1.7B | Q8 · 3.61 GB (with its aligner) | NetEase Youdao's fine-tune of Qwen3 ASR 1.7B, 30 languages; it gives no timing itself, so the bundled Qwen3 Forced Aligner adds word timing after recognition. NetEase Youdao Model Use License (the package includes LICENSE and NOTICE); requires engine v0.9.3 |
| MOSS-Transcribe-Diarize (optional) | 0.9B | Q8 · 2.26 GB (with its aligner) | OpenMOSS's joint transcription and speaker diarization, 50+ languages: the whole recording is recognized in one pass (up to 60 minutes per pass) so speaker labels (S01, S02, …) stay consistent, each subtitle line shows its speaker and SRT / WebVTT export includes it; the bundled Qwen3 Forced Aligner adds word timing, and lines in languages it can't align are timed per sentence. Apache-2.0; requires engine v0.9.7 |
| Lyric Aligner (optional) | 0.6B | Q8 · 1.30 GB | BS-RoFormer vocal separation plus Qwen3 Forced Aligner: aligns lyrics word by word to a generated song for the playback page and word LRC export (with HTDemucs 6-stem installed, Settings › Models › Defaults can switch vocal separation to it: much faster, slightly less clean); requires engine v0.9.1 |

| Use Case | Recommended Hardware | Recommended Models |
| --- | --- | --- |
| 🟢 **Lightweight & Blazing Fast** | Any CPU / 4 GB+ RAM | **Kokoro-82M** (only 189 MB Q8, millisecond latency, runs great on CPU) |
| 🟡 **High-Fidelity Voice Cloning** | 4 GB – 6 GB VRAM / 8 GB+ Apple Silicon | **VoxCPM2** (2B, 48 kHz), **IndexTTS 2.0/2.5**, **Qwen3-TTS** |
| 🔴 **Full Song & Music Generation** | 12 GB+ VRAM / 16 GB+ Apple Silicon | **ACE-Step 1.5 Turbo** (Q8 6 GB / BF16 10 GB), **ACE-Step 1.5 XL Turbo**, **YuE2 3B** |

## Voice cloning

```sh
yovoice generate --model index-2.5-q8 --text-file narration.txt --reference voice.wav --output index.wav
yovoice generate --model voxcpm2-q8 --text-file narration.txt --reference voice.wav --reference-text "The exact words spoken in the recording." --output vox.wav
yovoice generate --model omnivoice-q8 --text-file narration.txt --reference voice.wav --reference-text "The exact words spoken in the recording." --output omni.wav
yovoice generate --model qwen3-tts-base-0.6b-q8 --text-file narration.txt --reference voice.wav --output qwen.wav
yovoice generate --model breeze-tts-2-q8 --text-file narration.txt --reference voice.wav --reference-text "The exact words spoken in the recording." --voice-description "Slightly faster, relaxed tone" --output breeze.wav
yovoice generate --model ming3-tts-0.5b-q8 --text-file narration.txt --reference voice.wav --reference-text "The exact words spoken in the recording." --language en --output ming.wav
```

For VoxCPM2, omit `--reference-text` for ordinary cloning. For Qwen3-TTS Base, adding an accurate transcript enables transcript-guided cloning. OmniVoice and Breeze TTS 2 cloning always require a matching transcript. For Breeze, `--voice-description` acts as voice direction when cloning: it keeps the voice and steers pace, emotion and tone. Ming 3.0 TTS accepts an optional transcript: include it for an acoustic reference prefix, or omit it to condition only on the reference speaker.

Use a clear recording with one speaker and little background noise. In the desktop picker, choose an audio file (1 second to 10 minutes, up to 20 MB), set the start and end, and preview the selection before saving 1–60 seconds as a reference. A long file opens with the first 10 seconds selected. Both ends can be moved anywhere in the recording. When a model uses a reference transcript, enter only the words heard in the saved excerpt. CLI and API imports still select a clear excerpt automatically from files over 60 seconds.

Reference duration guidance varies by implementation:

| Model | Reference duration |
| --- | --- |
| IndexTTS 2.0 / 2.5 | The official Python inference takes the first 15 seconds for both speaker and emotion prompts. Select the intended section before inference. [2.0 code](https://github.com/index-tts/index-tts/blob/main/indextts/infer_v2.py) · [2.5 code](https://github.com/index-tts/index-tts/blob/main/indextts/infer_v2_5.py) |
| VoxCPM2 | The official cloning interface accepts a reference file without documenting a fixed seconds limit. [OpenBMB guide](https://openbmb.cn/docs/en/guides/voxcpm/voxcpm-2) |
| Qwen3-TTS Base | The team demonstrates cloning with 3 seconds; this is a demonstrated sample length. [Technical report](https://arxiv.org/abs/2601.15621) |
| OmniVoice | Recommends 3–10 seconds; optional Python preprocessing may trim recordings longer than 20 seconds if no transcript is supplied. [Official implementation](https://github.com/k2-fsa/OmniVoice/blob/master/omnivoice/models/omnivoice.py) |
| Breeze TTS 2 | YoVoice suggests 5–15 seconds of clean speech with its exact transcript. The official open-weight model card does not specify a fixed duration limit. [Model card](https://huggingface.co/BreezeBlue/Breeze-TTS-2) |
| XTTS v2 | audio.cpp recommends 6–30 seconds; the Python configuration defaults to a 10-second decoder conditioning cap. [audio.cpp guide](https://github.com/0xShug0/audio.cpp/blob/main/docs/community_models/xtts_v2.md) · [Coqui config](https://github.com/idiap/coqui-ai-TTS/blob/dev/TTS/tts/configs/xtts_config.py) |
| Ming 3.0, Plapre 3, Drama 3, Audio8, Fish Audio S2 Pro | The linked upstream cloning examples do not specify a universal fixed duration limit. [Ming 3.0](https://github.com/inclusionAI/Ming-3.0-tts) · [Plapre](https://syv.ai/produkter/plapre) · [Drama 3](https://huggingface.co/fishaudio/drama-3) · [Audio8](https://huggingface.co/Edge0/Audio8-TTS-Realistic-0.6b) · [S2 Pro](https://huggingface.co/fishaudio/s2-pro) |
| CosyVoice 3 | The official frontend does not extract speech tokens from reference audio longer than 30 seconds. [Official frontend](https://github.com/FunAudioLLM/CosyVoice/blob/main/cosyvoice/cli/frontend.py) |

## Voice design and built-in voices

```sh
yovoice generate --model voxcpm2-q8 --voice-description "A warm, calm adult narrator" --text-file narration.txt --output vox-design.wav
yovoice generate --model omnivoice-q8 --voice-description "female, young adult, moderate pitch" --text-file narration.txt --output omni-design.wav
yovoice generate --model breeze-tts-2-q8 --voice-description "A warm female voice, steady pace, clear diction" --text-file narration.txt --output breeze-design.wav
yovoice generate --model ming3-tts-0.5b-q8 --voice-description "A warm, calm adult narrator" --language en --text-file narration.txt --output ming-design.wav
yovoice generate --model qwen3-tts-voicedesign-q8 --voice-description "A deep, resonant adult narrator" --text-file narration.txt --output qwen-design.wav
yovoice generate --model qwen3-tts-customvoice-q8 --speaker Ryan --voice-description "Speak softly and slowly" --language en --text-file narration.txt --output custom.wav
```

Qwen3-TTS CustomVoice speakers are `Vivian`, `Serena`, `Uncle_Fu`, `Dylan`, `Eric`, `Ryan`, `Aiden`, `Ono_Anna`, and `Sohee`.

OmniVoice design accepts predefined comma-separated attributes, rather than free-form descriptions. Choose at most one attribute per category:

- Gender: `male`, `female`.
- Age: `child`, `teenager`, `young adult`, `middle-aged`, `elderly`.
- Pitch: `very low pitch`, `low pitch`, `moderate pitch`, `high pitch`, `very high pitch`.
- Delivery: `whisper`.

Leave the description empty for an automatic voice. For Kokoro voices and model variants, see [Kokoro](#kokoro) below.

## Expression and advanced options

IndexTTS supports `--emotion-text`, `--emotion-reference`, or `--emotion-vector` to select an expression mode. The eight emotion-vector values are ordered as happy, angry, sad, afraid, disgusted, low, surprised, and calm. Use `--emotion-strength` to adjust intensity and `--speed` for speed. IndexTTS 2.5 also supports pronunciation annotations in the text.

VoxCPM2 uses voice descriptions for speed, emotion, and dialect. `--guidance-scale`, `--inference-steps`, and `--seed` provide additional control. Transcript-assisted cloning follows the reference performance instead of adding a design description.

VoxCPM2 generates autoregressively at 6.25 frames per second. When one chunk runs too long, the voice drifts or breaks into noise, and pitch and loudness slowly sag within the chunk. YoVoice defaults to 200 characters per chunk with a 400-character limit. The default continuation strategy feeds the previous chunk into the next to keep transitions smooth; when cloning, set the long-text strategy to `stateless` to anchor every chunk directly on the reference audio.

OmniVoice supports `--speed`, `--language`, `--guidance-scale`, and `--inference-steps`. Sound tags such as `[laughter]` and `[sigh]` can be inserted into the text. Qwen3-TTS supports `--language auto|zh|en|ja|ko|de|fr|ru|pt|es|it`.

Ming 3.0 TTS supports `--language auto|zh|en|ja|ko|de|fr|es`, with `guidance_scale`, `temperature`, `trim_silence` and long-text chunking under Advanced settings. By default, CJK text is chunked at 50 codepoints and other text at 300; later chunks without reference audio keep the first chunk's voice. YoVoice does not override the chunk size.

For voice design, **Control mode** picks one of: voice description, built-in voice (some offer emotion variants), emotion, dialect (Cantonese, Sichuan-Chongqing; the target language is not used), speed / pitch / volume, or free-form instruction. Only one applies per generation. On the command line: `--option 'template_name="ip"' --speaker 灵风信_高兴`. Paralinguistic tags such as `[Laughter]` and `[Sigh]` can go anywhere in the text; the workbench can insert them for you.

### Breeze TTS 2 and dragging speech

Breeze TTS 2 sounds very natural, but its autoregressive decoder tends to drag, repeat, or trail off into long silence in the cases below. YoVoice adjusts its defaults accordingly:

- **Chunks that are too long.** The model generates 12.5 frames per second with a 2048-frame official context. audio.cpp defaults to 600-character chunks and a 1500-frame (120 s) cap, so long Chinese chunks exceed the training length. YoVoice defaults to 160-character chunks and a 900-frame (about 72 s) cap per chunk; adjust `text_chunk_size` and `max_tokens` under Advanced settings.
- **Non-bf16 inference.** The official implementation runs in bf16; fp32 activations drift into mispronunciation and repetition. YoVoice turns on the bf16 reference path on CUDA, Vulkan and Metal (about 20% slower on Metal). The CPU backend cannot use it and drags more often on long text, so a GPU is recommended.
- **Reference audio and transcript.** Use 5–15 seconds of clean, non-looping speech without background noise, and a word-for-word transcript, including any repeats.
- **Tuning order.** If it still drags, shorten chunks first (for example 80–120 characters), then lower `temperature` to 0.6–0.8. Raise `guidance_scale` to 3–4 to follow the description more closely (roughly doubles generation time). Describe pace and emotion in the same language as the text, for example "slightly faster, relaxed tone".

For long text without reference audio, the v0.9.1 engine picks a voice for each chunk separately, so the voice may change between chunks. For a stable voice, design one on a short line, save it as a voice, and clone from it.

The app shows supported options under Advanced settings. The CLI accepts repeated `--option KEY=JSON` values; query `models list --json` for each model's supported keys and limits:

```sh
yovoice generate --model qwen3-tts-customvoice-q8 --speaker Ryan --text-file narration.txt --option 'temperature=0.7' --option 'text_chunk_size=512' --output advanced.wav
```

## Additional TTS families

### Voxtral 4B TTS

Q8 (4.72 GB, default) and BF16 (8.03 GB) packages provide 20 embedded voices across 9 languages. Select one with `--speaker`, defaulting to `casual_male`; reference-audio cloning is unavailable. Advanced options are `num_inference_steps`, `guidance_scale`, `max_tokens`, and `text_chunk_size`. Model weights and preset voices use CC BY-NC 4.0.

```sh
yovoice generate --model voxtral-tts-4b-q8 --speaker fr_female --text "Bonjour." --output voxtral.wav
```

### Plapre 3

Plapre generates Danish speech at 24 kHz. BF16 (1.15 GB, default) and F32 (2.28 GB) are available. Use `--speaker tor|ida|liv|ask|kaj`, or clone with reference audio and an optional exact transcript. Advanced options cover sampling, inter-chunk silence and text chunking.

```sh
yovoice generate --model plapre-3-bf16 --speaker tor --text "Hej." --output plapre.wav
yovoice generate --model plapre-3-bf16 --voice-mode clone --reference voice.wav --reference-text "Ordene i referenceoptagelsen." --text "I morgen kommer jeg igen." --output plapre-clone.wav
```

### XTTS v2

XTTS supports 17 languages and requires 6–30 seconds of reference audio. Q8 (0.57 GB, default), Q4_K_M (0.37 GB), and Original (1.75 GB) are multi-file packages containing GPT, vocoder, and normalization data. Set `--language en|es|fr|de|it|pt|pl|tr|ru|nl|cs|ar|zh-cn|hu|ko|ja|hi`; the default is `zh-cn`. Advanced options include sampling, repetition penalty, and text chunking. Weights use the Coqui Public Model License.

```sh
yovoice generate --model xtts-v2-q8 --reference voice.wav --language en --text "Hello from XTTS." --output xtts.wav
```

### Gradium Phonon

The English Q8 package (85.5 MB) contains the model and its default voice. It does not clone voices. Advanced settings expose only `temperature` and `text_chunk_tokens`, plus `seed`.

```sh
yovoice generate --model gradium-phonon-31m-en-q8 --language en --text "Hello from Phonon." --output phonon.wav
```

### Fish Audio Drama 3

Drama3-small IQ3_XXS (10.46 GB, default), Drama 3 Q2_K (17.05 GB), and Q4_K_S (24.60 GB) share one family. The default voice needs no reference. Cloning requires audio and its full transcript. Text accepts `<|speaker:0|>` through `<|speaker:15|>` and event tags such as `[laughs]` and `[sighs]`. Advanced options are `top_p`, `temperature`, `max_tokens`, and `text_chunk_size`. CUDA performance-first mode enables `fish_drama3.perf_mode=cuda_perf`; disk-backed and CPU expert offload remain opt-in. Weights use the Fish Audio Community License.

```sh
yovoice generate --model fish-drama3-small-iq3 --text "<|speaker:0|>Hello. [laughs]" --output drama.wav
yovoice generate --model fish-drama3-small-iq3 --voice-mode clone --reference voice.wav --reference-text "The exact reference transcript." --text "<|speaker:0|>A cloned take." --output drama-clone.wav
```

### Audio8 TTS Realistic

Q8 (1.43 GB) and BF16 (1.89 GB) of the 0.6B model, derived from Fish Audio S2. The default voice needs no reference; cloning requires audio and its full transcript. Language is detected from the text. Advanced options are `temperature`, `top_p`, `top_k`, `max_tokens` and `text_chunk_size`; lower the temperature for steadier delivery across sentences. Weights use Apache-2.0.

```sh
yovoice generate --model audio8-tts-0.6b-q8 --text "Welcome back." --output audio8.wav
yovoice generate --model audio8-tts-0.6b-q8 --reference voice.wav --reference-text "The exact reference transcript." --text "A cloned take." --output audio8-clone.wav
```

### Fish Audio S2 Pro

From engine v0.9.8, audio is decoded in windows by default, which cuts decoding VRAM for a long segment from about 4.5 GB to about 0.5 GB. *Codec window frames* under Settings › Inference engine changes the window; 0 decodes the whole segment at once.

Q8 (6.32 GB, recommended) and BF16 (10.23 GB). The default voice needs no reference; cloning requires audio and its full transcript. Language is detected from the text. Write directions in square brackets inside the text, such as `[whispering]`, `[laughing]` or `[warm and happy]`; they are free text, and long text is never split inside a bracket. Advanced options are `temperature`, `top_p`, `top_k`, `max_tokens` and `text_chunk_size`. YoVoice splits long text into 120-character chunks by default, because a 200-character Chinese chunk would run close to the 1,024-step limit and be cut off. Use Q8 on cards with 12 GB or less. Weights use the [Fish Audio Research License](https://huggingface.co/fishaudio/s2-pro/blob/main/LICENSE.md) (research and non-commercial use only); Built with Fish Audio.

```sh
yovoice generate --model fish-s2-pro-q8 --text "[whispering] Welcome back." --output s2.wav
yovoice generate --model fish-s2-pro-q8 --reference voice.wav --reference-text "The exact reference transcript." --text "A cloned take." --output s2-clone.wav
```

### CosyVoice 3

**Voice conversion**: with engine v0.9.9, the same download can also replace the voice of an existing recording. *Change voice* in a speech version's menu (or on the history page, for an audio file up to 20 MB) keeps the words, tone and timing and only swaps the speaker for a voice from the reference library; no transcript is needed. Recordings can be up to 10 minutes, and the first 30 seconds of the reference are used. From the CLI: `yovoice convert-voice`.

Q8 (2.26 GB) of Fun-CosyVoice3 0.5B. Every request clones a reference voice, so reference audio is always required. With the exact transcript (`--reference-text`) the result stays closer to the reference; without it only the timbre is used, which also suits text in another language. `--voice-description` is a delivery instruction such as "请用广东话表达。" (speak Cantonese) or "Speak slowly and calmly."; when it is set the transcript is not used. Language is detected from the text. Advanced options are `speed` (0.5–2), `top_k`, `num_inference_steps` and `text_chunk_size`. Weights use Apache-2.0.

```sh
yovoice generate --model cosyvoice3-0.5b-q8 --reference voice.wav --reference-text "The exact reference transcript." --text "A cloned take." --output cosyvoice.wav
yovoice generate --model cosyvoice3-0.5b-q8 --reference voice.wav --voice-description "请用广东话表达。" --text "今日天气几好。" --option speed=1.1 --output cosyvoice-yue.wav
```

## Kokoro

Kokoro generates speech with built-in voices and does not require reference audio.

### Choose a model

| Model ID | Size | Voices and languages | Installation |
| --- | --- | --- | --- |
| `kokoro-82m-q8` | About 190 MB | 49 voices; multilingual, excluding Japanese | Download |
| `kokoro-82m-bf16` | About 212 MB | Same voices as Q8 | Download |
| `kokoro-1.1-zh-q8` | About 255 MB | 100 Chinese and 3 English voices; experimental | Download |

The official models support Chinese, American/British English, Spanish, French, Hindi, Italian, and Brazilian Portuguese. Version 1.1-zh uses different voice IDs from version 1.0.

The first Kokoro download also fetches the pronunciation libraries (eSpeak NG and MeCab, about 10 MB) from PyPI, or from the Aliyun PyPI mirror when the download source is ModelScope or the mirror. They are shared by all Kokoro models.

### Generate speech

```sh
yovoice models download kokoro-82m-q8
yovoice generate --model kokoro-82m-q8 --speaker af_heart --text "Hello, welcome." --output hello.wav
```

Use `yovoice models list --json` to see available voice IDs. Language follows the selected voice. For Chinese, use `zf_xiaobei` with the official models or `zf_001` with version 1.1-zh.

The default chunk size is 64 characters. Adjust it with `--option 'text_chunk_size=120'` if needed; each chunk is still subject to the engine's phoneme limit.

Kokoro does not support voice cloning or text-guided emotion control. Keep the CLI package's `tools/` directory intact. Generation works offline after the engine and model are installed. Full multilingual models may take longer to load the first time.

## Music generation

Music projects in the desktop app use ACE-Step 1.5 Turbo or XL Turbo for songs and instrumentals, YuE2 3B for songs and score-based instrumentals, Stable Audio 3 for instrumental music, or MiniMax-Music3 for sung songs. The separate Sound effects tab uses Stable Audio 3 Small SFX or Medium with an English description, or MOSS-SoundEffect v2 with a Chinese or English one, with short duration presets (default 5 seconds). ACE-Step, YuE2 and Stable Audio need inference engine v0.9.1 or later; MiniMax-Music3 and MOSS-SoundEffect v2 need v0.9.7.

- **Style**: a short description plus tags such as `city pop, warm synths, chill, female vocals`, up to 512 characters (YuE2: up to 2000, so you can also describe how the song unfolds, e.g. `piano and flute open, the vocal enters softly, drums join in the second verse, ends on a fade`).
- **Lyrics**: mark sections with `[verse]`, `[chorus]`, `[bridge]` and so on, up to 4000 characters. Turn on Instrumental to generate music without vocals; your lyrics are kept.
- **Duration and language**: choose Auto or 10–300 seconds, and a vocal language that matches the lyrics.
- **Arrangement**: tempo (30–300 BPM), key and time signature are planned by the model unless you set them.

Stable Audio 3 (Small Music, Small SFX, Medium) generates instrumental music or sound effects from an English description only; there are no lyrics or vocal language. Small models make up to 2 minutes and Medium up to about 6 minutes (default 30 seconds). Under **Generation mode** you can also start from an existing take of the same work:

- **Rework**: regenerates the whole take with the new description; *Amount of change* (0–1) keeps lower values closer to the original.
- **Inpaint**: regenerates only the chosen time range and keeps the rest of the take.

Stable Audio 3 weights use the Stability AI Community License: free while your yearly revenue stays under USD 1M.

MiniMax-Music3 sings your lyrics in the style you describe; it needs lyrics and has no instrumental mode. Its duration (default 60 seconds) is a budget for the model rather than an exact length, so a song can end a little earlier. Advanced settings offer inference steps, guidance scale, melody guidance scale and Top K. The weights use the [MiniMax-Music3 Community License](https://huggingface.co/MiniMaxAI/MiniMax-Music3/blob/main/LICENSE): the name MiniMax-Music3 must stay visible where it is used, yearly revenue above USD 20M needs written permission, and music you publish must be labelled as AI-generated.

MOSS-SoundEffect v2 in the Sound effects tab understands Chinese or English descriptions and makes up to 30 seconds at 48 kHz; advanced settings offer inference steps and guidance scale. Weights use Apache-2.0.

ACE Music V1 Flash and YuE2 RS-FTW 4.6B need audio.cpp v0.9.9, the engine bundled with this release. ACE Music generates songs from a style and lyrics (leave lyrics empty for an instrumental) up to 5 minutes in 48 kHz stereo; its [community license](https://huggingface.co/ACE-Music/ACE-Music-V1-Flash/blob/main/LICENSE) requires a visible [ACE Music](https://acemusic.ai) link. RS-FTW (v2 weights) is a 4.6B expansion of YuE2 that works like YuE2 3B but cannot load YuE2-3B style packs or LoRAs, and adds a separate lyrics guidance scale; its weights are CC BY-NC-SA 4.0. ACE Music uses a lot of memory: if it runs out, set `mem_saver_level` to 1 or 2 under Settings › Inference engine › model parameters.

YuE2 needs lyrics for a vocal song, and the song length follows the lyrics. It can also work from an editable melody score:

- **Write melody score**: YuE2 first writes the vocal melody and chords for the lyrics as an ABC score, without singing yet. Review it as tracks or as ABC text, change the tempo, keep only the melody, import an `.abc` file, or ask the assistant to rewrite it (an AI provider is required). Generating then follows the score: with chords YuE2 keeps your harmony, with melody only it arranges the accompaniment freely.
- **Rewrite a passage**: when a few bars of the score don't work, drag over them on the melody line above the score, or click a section name to take the whole section, then choose **Rewrite**. YuE2 continues from the bars before the passage and writes those bars again; every other note stays. Each take is kept, so you can listen to just these bars and switch between the original and the takes; one undo goes back to where you started. In intros and breaks without vocals only the accompaniment is rewritten and the chords stay. YuE2 follows the bars before the passage and does not look at the ones after it, and other repeats of the same section are not changed. To carry the change into a take you already have, use **Re-sing changed bars** in the version menu.
- **Extract from a song (cover)**: with SheetSage2 installed, pick a song up to 10 minutes long. Its melody is transcribed into a score, the original chords are dropped, and YuE2 re-sings it in your style with your lyrics. The original singer's voice and phrasing are not kept.
- **Hum a tune**: with SheetSage2 installed, record yourself humming or singing a melody (up to 2 minutes). It goes through the same extraction as a cover, so you get a melody score that YuE2 arranges in your style.
- **Style from image**: with an AI service that accepts images, pick a picture and its suggested English style tags are added to the style field.
- **Instrumental**: YuE2 writes a score first, then gives the vocal melody to instruments, keeping the chords, tempo and key. Lyrics are optional; section markers such as `[Verse]` and `[Chorus]` shape the structure. An existing score is converted the same way, and the melody score menu can convert it in place.
- **Generation**: *From score* follows the score (or writes one first); *Free* skips the score and generates directly, with no editable score. Advanced settings expose the inference steps and the score and audio sampling parameters.
- Every take stores the score it used; reusing a version restores it.
- **Re-sing changed bars**: after editing the melody score or one section's lyrics, open the version's menu and choose **Re-sing changed bars**. YuE2 sings the whole song again with the edited score and the version's seed, then only the changed bars (a whole section for a lyric change) are cut from the new take and placed into the original; every sample outside those bars stays exactly as it was. YuE2's real timing drifts from the score, so the two takes are aligned frame by frame and the seams are moved to the quietest point nearby, with a short crossfade inside the edited range. Changing the tempo, key, number of bars or number of sections still needs a full regeneration. The result is a new version labelled with the bars it re-sang.
- **Re-render the timbre**: YuE2 first writes the song as semantic tokens (melody, arrangement and phrasing), then renders them into sound. Each version keeps its tokens next to the audio, so **Re-render the timbre** in the version's menu hands them back and renders again with a new seed and the project's current inference steps, without composing again. Draft at 8 steps, then set 32 and re-render for the final version. The song stays the same note for note; only the timbre and noise change. The result is a new version labelled *Re-rendered*. Versions generated before this feature have no tokens and cannot be re-rendered.
- **Candidates**: advanced settings can make up to 4 takes in one go, each with the next seed. Every take records the seed it used, even when the seed field is empty.
- **LoRA**: under Settings › Models › LoRA, import a YuE2 `.safetensors` LoRA (or LoKr), or download a style pack; pick one for each stage in the music advanced settings. Each LoRA works on one stage: composition (melody and arrangement style) or timbre (sound and vocal texture); importing detects the stage and lists the file under it. A file that holds both stages, such as a LoRA made for ComfyUI's YuE nodes, is split into a composition and a timbre file with the same name; ntc-ai's slider files are converted too. Layouts it cannot map are rejected with the reason. Each stage has its own strength. Files are copied into the data folder, so moving the original does not break a project; changing the LoRA restarts the engine.
- **Style packs**: *YuE2 Instrumental* (composition; no vocals, use section tags only as lyrics), *YuE2 Real Audio* (timbre; closer to a real recording), *Ethio-Music-YuE2* (composition; Ethiopian styles) *YuE2 Male Voice* / *YuE2 Female Voice* (composition; lean the lead toward one adult man or woman), *YuE2 Instrumental KTO* (composition; keeps instrumentals free of singing, strength 2 matches its author's setting) and *GRVL Thunder* (both stages from one file; a raspy female rock and soul voice, English lyrics, trigger word `grvl`). They are community-made, pinned to a fixed revision and checked by SHA-256 after download; all of them are CC BY-NC 4.0, so music made with them is for non-commercial use only. *Use* sets the stages and recommended strength, fills empty lyrics with the pack's section tags, and adds the pack's trigger word to the start of the style when it has one.
- **Voice and key**: YuE2 sings in the register the vocal line is written in, so a male voice in the style does not make a high vocal line sound male. The melody score menu moves the vocal up or down an octave (accompaniment and chords stay), and changes the key of the whole score from a list (notes, chords and key together, up to ±24 semitones; each key moves in the direction that keeps the vocal in range; editing `K:` alone changes the melody instead). *Match chords of repeated sections* gives later choruses and other repeated sections the chords of their first appearance. The melody score shows a warning when the vocal's middle note is outside the C4–A#5 range YuE2 writes in.
- **Broken scores with a composition LoRA**: a composition LoRA set too strong can make YuE2 write a score with no key or meter, and the song sung from it falls apart. When a composition LoRA is active and no score is given, yovoice first lets YuE2 write the score on its own, checks it, and stops before singing if the header is broken, asking you to lower the LoRA strength. A good score is sung right away (the same result as one pass), and a score with only small problems in its bars is sung in one pass as before. Without a composition LoRA nothing changes.
- **Style wording**: name who plays rather than who does not (`only piano, double bass and drums`). `no …` / `without …` / `avoid …` do not keep an instrument out and, in community tests, made the singing sound choked; the style field warns when YuE2's style holds two or more of them.
- **Lyric meter**: a line that is much longer than the other lines of the same section (verse, chorus, …) has to squeeze extra syllables into the same melody and may sound rushed. Such lines are listed under the lyrics with their syllable count; click one to select it. This works for every model that sings lyrics.
- **Inference steps**: the timbre stage defaults to 8 steps; the official release uses 32, which is finer but takes about 4× as long for that stage on CPU.

On the playback page, lyric timing starts from the vocals detected in the mix and can be synced line by line. For a song YuE2 sang from a melody score, the words inside each line follow the score: each line is matched to its notes (one syllable per note), its start comes from the vocals heard in the song (or your line sync), and the words take the notes' rhythm. With the optional Lyric Aligner installed, **Auto-align** separates the vocals, drops interludes and long pauses, and aligns every word of the lyrics to the singing (songs up to 20 minutes; the aligner handles about 100 seconds of singing at a time, so longer songs are aligned in groups of lines split at pauses in the vocals, and re-aligning the same version reuses the separated vocals); the result is saved with the version, and the newest of auto-align and manual sync wins. Words that are still off can be fixed under **Lyric tools › Adjust lyric timing**: while playing, click a line to anchor it to the playhead, or move the whole line earlier or later (shifting the following lines along, or this line only); single words can be dragged on the timeline or tapped along while listening. All of these live in the **Lyric tools** menu at the top of the playback page.

With HTDemucs 6-stem installed, **Separate stems** in a music version's menu splits it (up to 10 minutes) into drums, bass, vocals, guitar, piano and other; each stem is saved as a version of the same project next to the original. When BS-RoFormer is available (on its own or inside the Lyric Aligner package), the vocals come from BS-RoFormer and HTDemucs splits only the accompaniment, giving cleaner vocals with less bleed. “Other” holds everything the remaining stems do not, so all six stems add back exactly to the original. HTDemucs's six categories are fixed, and its guitar and piano stems are its weakest (often bleeding into each other or into “other”); for per-instrument tracks use Transcribe to MIDI, so it can be played, exported or added to the timeline. When separation finishes the **stem studio** opens (later from **Open stems** in the version menu): the original and every stem sit side by side with one transport and playhead, each with its own waveform, volume, mute and solo — the original starts muted as a reference, so soloing it compares it with the stems. **Separate again** (in the studio or the version menu) replaces the old stems only once the new ones are ready, and **Delete stems** removes them while keeping the original; both are refused while a stem is on the timeline. **Export all stems** (in the studio) saves the mix and every stem into a new folder, named like `Song - 01 Vocals.wav` in a DAW-friendly order; all files share one sample rate and start at 0 so they line up when dragged into a DAW. With MuScriptor installed, **Transcribe to MIDI** turns a version into a new score project with one track per instrument, which opens together with the stem studio: each instrument track is rendered with your arrangement sound font so it can be heard on its own or against the original, and a muted **Metronome** track shows whether the bars line up with the song. Before it starts you can pick the model (when several are installed; the largest is the default), limit it to the instrument groups you can hear so it does not invent parts, and snap notes to a grid; these choices are remembered. The beat, meter and key are found from the notes, so bar 1 starts with the song and the bars follow it (with tempo changes when the song drifts). If the result is off, the **Beats and bars** panel on the score page halves or doubles the tempo, sets it or the meter directly, moves the bar line a beat earlier or later, and changes the snapping; each change re-reads the original transcription (note edits are replaced, Undo brings them back). **Preview tracks** on the score page opens the studio again after edits.

With Beat This! installed, the beats and bar lines are heard from the recording itself, which is steadier for soft, syncopated or drumless music; the *Beats and bars* corrections work the same way.

**Sing new lyrics** in a song version's menu (or on the version page, for a song file up to 20 MB) keeps the melody and replaces the words: BS-RoFormer takes the vocals out, YingMusic-Singer-Plus sings the new lyrics to that melody in a voice from the reference library, and the result is matched to the original vocal loudness and put back over the backing track. Write one line per phrase, about as long as the original. The reference needs its exact transcript, and melody plus reference can be at most 185 seconds. Tick *vocals only* for an a cappella recording: nothing is separated or mixed. English lyrics use eSpeak NG for pronunciation, which is downloaded the first time (shared with Kokoro). The result is a new version of the same project; it can't be shared to the community yet.

Continuation and repainting are not available yet.

## Score sound font

Score projects and `yovoice score render` use the MuseScore General sound font (`musescore-general-sf2`, SF2 · about 216 MB) with all 128 General MIDI instruments and drum kits; GeneralUser GS (`generaluser-gs-sf2`, about 32 MB) and SGM-V2.01 (`sgm-v2-sf2`, about 247 MB) are optional alternatives. No inference engine is needed. See [Score](score.md).

## Licenses

OmniVoice weights are licensed under CC-BY-NC and YuE2 weights under CC BY-NC 4.0, both for non-commercial use only. [YuE2 RS-FTW 4.6B v2](https://huggingface.co/goldhub/YuE2-RS-FTW-4.6B_v2) by Ruach Studio is adapted from YuE2-3B and licensed under CC BY-NC-SA 4.0, also non-commercial. MuScriptor weights are CC BY-NC as well; HTDemucs and Beat This! are MIT. YingMusic-Singer-Plus is CC BY 4.0 (credit the author) and contains a Stable Audio component under the Stability AI Community License, which needs a separate license above USD 1M annual revenue. Breeze TTS 2 weights use the [BreezeBlue Research and Non-Commercial License](https://huggingface.co/BreezeBlue/Breeze-TTS-2), and generated speech is not licensed for commercial use either. Fish Audio S2 Pro weights use the [Fish Audio Research License](https://huggingface.co/fishaudio/s2-pro/blob/main/LICENSE.md): research and non-commercial use only; commercial use needs a separate license from Fish Audio. Built with Fish Audio. IndexTTS has a separate [model license](../web/public/model-license.txt). Check the model publisher's license before using generated speech commercially.

## Runtime settings and streaming

Engine runtime settings live in **Settings › Engine › Runtime** and apply to every model on this computer. CPU threads use the app default when set to 0; GPU device indices are zero-based. The idle timeout defaults to five minutes, and 0 keeps the model loaded. **Unload model and clear cache** releases the current engine session when there is no active task. Changes reload the model on the next task.

**Model session options** (collapsed by default) lists the cache, precision and execution options that the installed engine's model manifest declares for each model. Options saved for an older engine that the current one no longer supports are flagged there and can be cleared.

**Listen while generating** is saved with the work and only appears when the engine offers streaming for the selected model. Streaming previews complete segments on IndexTTS. Other engines can deliver smaller chunks; the final audio is still saved as one file. Stopping the preview leaves generation running. VoxCPM2 streaming disables retrying already emitted audio. VoxCPM2, Breeze TTS 2, Qwen3-TTS and Ming 3.0 can also set the streaming chunk cadence and frame count when the engine advertises these options.

IndexTTS segment token limits and the IndexTTS 2.5 normalization switch require an engine that advertises them. The normalization switch controls audio.cpp's own text processing. The separate Python runtime's optional NeMo rules, PyTorch flags and DeepSpeed configuration are not audio.cpp session options.
