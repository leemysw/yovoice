# YuE2 in practice: what the official demos, the paper and community tests show

A study sheet distilled from the YuE2 paper (arXiv 2609.33757), the 65 score-planned demos on https://map-yue2.github.io and its agentic-editing walkthrough. Read it for ideas when writing or revising a YuE2 song. These are patterns that worked, not templates: combine them, bend them to the user's idea, and never copy the demo lyrics.

## What the paper measured

- Planning helps. With the same checkpoint and prompts, experts preferred songs that first wrote a score (49.3% of judgements) over songs without one (34.6%).
- The score is the composition. A finished song matches its own score's melody at 0.95 similarity and another score written for the same prompt at only 0.22. A different tune, opening or form comes from a new or edited score; the style dresses the score in instruments, voice and production.
- Score edits are followed and the rest stays. Edited notes hit the target pitch 84% of the time, chord edits 80%, rhythm edits 73%, key changes 91/100, tempo 96%, while unedited melody and harmony stay 90–94% intact. Local edits are a reliable tool, not a gamble.
- Planned melodies develop motifs: a low–low–high–high verse figure changes its intervals on each repeat, then returns an octave higher with longer held endings in the chorus. Without planning the verse repeated one figure four times. See "Develop a motif" in the yovoice-music editing reference.
- Takes differ. The benchmark picked the best of 2 or of 8 candidates. Listening to more than one take (or score) is part of the process, not a failure.

## What the 65 planned demos look like

| Aspect | Range in the demos |
| --- | --- |
| Tempo | 68–196 BPM, about 120 in the middle; fast songs are common |
| Meter | 4/4 (55) or 2/4 (10); the score writer did not produce 3/4 or 6/8 |
| Key | 39 minor, 26 major |
| Voice entry | from 0 s (cold open) to 57 s, typically 10–25 s |
| Sections in the score | 4–14; the writer adds intro and interlude sections on its own |
| Length | 1.5–6 minutes |
| Style length | from one word (`funk`) to about 1000 characters |
| Section tags in lyrics | about a quarter use none at all |

Languages: Mandarin, English, Japanese, Korean, Spanish, Russian. Genres range from barbershop and bluegrass to Ethio-jazz, grime and cyber metal.

## Patterns worth borrowing

**Narrate the arrangement over time.** Japanese easy listening, 85 BPM, D#m, voice at 23 s:
`A gentle and melancholic piece beginning with a delicate piano melody and a breathy, expressive flute line. A soft, clear female vocal enters, singing in a gentle, almost lullaby-like style. The arrangement gradually builds, introducing a subtle, downtempo lo-fi hip-hop beat with a soft kick and snare, complemented by a warm bassline and atmospheric synth pads. … The song concludes with a beautiful instrumental outro featuring the piano and flute, fading into silence.`
Lyrics: `[Intro: Piano & Flute]` → Verse 1 (4) → Verse 2 (4) → Chorus (4) → `[Instrumental Break: Piano, Flute, Drums]` → Verse 3 → Verse 4 → Chorus → `[Outro: Piano & Flute]`. Two verses before each chorus, instrumental tags with no words.

**Give each section a role in the style.** Alternative metal, 100 BPM:
`Male lead vocal — expressive, powerful, and slightly gritty. Verses combine melodic rap and atmospheric spoken delivery; choruses are sung with intensity and emotional depth. … Include a short guitar solo or synth break before the final chorus.`
Tags repeat it: `[Verse 1 – Melodic Rap / Spoken Rhythmically]`, `[Pre-Chorus – Sung softly]`, `[Chorus – Big emotional hook]`, `[Final Chorus – Full power, layered vocals]`, `[Outro – Piano + fading echo]`.

