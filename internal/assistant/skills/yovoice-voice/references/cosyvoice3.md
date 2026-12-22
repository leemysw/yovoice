# CosyVoice 3 0.5B (cosyvoice3-0.5b-q8)

Apply with `update_work` {"id","settings":{...}}. Requires audio.cpp v0.9.7. Output is mono 24 kHz.

- Always requires `voiceId` (every request clones the reference voice). Do not use `voiceMode` or `speaker`.
- `referenceText` (optional, max 2000 chars): the exact transcript of the reference audio keeps the result closer to it; leave empty to borrow only the timbre, which also suits text in a different language.
- `voiceDescription` (optional, max 500 chars): a delivery instruction, e.g. "请用广东话表达。" (Cantonese), "请用尽可能慢的语速说。", or "Speak warmly with clear articulation." When set, `referenceText` is not used.
- Language is detected from the text: Chinese, English, Japanese, Korean, German, Spanish, French, Italian, Russian and Cantonese. Do not set `synthesisLanguage`.
- `seed`: 0-4294967295; omit or -1 for random. Generic emotion and speed fields are not used.

Advanced (`modelOptions` {"cosyvoice3":{...}}): `speed` 0.5-2 (1), `top_k` 1-200 (25), `num_inference_steps` 1-50 (10, flow decoder steps), `text_chunk_size` 1-12000 characters per chunk (default about 300 for English and 80 for Chinese, Japanese and Korean; larger values can skip sentences).
