# Score

[简体中文](score_zh.md)

A Score project writes music as a score: each track is one instrument and notes are placed by bar and beat. yovoice renders every track with a General MIDI sound font, levels it by role and mixes the result. Unlike Music generation, scores involve no AI inference: the same score always renders the same way, and you can change any single note, instrument or track level precisely.

Good uses:

- Ask an Agent (Claude, Codex, …) to write an underscore that follows your video's sections and length, then audition, adjust and export it in yovoice.
- Import an existing MIDI file, swap instruments, adjust levels and render a WAV.
- Export the score as MIDI and continue in a DAW.

## Sound font

Rendering needs the MuseScore General sound font (`musescore-general-sf2`, SF2, about 216 MB) with all 128 GM instruments and drum kits. Download it in Settings › Models › Score sound fonts, or run:

```sh
yovoice models download musescore-general-sf2
```

Two more General MIDI sound fonts can be downloaded and switched without changing the score:

| ID | Character | Size |
| --- | --- | --- |
| `musescore-general-sf2` | Default, balanced | 216 MB |
| `generaluser-gs-sf2` | GeneralUser GS: compact and clean, detailed piano and drums, free for commercial music | 32 MB |
| `sgm-v2-sf2` | SGM-V2.01: more realistic piano, strings, guitars and brass, slower to render; the author states no license | 247 MB |

Pick one in the score's settings panel, or pass `--soundfont ID` to `yovoice score render`.

Scores do not need the inference engine or a GPU.

## In the desktop app

