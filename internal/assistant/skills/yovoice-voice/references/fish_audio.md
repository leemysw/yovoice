# Fish Audio S2 Pro (fish-s2-pro-q8 / -bf16)

Apply with `update_work` {"id","settings":{...}}. Requires audio.cpp v0.9.7. Output is 44.1 kHz. Weights use the Fish Audio Research License: research and non-commercial use only.

- `voiceMode=design` (default): the model's default voice; do not set `voiceId`.
- `voiceMode=clone`: requires `voiceId` and a nonempty `referenceText` (max 2000 chars) containing the exact full transcript.
- Language is detected from the text. Do not set `synthesisLanguage`.
- Write directions in square brackets inside the text, such as `[whispering]`, `[laughing]` or `[warm and happy]`; they are free text, not a fixed list. Long text is never split inside a bracket.
- `seed`: 0-2147483647; omit or -1 for random. Generic speed and emotion fields are not used.

Advanced (`modelOptions` {"fish_audio":{...}}): `temperature` 0.05-1.95 (0.8), `top_p` 0.01-1 (0.8), `top_k` 1-200 (30), `max_tokens` 1-4096 (1024, semantic steps per chunk, about 21.5 per second), `text_chunk_size` 1-12000 (120 characters per chunk). Each chunk needs about 5 MiB of GPU memory per audio frame to decode, so keep `text_chunk_size` short on cards with 12 GB or less; Chinese text runs about 4 characters per second.