**Cast a duet through the tags.** Spanish flamenco–rap, 2/4, 95 BPM:
`flamenco gipsy female vocals, deep male spanish rap voice, hip hop beat with cajón and bass, flamenco guitar, palmas, 95 bpm, joyful energy, … no melancholy, festive rhythm, call and response vocals …`
Tags: `[Intro – female flamenco vocals, slow compás, soft palmas]` → `[Beat drops – male rap enters, groovy hip-hop rhythm]` → `[Chorus – female flamenco vocals, hand claps]` → `[Verse 2 – male rap with female ad-libs]` → `[Female ad-libs – flamenco "jaleos" style]` (one line) → `[Bridge – vocal duel, call & response]` → `[Final Chorus – both voices together]` → `[Outro – slow fade with guitar and cajón]`.

**Open cold.** Three demos start singing at 0 s:
- Japanese dance-punk, 130 BPM: a 7-line chant intro (`Cha-cha-cha…`, `Don't stop`) instead of an instrumental one, then verse, pre-chorus, chorus; later `[Guitar Solo]`, `[Vocal ad-libs]`, `[Breakdown]` before the last chorus. Style: `opens with layered, atmospheric female vocal chops … rap-like sections, a more melodic and atmospheric bridge, and a powerful build-up leading to a final, anthemic chorus.`
- Mandarin dance-pop, 122 BPM: no intro tag, the lyrics start at `[Verse 1]`; the chorus is 9 lines and the outro reuses its hook.
- Korean emo hip-hop, 170 BPM: no intro tag; the style still asks for `a lonely acoustic guitar intro transitioning into an explosive chorus`.

**Describe the sound like a producer.** Mandarin R&B, 98 BPM: a 977-character sheet of textures, e.g. `Intro starts with a clear and emotional lead synth melody, simple and memorable … tight punchy kick, natural snare with soft room reverb, minimal hi-hat pattern, smooth R&B bounce … high-frequency bell-like pluck synth in the background … wide atmospheric pads with slow attack … minimal and clean arrangement, layered but spacious`. Useful when the user cares about the production more than the form.

**Constrain by naming who plays.** Barbershop, 2/4, 90 BPM: `Four male harmony voices (lead, tenor, baritone, bass). Playful swing rhythm, finger snaps, bright close chords … No instruments.` The demos that keep an instrument out first list exactly who plays and then add at most one short exclusion (`no guitars`); none piles them up (see the negative-words rule below).

**Say very little.** `funk`, `1980s pop, classic rock`, `dance, female vocals`, `ballad, Blues` all produced full songs; YuE2 picks the arrangement. A good choice when the user wants surprise or you want to hear what the model does with the lyrics alone.

**Plan instrumental moments.** Mandarin big-band Christmas swing, 134 BPM: `[Intro - Big Band Fanfare]`, `[Instrumental Break - Horns]`, `[Instrumental Break - Piano & Horns]`, `[Final Instrumental Flourish]`, with the style naming them: `a brief, reflective bridge, and a short, playful chiptune-style synth break before a grand finale with a classic big band flourish.`

**Expect half and double time.** A grime prompt asking for 130–140 BPM came out as 2/4 at 70, which feels the same; a 155 BPM metal prompt came out at 93. Check `Q:` in the planned score.

## The official editing walkthrough ("The Last Train")

One Mandarin song, revised step by step with an agent; each step kept the previous take for comparison.

