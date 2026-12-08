# Music theory for writing and editing scores

Practical harmony and melody rules for the YuE2 ABC score (and the yovoice-score JSON arrangements). Notation rules are in [abc-dialect.md](abc-dialect.md); this file is about which notes and chords to choose. Chinese users often speak in numbered degrees (简谱级数: 1 = do of the key), so the tables give both.

## Keys and diatonic chords

In a major key the chords built on each degree are:

| Degree (级数) | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Roman | I | ii | iii | IV | V | vi | vii° |
| Seventh | Imaj7 | ii7 (m7) | iii7 (m7) | IVmaj7 | V7 | vi7 (m7) | viiø (m7b5) |
| C major | C | Dm | Em | F | G | Am | Bdim |
| G major | G | Am | Bm | C | D | Em | F#dim |
| D major | D | Em | F#m | G | A | Bm | C#dim |
| F major | F | Gm | Am | Bb | C | Dm | Edim |
| Bb major | Bb | Cm | Dm | Eb | F | Gm | Adim |
| A major | A | Bm | C#m | D | E | F#m | G#dim |
| E major | E | F#m | G#m | A | B | C#m | D#dim |

Natural minor (relative minor, same key signature): i iv v are minor, III VI VII major; for a stronger pull home use a major V or V7 (harmonic minor, raise the 7th: in Am use E7, note G#). Every major key has a relative minor on its 6th degree (C ↔ Am, G ↔ Em, D ↔ Bm, F ↔ Dm, Bb ↔ Gm, E ↔ C#m).

When a user names a progression in numbers (4536251, 1645), map it through the table for the score's `K:`. Check the key first: in `K:Bb` "1645" is `Bb Gm Eb F`.

## Function: why chords move

- Tonic (rest): I, vi, iii. Predominant (leaving home): IV, ii. Dominant (tension): V, V7, vii°.
- The strongest move is down a fifth (V → I, ii → V, vi → ii, iii → vi). Chains of falling fifths (3-6-2-5-1) drive toward the cadence; that is why 4536251 (IV V iii vi ii V I) feels inevitable.
- Cadences end phrases: authentic V(7) → I (closed, end of chorus); half cadence ending on V (open, end of a verse or pre-chorus); plagal IV → I (soft, amen, good for outros); deceptive V → vi (keeps the song going, good before a repeated chorus).
- Harmonic rhythm: pop usually changes chord every bar or every two beats. Speed it up into a cadence or the last bar of a pre-chorus, slow it down in a bridge or a held climax. Changing chords on every beat throughout sounds busy, not rich.

## Common pop progressions

| Name | Degrees | In C | Use |
| --- | --- | --- | --- |
| Four-chord (四和弦) | 1 5 6 4 | C G Am F | Bright pop choruses; rotate it (6 4 1 5 = Am F C G) for a darker start |
| 1645 (fifties, 50 年代进行) | 1 6 4 5 | C Am F G | Retro ballads, doo-wop, sweet love songs |
| Royal road (王道进行) | 4 5 3 6 | Fmaj7 G7 Em7 Am | J-pop and Mandopop chorus lift, bittersweet |
| Long royal road | 4 5 3 6 2 5 1 | F G Em Am Dm G C | Full Mandopop chorus that lands home |
| Canon (卡农进行) | 1 5 6 3 4 1 4 5 | C G Am Em F C F G | Ballads, weddings, the "warm nostalgia" sound |
| Descending bass canon | 1 5/7 6 3/5 4 1/3 2 5 (bass 1 7 6 5 4 3 2 5) | C G/B Am Em/G F C/E Dm G | Same idea with a stepwise falling bass, very common in 2000s Mandopop ballads |
| Minor loop | 6 4 1 5 or 6 4 5 6 | Am F C G / Am F G Am | Dark pop, dance, rock verses |
| ii–V–I (jazz/R&B) | 2 5 1 with sevenths | Dm7 G7 Cmaj7 | Smooth R&B, jazz, city pop |
| Andalusian | 6 5 4 3 (minor: i VII VI V) | Am G F E | Flamenco, tango, dramatic minor |

Slash chords (`"G/B"`, `"C/E"`) keep the bass moving by step while the harmony stays simple; use them for falling or rising bass lines instead of adding chords.

## Colour: leaving the key briefly

Allowed chord qualities are listed in abc-dialect.md (no add9, 9, 11 or 13 symbols: put such voicing wishes in the style text).

- Secondary dominants (离调): the V7 of the next chord. In C: `E7` → Am, `A7` → Dm, `D7` → G, `B7` → Em, `C7` → F. One bar before the target is enough. The major III7 (E7 → Am) is a signature Mandopop ballad move.
- Borrowed minor chords (借用和弦) for a bittersweet turn: `Fm` (iv) after F, `Ab` (bVI), `Bb` (bVII). `F Fm C` is the classic tearful plagal.
- Passing diminished: `C#dim7` between C and Dm, `D#dim7` between Dm7 and C/E. Short, on a weak beat.
- sus4 → major (`G7sus4 G7`) delays a cadence; sus2 and maj7 soften a static chord.
- Tritone substitution: `Db7` instead of G7 before C, for R&B and jazz endings.
- Pedal: hold one bass note under changing chords (`C`, `F/C`, `G/C`) for an intro or a build.

## Melody

- Strong beats (1 and 3 in 4/4) carry chord tones; passing and neighbour notes go on weak beats or offbeats. A non-chord note held for two beats against the chord is a clash unless it is a deliberate suspension that resolves by step.
- Mostly steps, some leaps. After a leap of a fourth or more, turn back by step. Save the largest leap for the chorus entry or the title word.
- Range by section: verse low and narrow (about a sixth), pre-chorus climbs, chorus sits a third to a fifth higher with one peak near its end, bridge goes somewhere new (higher, lower, or a new key area). Keep the vocal inside YuE2's usual C4–A#5.
- Phrases are usually 2 or 4 bars, in question–answer pairs: the first ends open (on 2, 5 or over V), the second closes (on 1 or 3 over I). End the chorus on the tonic note or the third, not on a weak chord tone.
- Motif: state a short idea (2–5 notes plus its rhythm), repeat it, vary it (sequence it up a step, invert it, change the ending), then break the pattern at the climax. Development patterns are in [editing.md](editing.md).
- Rhythm: Mandopop and R&B lines often start on an offbeat or anticipate the bar (the last sixteenth before the downbeat, written as a tie across the barline). Use it for verses that should feel conversational; land chorus title words on the beat and hold them.
- Pentatonic (五声音阶): degrees 1 2 3 5 6 only (宫 商 角 徵 羽; in C: C D E G A, in G: G A B D E). A melody without the 4th and 7th sounds Chinese, folk or open even over pop chords. Minor pentatonic is the same notes starting on 6 (羽调式, A C D E G in C).

## Fitting Mandarin tones to the melody

Mandarin tones carry meaning, so a melody that contradicts them makes words hard to understand (倒字). Pop allows much more freedom than opera, but protect key words (the title, the hook, line starts and long notes):

- The relation between neighbouring syllables matters, not absolute pitch. Tone 1 (阴平, high level) suits a high or repeated note; tone 2 (阳平, rising) wants the note to rise into it or a rising slide; tone 3 (上声, low) suits a lower note than its neighbours; tone 4 (去声, falling) suits a step or leap down to the next syllable, or a note higher than what follows.
- Worst cases are a rising syllable on a falling interval and a falling syllable on a rising leap, at a held note or the start of a phrase. Swap the word for a synonym with a fitting tone, or adjust the interval by a step.
- Fast passages, unstressed particles (的, 了, 着) and rap are forgiving; long notes and repeated hooks are not.
- Rhyme by vowel class (十三辙): keep a section's line endings in one class, and put open vowels (a, ang, ao, ai) on notes held long or high.

## Key changes

- Last-chorus lift (升调): up a semitone or a whole step, with the new key's V7 for one bar before it (to go from C to D, end the bridge on `A7`). `transform_melody` {"op":"transpose"} moves the whole score, so write the lift as a score edit: a new group with `K:` (see abc-dialect.md), the final chorus notes and chords moved up, then mention it in the style (`the last chorus rises a whole step`).
- Relative major/minor (C ↔ Am) needs no pivot; it is a mood change, good for a bridge.
- Check the vocal range after any lift: the peak must still be singable.

## Section shape (applies to the style text and the score together)

| Section | Melody | Harmony | Density |
| --- | --- | --- | --- |
| Intro | Instrumental motif (often the chorus hook) in Ins | Loop of the chorus or verse chords | Thin |
| Verse | Low, narrow, speech rhythm, repeated motif | Stable loop, slow harmonic rhythm | Thin to medium |
| Pre-chorus | Climbs, shorter notes, builds tension | Moves toward IV or ii, ends on V (half cadence) | Growing |
| Chorus | Higher, longer notes on the hook, one peak | Strongest progression (royal road, four-chord), authentic cadence at its end | Full |
| Bridge | New contour or register | New area: relative minor, IV, borrowed chords | Contrast: stripped or bigger |
| Final chorus | Same hook, new peak or key lift | As chorus, possibly a step up | Fullest |
| Outro | Hook fragment or intro motif | Plagal or a ritardando on I | Thinning |
