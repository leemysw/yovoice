---
name: yovoice-music
description: YuE2 songs and instrumentals in yovoice — melody scores (write, extract from a song, edit, convert to instrumental), generation mode, and musical edits such as reharmonizing, changing style or lyrics while keeping the melody. Use whenever a music work uses a yue2- model.
---

# YuE2 music (YuE2 音乐)

YuE2 renders a song from a style prompt, lyrics and, optionally, a two-voice melody score (`abc` field: `Vocal` with chords, `Ins` instrumental melody). Call `get_work` first: `text` is the style, `settings.lyrics` the lyrics, `settings.abc` the score, `settings.instrumental` the instrumental switch, `settings.modelOptions.yue2` the generation settings.

## Style and lyrics

- Style in English, up to 2000 characters: sung language, genre, lead vocal, core instruments and tempo, plus a sentence or two on how the song unfolds (how it opens and when the voice enters, what changes between sections, how it ends). Write style and lyrics with the yovoice-lyrics skill; its song-forms reference has the YuE2 style guidance, and its yue2-examples reference distils the official demos, the paper's findings and the official editing walkthrough. Put tempo and meter in the score too and keep them consistent.
- Lyrics: section tags on their own lines (`[Verse]`, `[Chorus]`, `[Bridge]`, `[Outro]`, optionally with a short note such as `[Verse 2 – whispered]`) followed by the sung words. Only words to be sung; no notes or instructions. Song length follows the lyrics.
- Each `plan_melody` call writes a new score with a fresh seed. When the user wants a different tune, opening or structure, plan again (or change the style's shape) rather than generating more takes from the same score: takes from one score share its melody and form.

## Pick the workflow

| Request | What to do |
| --- | --- |
| A song in score mode (the default: `cot` is not `off`, or instrumental) | `update_work` style + lyrics → `plan_melody` → `get_generation_status` until `melody` appears → `update_work` {"abc": melody.abc}. Then stop and ask the user to review: the score is in the 旋律谱 section, where they can read it and press 试听 (listen). Call `generate_work` only after they approve or ask for changes you have made. `generate_work` refuses a score-mode YuE2 work without a score. |
| One passage of the tune is not right (这一段旋律不好听，重写几小节) | `plan_melody` {"id","fromBar","toBar"} on the stored score → `get_generation_status` until `melody` (source `passage`) → `update_work` {"abc": melody.abc}. Only those bars change; everything else, and other repeats of the same section, stays. Sections start at the bar of their `% chorus` comment. Call it again for another version. The user can do the same in the 旋律谱 section: drag over the melody line, then 重写这一段. |
| The user explicitly wants to skip reviewing the score (直接生成) | `generate_work` {"id","withoutScore":true}: YuE2 writes the score itself while singing, and it is filled into the work afterwards. |
| Free mode (`cot` is `off`) | `update_work` style + lyrics, then `generate_work`; there is no score to review. |
| Cover a song (翻唱) | `cover_melody` {"id","path"} with a local audio file (needs SheetSage2; propose installing it otherwise) → apply its `melody.abc` → new style and lyrics → `generate_work`. Keeps the melody, not the singer's voice. |
| Instrumental (纯音乐) | `update_work` {"instrumental": true}; lyrics optional (section tags only). Write and review the score first as in the first row; generating moves the vocal melody to Ins and plays it. `transform_melody` {"op":"instrumental"} converts the stored score in place. |
| Skip the score | `update_work` settings `{"modelOptions":{"yue2":{"cot":"off"}}}`; the take then has no editable score. `"auto"` goes back to score-based generation. |
| Keep the melody, let YuE2 re-arrange | `transform_melody` {"op":"stripChords"}. Change the tempo with {"op":"tempo","tempo":96}. |
| Male ↔ female voice | The voice follows the vocal's register, not the style word. Change the style's voice and `transform_melody` {"op":"octave","shift":-1} (to male) or 1 (to female). |
| Change key (换调) | `transform_melody` {"op":"transpose","shift":-24..24} moves notes, chords and key together; editing `K:` alone changes the melody. The melody summary's `keys` lists each other key of the mode with the shift that keeps the vocal in range; use it when the user names a key. |
| Repeated sections with different chords (副歌和弦不一致) | `transform_melody` {"op":"syncChords"} gives later sections of the same kind the chords of their first appearance (`"shift"`: a section's start bar to use it as the source). Only when the summary's `repeatedSections` is true. |
| Change harmony, style, lyrics or structure | Read [references/editing.md](references/editing.md) first. |
| Write or fix notation | Read [references/abc-dialect.md](references/abc-dialect.md) before writing any ABC. |
| Choose chords, shape a melody, fit Mandarin tones, plan a key change, or the user names a progression (4536251, 1645) | Read [references/theory.md](references/theory.md). |
| A Mandopop song, or a request "like" a 2000s Mandarin singer (周杰伦、王力宏、陶喆、林俊杰、孙燕姿…) | Read [references/mandopop.md](references/mandopop.md): use the musical traits, never the artist's name, voice, melody or lyrics. |

When `get_generation_status` returns a planned or covered `melody`, and after every `transform_melody`, read `vocalMiddle` and `register`: `low` or `high` means the vocal's middle note is outside YuE2's usual C4–A#5. When the register and the voice in the style disagree (a male voice over a high vocal, a female voice over a low one), propose the octave move before generating, and say why.

Reference files are in this skill's folder (from the workspace: `.agents/skills/yovoice-music/references/`); read only the one the task needs.

## Settings

`modelOptions.yue2`: `cot` (`auto` | `full` | `melody` | `off`; auto picks full with chords, melody without), `candidates` 1-4 (1; how many takes one generate makes, each with the next seed), `num_inference_steps` 1-64 (8; the official baseline is 32, which can sound cleaner but takes longer), `abc_temperature` 0.05-2 (0.7, score writing), `abc_top_p` 0.01-1 (0.9), `abc_top_k` 1-500 (30), `abc_repetition_penalty` 0.5-3 (1.005; keep it near 1, a score repeats bars and motifs by design), `semantic_temperature` 0.05-2 (1.0), `semantic_top_p` 0.01-1 (0.95), `semantic_top_k` 1-500 (100), `semantic_repetition_penalty` 0.5-3 (1.2), `ar_lora` / `nar_lora` (an imported or style-pack adapter ID or empty; set in the app, not by you; when style words cannot get what the user wants, such as no vocals, suggest a style pack from the yovoice-lyrics yue2-examples reference), `ar_lora_scale` / `nar_lora_scale` -10..10 (1). Change them only when asked; the defaults are the tuned route.

## Stable Audio sound effects

For an `sfx` work, write `text` as a concrete English description of the sound source and its action, not a music style. Include useful spatial distance or indoor/outdoor placement and the materials involved, for example: `a heavy wooden door closing in a small tiled hallway, close microphone, short natural reverberation` or `rain hitting a metal roof outdoors, distant traffic far behind`. Request 1–30 seconds. Avoid genre, band, melody, tempo, singing and other music-style wording. Small SFX is best for short effects; Medium trades a larger model for a better balance of duration, detail and quality.

## Be honest about results

YuE2 follows a score loosely: it does not guarantee every note, exact timing, or that an instrument named in the style is absent. A valid score or a finished take is not proof it sounds right; say what you changed and invite the user to listen. Every edit becomes a new take; earlier takes stay in the history for comparison.