1. Generate: style `Mandarin, contemporary acoustic pop, warm expressive female lead vocal, clear Mandarin diction, piano, clean electric guitar, melodic electric bass, tight acoustic drums, bright singable chorus, intimate verses, hopeful bittersweet mood, polished studio recording, 4/4, 96 BPM`. Lyrics: Verse 1 (4) → Pre-Chorus (2) → Chorus (4) → Verse 2 → Pre-Chorus → Chorus → Bridge (2) → Final Chorus → Outro (2), lines of two balanced halves (`末班车的窗 映着你的脸`).
2. Reharmonize: keep melody and lyrics, swap pop chords for major and minor ninths and dominant thirteenths, change the style to vocal jazz. Two comparison takes rendered alongside: the old score with only the new style, and the melody without chords so YuE2 arranges freely.
3. Arrange: "no guitar, more swing": style lists exactly who plays (`voice accompanied only by piano, double bass and drums, no guitars, medium swing, loose triplet feel, relaxed behind-the-beat vocal phrasing`), tempo to 104, small rhythmic loosening of the melody, plus an original-melody comparison.
4. Quote a tune in the bridge, then reshape: slow to 88 BPM, rewrite the bridge lyric to prepare the quotation, give the interlude to tenor saxophone, and say it in the style (`the singer rests during the instrumental saxophone solo`).
5. Develop and correct: the first quotation only repeated the opening; the user gave the full tune by scale degrees and the agent wrote all six phrases. Listen for what is actually there, not what the score intended.
6. Recolor: a second statement with chromatic bass, tonicizations, tritone substitutions and brief 3/4 bars, with the style naming them (`mostly 4/4 with brief 3/4 transitions as written`).
7. Refine: English lyrics fitted to the notes (syllables, stress, open vowels on held notes), chord clashes under long notes repaired, then two phrasing passes. The researcher picked the final take by ear.

Lessons: change one thing at a time and keep a comparison; the style always restates what the score does; the user's ear decides.

## What community tests found

Side-by-side runs by community LoRA authors (dozens of songs per claim) and the official docs agree on these; follow them when writing for YuE2:

- **One genre, one voice, three or four instruments.** Clashing genres pull against each other. Describe the voice's texture (`breathy alto`, `gritty male lead`), name concrete instruments with the lead first (`Rhodes piano, upright bass, brushed drums` beats `jazzy`), and describe sounds, never artist names.
- **A key in the style does nothing.** `A minor` changed the key in 0 of 18 runs. The key comes from the notes in the score, so changing it means rewriting the notes; tempo is the score's `Q:`, and the style's BPM should match it.
- **You cannot assign voices per section.** `[Chorus - male rap vocal]` or roles in the style placed no voice in 12 of 12 songs; two voices in the style only means both may appear.
- **`instrumental` or `no vocals` in the style does not stop singing** (6 of 6 songs sang). Use the instrumental switch; the steadiest route is the YuE2 Instrumental style pack (below). `a cappella` kept a pad under the voice in 61 of 72 songs; `no guitars`-style exclusions are a lean, not a rule.
- **Do not stack negative words.** A community test added `no …`, `avoid …` and `without …` tails to styles whose plain version let in an unwanted instrument: none reliably kept it out (`avoid` and `without` let it in on every seed heard), and every tail made the singing sound choked and the diction slurred. List exactly who plays instead (`only piano, double bass and drums`), keep at most one short exclusion, and use the instrumental switch or a style pack for what words cannot do.
- **Match syllables to notes.** YuE2 sings one syllable per note: when a line has as many syllables as its phrase has notes, 84-92% of words land on their note; with more syllables it drops to 65%, with fewer to 57%, and overflow spills into the next line. Keep repeated sections (especially the chorus) at the same syllable count, and write every repeat out in full, never `(repeat chorus)` or `[Chorus x2]`.
- **Keep sections short.** Four to eight lines each. The length of the song follows the lyrics.
- **Openings.** A sung `[Intro]` is unstable; start on `[Verse]` or `[Chorus]`, and leave `[Intro]` or `[Interlude]` empty for an instrumental passage. A tag may name instruments, such as `[Intro: Piano & Flute]`, as a lean.
- **Capitals are not stress marks.** A capital inside a word splits it into different tokens, so the whole song changes. To move stress, move the syllable onto a strong beat in the score.
- **The voice follows the score's register, not the style's gender word.** `male vocal` over a score whose vocal sits in a woman's range still comes out female or as a strained high male voice, and the reverse. YuE2's own scores keep the vocal's middle note between C4 and A#5 as written (it sings an octave lower). To switch between a man's and a woman's voice, move the vocal line an octave (`transform_melody` {"op":"octave"}) as well as changing the style.
- **A key change means moving the notes.** Editing `K:` only re-reads the same letters in the new key, which changes the melody. Transpose the whole score instead (`transform_melody` {"op":"transpose","shift":-24..24}; the melody summary lists `keys`, the other keys of the mode with the shift that keeps the vocal in range). Avoid keys spelled with E# or B# (A#m, D#): YuE2 reads them as E and B.
- **Repeated choruses should share chords.** YuE2 often writes different chords for the second chorus. Once the first one is right, `transform_melody` {"op":"syncChords"} gives every later section of the same kind (from `% chorus`-style comments, trailing numbers ignored) the chords of its first appearance; `"shift"` set to a section's start bar uses that section as the source instead. Sections with a different bar count or bar lengths are left alone. The melody summary's `repeatedSections` says whether there is anything to match.
- **Put the genre word first.** A controlled 2×2 community test (genre word on/off × LoRA on/off, fixed seed) found that a leading genre word such as `eurodisco` alone moved the whole song to that genre, because the composition stage writes the score from it, while a timbre-only LoRA made no audible difference either way. Change genre with the first word of the style; timbre-only "style" LoRAs mostly do nothing.
- **Kanji get misread.** In Japanese, a line that keeps coming out wrong usually has a kanji sung with another reading; rewrite that line in kana. Do the same for hard-to-pronounce foreign words.
- **Check the words by transcription.** Transcribing the sung vocal and comparing it with the lyrics finds wrong or skipped lines faster than listening; reseed the takes that do not match.
- **Same seed, same song only with identical settings.** Change one thing at a time and compare against the previous take.