1. New project › Score. Start from the example, or import MIDI or a score (`.mid`, `.midi`, `.json`).
2. The picture behind the page is the whole song as a range of staff-line hills: left to right is time, the top ridge follows the melody and the ones below follow the other parts. Once the score is rendered, the sun travels with playback; click the picture to jump.
3. The tracks at the bottom show section names and bar numbers (tempo changes are drawn at their real length), one row per track. Change the instrument (GM program), role and target level there, or turn a track off. Hover over a section name for its start time and bars, so you can line it up with narration.
4. The inspector edits the sound font, tempo, meter and key.
5. Render music to create a mixed WAV, kept as a version of the project that you can play and export.
6. Export saves MIDI or score JSON. In the desktop app, *Sheet music PDF (MuseScore)* also engraves the score with MuseScore 4 into a folder: full score, one PDF per part, tablature for guitar and bass, and MusicXML. Install MuseScore 4 from musescore.org first. To have an Agent write the score, give it the [format](#format) below or the tools in [CLI and Agents](#cli-and-agents).
7. With an [AI service](ai.md) set up, ask the assistant to write a whole arrangement from a description and a length, and keep revising it in the conversation.

## Format

```json
{
  "tempo": 100,
  "timeSignature": [4, 4],
  "key": "D minor",
  "sections": [
    { "name": "Intro", "start": 1, "end": 6 },
    { "name": "Build", "start": 7, "end": 18 },
    { "name": "Outro", "start": 19, "end": 22, "tempo": 88 }
  ],
  "tracks": [
    {
      "id": "violin", "name": "Violin", "role": "melody", "program": 40,
      "reverb": 0.35, "pan": 0.2,
      "humanize": { "velocity": 6, "timingMs": 4 },
      "dynamics": [{ "start": 7, "end": 9, "from": 0.35, "to": 1 }],
      "notes": [{ "bar": 7, "beat": 1, "pitch": 69, "length": 2, "velocity": 84 }]
    },
    {
      "id": "drums", "name": "Drums", "role": "drums", "program": 0, "drums": true,
      "notes": [{ "bar": 7, "beat": 1, "pitch": 36, "length": 0.25, "velocity": 100 }]
    }
  ]
}
```

| Field | Meaning |
| --- | --- |
| `tempo` | Tempo in BPM, 30–300. |
| `timeSignature` | Meter such as `[4, 4]`, `[3, 4]` or `[6, 8]`. Beats are quarter notes, so 6/8 has 3 beats per bar. |
| `key` | Key, up to 40 characters; it does not change the rendering. Written as `D minor`, `Eb major` or `F#m`, it becomes the key signature of exported MIDI and sheet music; anything else is only a note. |
| `sections` | Optional sections: name, first and last bar (inclusive) and an optional tempo, for tempo changes and lining up with picture. |
| `tracks[].program` | General MIDI program 0–127, e.g. 0 piano, 40 violin, 42 cello, 48 string ensemble, 89 warm pad. |
| `tracks[].drums` | Drum kit on MIDI channel 10; pitch selects the drum: 36 kick, 38 snare, 37 side stick, 42 closed hat, 46 open hat, 49 crash. |
| `tracks[].role` | `melody`, `piano`, `strings`, `bass`, `drums`, `pad`, `arp` or `other`; sets the default target level. |
| `tracks[].level` | Target level in dBFS (RMS of the audible part), -60 to 0; defaults by role. |
| `tracks[].pan` / `reverb` | Pan from -1 (left) to 1 (right); reverb send 0–1. |
| `tracks[].humanize` | Random velocity (0–40) and timing offset (0–50 ms), seeded so every render is the same. |
| `tracks[].dynamics` | Crescendo or diminuendo: ramps expression from `from` to `to` (0–1) between two bars. |
| `tracks[].mute` | Silences the track while keeping its notes. |
| `notes[]` | `bar` and `beat` start at 1 and `beat` may be fractional (1.5 is the second half of beat 1); `pitch` is MIDI (60 = C4); `length` is in beats; `velocity` 1–127. |

Limits: 512 bars, 32 tracks, 20,000 notes, 10 minutes.

### Mixing

Each track is rendered on its own, levelled to its target, then summed; the mix is peak-limited to -1 dBFS with a 2 second reverb tail. Default levels keep lead parts forward and pads back:

| Role | Default level |
| --- | --- |
| melody, piano | -21 dBFS |
| strings | -23 dBFS |
| other | -24 dBFS |
| bass, drums | -25 dBFS |
| pad, arp | -29 dBFS |

Under narration you will usually lower the whole bed further on the timeline.

## CLI and Agents

```sh
yovoice score render score.json --output music.wav --stems stems/
yovoice score midi score.json --output score.mid
yovoice score from-midi song.mid --output score.json
yovoice score sheets score.json --output-dir sheets/
```

- `render` reads score JSON or MIDI and writes a mixed WAV; `--stems DIR` also writes each levelled track (`01-Piano.wav`, …). `--soundfont ID` picks another installed sound font.
- `midi` / `from-midi` convert between score JSON and standard MIDI without a sound font.
- `sheets` engraves with MuseScore 4 (installed separately; set `YOVOICE_MUSESCORE` if it isn't found) and writes the MIDI, MusicXML, a full-score PDF, a PDF per part and a tablature PDF for guitar and bass. Scores whose notes are aligned to a grid keep the score's key signature; for an unaligned transcription MuseScore works the key out itself and can be wrong, so turn on *Snap to grid* under *Beats and bars* before exporting. The directory must be empty or new; `--triplets` suits transcriptions that are mostly in triplets. stdout has `{"folder": "...", "files": [...]}`.
- Existing files are never overwritten. On success stdout has JSON: `{"path": "...", "duration": 54.9, "bars": 22, "tracks": 7, "stems": "..."}`.

The remote service's MCP exposes `render_score` with `title`, `score` and an optional `soundFont` (an installed sound font ID), returning `id`, `duration` and `downloadPath`; see the [API guide](api.md).

When importing MIDI, each track × channel becomes a track; tempo comes from the first tempo event, meter and key from the opening signatures (the key stays empty when the file has the default C major but the notes do not sound like it), and channel 10 becomes a drum kit. Imported tracks get the `other` role, which you can change.

## Limitations

- Instruments come from an SF2 sound font. They suit underscores and sketches, not the character of synth plugins (VST) or sampled instrument libraries.
- Notes cannot yet be drawn in the overview; edit notes by importing a score or MIDI.
- Reverb is a simple send; there is no EQ or compression.