## Style packs (LoRA)

YuE2 has two stages, each with an optional LoRA: composition (`ar_lora`, writes and performs the score) and timbre (`nar_lora`, turns the performance into sound). The user downloads or imports them under Settings › Models › LoRA and picks them under Music › Advanced › LoRA; you cannot attach one, but suggest a pack when style words are known not to work:

- **YuE2 Instrumental** (composition): no vocals in 17 of 17 test songs at strength 1 with full planning and bare lowercase section tags (`[intro]`, `[verse]`, `[chorus]`, `[bridge]`, `[outro]`) as lyrics. Melody planning, words in the lyrics or strength 0.5 bring the voice back.
- **YuE2 Real Audio** (timbre): a sound closer to a real recording; combines with any composition LoRA.
- **Ethio-Music-YuE2** (composition): Ethiopian styles.
- **YuE2 Instrumental KTO** (composition): preference-trained on YuE2's own instrumentals; tracks with a voice fell from 56% to 0% in the author's blind test, with slightly simpler arrangements. Strength 2 is the author's setting. The author enables it only while the score is performed, so it is closest to that test when the score is written and approved first.
- **GRVL Thunder** (both stages, one file): a raspy, powerful female rock and soul voice. The style must start with the trigger word `grvl` (the app's *Use* adds it), English lyrics, score-based generation, strength 1 on both stages.
- **YuE2 Male Voice / YuE2 Female Voice** (composition): voice sliders that lean the lead toward one adult man or woman, strength 0 to 1. They do not overrule the score's register: pair the male pack with a vocal an octave down when the score sits in a woman's range, and the reverse.

All of these are CC BY-NC 4.0: say so when you suggest one, since the music is then for non-commercial use only.

To compare LoRAs, keep the score and the seed and change only the LoRA: the beat and the melody mostly stay, though the voice may enter a line early or late or drop a chorus tail. Songs with a clear beat and a melody that moves little survive a genre swap best. A file with both stages, such as a ComfyUI YuE LoRA, is split into both lists on import. A pack with a trigger word needs that word at the start of the style; without it the LoRA barely acts. Do not suggest LoRAs trained on other artists' recordings for anything the user will publish.

## Using this

Pick the patterns that serve the user's idea: a duet wants cast tags, a dance track a cold open and a breakdown, a lullaby a narrated build. Mixing two of them often gives something no single demo has. Tell the user in a line what you tried, so the next round can push further or pull back.
