import catalogFile from '@internal/catalog/catalog.json';
import engineFile from '@internal/catalog/engine.json';
import aiPresets from '@internal/llm/presets.json';
import audited from '@internal/desktop/audited.json';
import { performanceSettings, newId, isRecognizer, isMidiModel, createDraft, type Score, type ScoreTiming, type MidiOptions, type Draft, type State, type Preferences, type Character, type SynthesisSettings, type AIProvider, type AITask, type Activity, type LocalAPIStatus, type LogFilter, type Asset, type AssetKind, type AssetResult, projectKind, modelMainFile, type MessageCode, type TranscriptCaption, type TranscriptContent, type TranscriptTurn, type CommunityItem, versionAtLeast } from '../../workbench';
import { download } from '../client';
import { CallError } from '../call-error';
import { encodeError, previewExportLogs, previewLog, previewQueryLogs } from '../preview-logs';
import { preview, publish } from './store';
import { blobDelete, blobStore } from './blobs';
import { previewImportVoice } from './media';
import { previewCommunityLike, previewCommunityLikes, previewCommunityPlayed, previewCommunitySong, previewCommunitySongs } from './community';
import { decodeAudio, encodeWav } from '../sound';
import { previewInspectMelody, previewRewriteMelody, previewTransformMelody } from './melody';
import { assistantCancel, assistantDelete, assistantForget, assistantNew, assistantOpen, assistantProposal, assistantSend } from './assistant';

// 预览里“我的分享”只存在内存中，刷新后清空。
const communityItems: CommunityItem[] = [];

// 与 Go 服务同一份清单（internal/desktop/audited.json）：这些方法无论成败都留一条日志。
const auditedMethods = new Set<string>(audited);

// 模型目录与 Go 服务同源：桌面端由 state.get 带回，预览直接读同一份文件；
// 和 Go 的 catalog.Upcoming 一样，需要比推荐内核更新版本的模型暂不提供。
const catalog = catalogFile.models.filter(model => !('engineMinimum' in model) || versionAtLeast(engineFile.version, model.engineMinimum as string));

// 预览不监听端口：本机接口只记录开关与端口，用于演示设置页。
let localApi: LocalAPIStatus = { enabled: false, port: 8080, token: 'preview'.padEnd(64, '0'), running: false };
let mockPendingPath = '';
// 预览里重写旋律的次数，每次换出来的音不同。
let rewrites = 0;

// 开发预览的测试钩子：浏览器测试据此模拟生成或下载的进度变化（预览没有推理引擎），并读取最近一条消息附带的上下文；
// __previewFail 让某个方法的下一次调用按给定消息码失败，用来验证界面的错误处理。
declare global { interface Window { __previewFail?: (method: string, code?: MessageCode) => void } }
const forcedFailures = new Map<string, MessageCode>();
if (import.meta.env.DEV && typeof window !== 'undefined') {
  Object.assign(window, {
    __previewActivity: (slot: 'activity' | 'modelActivity', activity: Activity | null) => { preview()[slot] = activity; publish(); },
    __previewFail: (method: string, code: MessageCode = '@yovoice.error.unknown') => { forcedFailures.set(method, code); },
  });
}

// 关键操作与桌面端一样记入日志；日志页的查询、导出和界面事件在这里直接处理。
export async function previewCall<T>(method: string, data: unknown): Promise<T> {
  if (method === 'logs.query') return previewQueryLogs((data ?? {}) as LogFilter) as T;
  if (method === 'diag.client') {
    const { event, method: source, detail } = data as { event: string; method?: string; detail?: string };
    previewLog(`client.${event.slice(0, 40)}`, { method: source, detail: detail?.slice(0, 2000) });
    return true as T;
  }
  if (method === 'logs.export') {
    download(new Blob([previewExportLogs()], { type: 'application/x-ndjson' }), 'yovoice-preview-logs.jsonl');
  }
  if (!auditedMethods.has(method)) return dispatch<T>(method, data);
  const started = performance.now(), input = (data ?? {}) as { id?: unknown; kind?: unknown; model?: unknown };
  const fields = { id: input.id, kind: input.kind, model: input.model };
  try {
    const result = await dispatch<T>(method, data);
    previewLog(method, { elapsed_ms: Math.round(performance.now() - started), ...fields });
    return result;
  } catch (error) {
    previewLog(method, { elapsed_ms: Math.round(performance.now() - started), error: encodeError(error), ...fields });
    throw error;
  }
}

// 引用参考音频的角色与作品名称，与服务端 State.VoiceUsers 一致。
function voiceUsers(state: State, id: string): string[] {
  const uses = (s: SynthesisSettings) => s.voiceId === id || s.emotionVoiceId === id;
  // 与服务端一致：所有说话人都有独立设置时，作品级设置与演绎快照不可见，不阻止删除，删除时一并清理。
  const baseHidden = (d: Draft) => !!d.subtitles?.speakers.length && d.subtitles.speakers.every(s => s.settings);
  const draftUses = (d: Draft) => (!baseHidden(d) && (uses(d) || (d.performance && uses(d.performance.settings)))) || d.subtitles?.speakers.some(s => s.settings && uses(s.settings)) || d.subtitles?.cues.some(c => c.performance && uses(c.performance.settings));
  return [...state.characters.filter(c => uses(c.settings) || c.performances?.some(p => uses(p.settings)) || (c.preview && uses(c.preview.settings))).map(c => c.name), ...state.drafts.filter(draftUses).map(d => d.title)];
}

// 资源列表：预览没有真实文件大小，按 24 kHz 16 位单声道 WAV 由时长估算；预览不生成图片。
function previewAssets(state: State): Asset[] {
  const drafts = new Map(state.drafts.map(d => [d.id, d]));
  const bytes = (seconds: number) => Math.round(seconds * 48000) + 44;
  const clipUsers = (id: string) => state.drafts.filter(d => d.timeline?.tracks.some(t => t.clips.some(c => c.generationId === id))).map(d => d.title);
  const project = (id: string) => { const d = drafts.get(id); return { projectId: id, projectTitle: d?.title, projectKind: d && projectKind(d) }; };
  return [
    ...state.history.map((g): Asset => ({ kind: g.segment ? 'segment' : 'generation', id: g.id, name: g.segment?.speakerName ? `${g.segment.speakerName} · ${g.settings.text.trim()}` : g.title, media: 'outputs', fileName: g.fileName, createdAt: g.createdAt, duration: g.duration, bytes: bytes(g.duration), users: clipUsers(g.id), ...project(g.settings.id) })),
    ...state.voices.map((v): Asset => ({ kind: 'voice', id: v.id, name: v.name, media: 'voices', fileName: v.fileName, createdAt: '', duration: v.duration, bytes: bytes(v.duration), users: voiceUsers(state, v.id) })),
    ...state.drafts.flatMap(d => (d.timeline?.assets ?? []).map((m): Asset => ({ kind: 'material', id: m.id, name: m.name, media: 'outputs', fileName: m.fileName, createdAt: '', duration: m.duration, bytes: bytes(m.duration), users: [d.title], ...project(d.id) }))),
  ].sort((a, b) => b.createdAt.localeCompare(a.createdAt));
}

async function dispatch<T>(method: string, data: unknown): Promise<T> {
  const forced = forcedFailures.get(method);
  if (forced) { forcedFailures.delete(method); throw new CallError(forced); }
  if (method === 'assets.list') return previewAssets(preview()) as T;
  if (method === 'assets.image') throw new CallError('@yovoice.error.audioMissing');
  if (method === 'assets.delete') {
    // 与服务端一致：逐项删除，单项失败不影响其他项，失败项带消息码。
    const results: AssetResult[] = [];
    for (const item of (data as { items: { kind: AssetKind; id: string }[] }).items) {
      try {
        if (item.kind === 'material') throw new CallError('@yovoice.timeline.inUse');
        if (item.kind === 'image') throw new CallError('@yovoice.error.audioMissing');
        if (!['generation', 'segment', 'voice'].includes(item.kind)) throw new CallError('@yovoice.error.audioKindInvalid');
        await dispatch('media.delete', { kind: item.kind === 'voice' ? 'voices' : 'outputs', id: item.id });
        results.push({ kind: item.kind, id: item.id });
      } catch (e) {
        results.push({ kind: item.kind, id: item.id, error: e instanceof CallError ? e.code : '@yovoice.error.unknown', params: e instanceof CallError ? e.params : undefined });
      }
    }
    return results as T;
  }
  const state = preview();
  // 预览默认带上助手运行时；测试可用 yovoice-preview-no-ocho 模拟安装包缺失的情形。
  const assistant = { available: !localStorage.getItem('yovoice-preview-no-ocho') };
  if (method === 'logs.export') return true as T;
  // 预览没有本地服务日志；测试可用 yovoice-preview-crash 模拟上次异常退出。
  if (method === 'diagnostics.report') {
    const crashed = localStorage.getItem('yovoice-preview-crash');
    return { problems: [], issueUrl: 'https://github.com/leemysw/yovoice/issues/new', ...(crashed ? { crash: { time: crashed, kind: 'engine', family: 'soulx_singer' } } : {}) } as T;
  }
  // 预览不能运行本机程序：Codex 显示为未安装，登录需要桌面端。
  if (method === 'ai.codex.status') return {} as T;
  if (method === 'ai.codex.login') throw new CallError('@yovoice.error.previewDesktopOnly');
  if (method === 'state.get') return { state, catalog, catalogRevision: catalogFile.revision, engine: { version: '', minimum: '' }, desktop: false, assistant } as T;
  if (method === 'character.save') {
    const character = structuredClone(data as Character);
    if (!character.name.trim() || character.name.length > 120 || character.demoText.length > 2000) throw new CallError('@yovoice.error.characterInvalid');
    if ([character.settings.voiceId, character.settings.emotionVoiceId].some(id => id && !state.voices.some(v => v.id === id))) throw new CallError('@yovoice.error.voiceRequired');
    if ((character.performances?.length ?? 0) > 32 || character.performances?.some((p, i, all) => !/^[a-f0-9]{32}$/i.test(p.id) || !p.name.trim() || p.name.trim().length > 120 || all.some((v, j) => j !== i && (p.id === v.id || p.name.trim().toLowerCase() === v.name.trim().toLowerCase())))) throw new CallError('@yovoice.error.characterInvalid');
    character.performances = character.performances?.map(p => ({ ...p, name: p.name.trim(), settings: performanceSettings(character.settings, p) }));
    if (character.performances?.some(p => [p.settings.voiceId, p.settings.emotionVoiceId].some(id => id && !state.voices.some(v => v.id === id)))) throw new CallError('@yovoice.error.voiceRequired');
    const index = state.characters.findIndex(c => c.id === character.id);
    character.name = character.name.trim(); character.createdAt = index < 0 ? new Date().toISOString() : state.characters[index].createdAt;
    character.updatedAt = new Date().toISOString();
    if (index < 0) state.characters.push(character); else state.characters[index] = character;
    publish(); return character as T;
  }
  if (method === 'character.delete') { state.characters = state.characters.filter(c => c.id !== (data as { id: string }).id); publish(); return true as T; }
  if (method === 'character.discardPreview') return true as T;
  if (method === 'voice.update' || method === 'voice.fromGeneration') {
    const input = data as { id: string; name: string; referenceText: string; range?: [number, number] };
    if (!input.name.trim() || input.name.length > 100 || input.referenceText.length > 2000) throw new CallError('@yovoice.error.characterInvalid');
    if (method === 'voice.update') {
      const voice = state.voices.find(v => v.id === input.id);
      if (!voice) throw new CallError('@yovoice.error.audioMissing');
      voice.name = input.name.trim(); voice.referenceText = input.referenceText;
      publish(); return voice as T;
    }
    const generation = state.history.find(g => g.id === input.id);
    if (!generation) throw new CallError('@yovoice.error.audioMissing');
    const blob = await blobStore(generation.fileName);
    if (!blob) throw new CallError('@yovoice.error.audioBlobMissing');
    let audio = blob;
    if (input.range) {
      const buffer = await decodeAudio(await blob.arrayBuffer(), 24000);
      const [start, end] = input.range;
      if (input.range.length !== 2 || !Number.isFinite(start) || !Number.isFinite(end) || start < 0 || end > buffer.duration || end - start < 1 || end - start > 60) throw new CallError('@yovoice.error.audioDuration');
      audio = encodeWav(buffer, start, end);
    }
    const voice = await previewImportVoice(new File([audio], input.name.trim() + '.wav'));
    Object.assign(voice, { referenceText: input.referenceText, source: 'generation', sourceGenerationId: input.id });
    publish(); return voice as T;
  }
  if (method === 'draft.save') {
    const draft = structuredClone(data as Draft); const index = state.drafts.findIndex(d => d.id === draft.id);
    draft.createdAt = index < 0 ? new Date().toISOString() : state.drafts[index]?.createdAt;
    draft.updatedAt = state.drafts[index]?.updatedAt;
    if (index < 0 || JSON.stringify(draft) !== JSON.stringify(state.drafts[index])) draft.updatedAt = new Date().toISOString();
    if (index < 0) state.drafts.unshift(draft); else state.drafts[index] = draft;
    publish(); return true as T;
  }
  // 浏览器预览不解码音频，封面按版本编号推一条起伏。
  if (method === 'generation.gene') return '' as T;
  if (method === 'generation.lyricTimes') {
    const { id, times } = data as { id: string; times: number[] };
    const item = state.history.find(v => v.id === id);
    if (!item) throw new CallError('@yovoice.error.audioMissing');
    if (times.length > 2000 || times.some((t, i) => !(t >= 0) || t > item.duration + 1 || (i > 0 && t < times[i - 1]))) throw new CallError('@yovoice.error.requestInvalid');
    state.history = state.history.map(v => v.id === id ? { ...v, lyricTimes: times.length ? [...times] : undefined, lyricWords: undefined } : v);
    publish(); return true as T;
  }
  if (method === 'generation.lyricWords') {
    const { id, words } = data as { id: string; words: { word: string; start: number; end: number }[] };
    const item = state.history.find(v => v.id === id);
    if (!item) throw new CallError('@yovoice.error.audioMissing');
    if (!words.length || words.length > 20000 || words.some((w, i) => !w.word || [...w.word].length > 64 || !(w.start >= 0) || !(w.end >= w.start) || w.end > item.duration + 1 || (i > 0 && w.start < words[i - 1].start))) throw new CallError('@yovoice.error.requestInvalid');
    state.history = state.history.map(v => v.id === id ? { ...v, lyricWords: words.map(w => ({ ...w })), lyricTimes: undefined } : v);
    publish(); return true as T;
  }
  // 浏览器预览没有推理引擎：装了对齐模型时把歌词里的字均匀铺在歌曲中段，只用来演示界面；桌面端才真正分离人声并对齐。
  if (method === 'generation.alignLyrics') {
    const { id } = data as { id: string };
    const item = state.history.find(v => v.id === id);
    if (!item) throw new CallError('@yovoice.error.audioMissing');
    if (!state.models.some(m => m.id.startsWith('lyric-align-'))) throw new CallError('@yovoice.error.alignModelRequired');
    // 和桌面端一样只对齐要唱的字：段落标记和括号里的注释去掉。
    const letters = item.settings.instrumental ? [] : (item.settings.lyrics ?? '').replace(/[[(（【][^\])）】]*[\])）】]/g, ' ').match(/[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}]|[\p{L}\p{N}']+/gu) ?? [];
    if (!letters.length) throw new CallError('@yovoice.error.alignLyrics');
    const span = item.duration * .8 / letters.length;
    const lyricWords = letters.map((word, i) => ({ word, start: +(item.duration * .1 + i * span).toFixed(3), end: +(item.duration * .1 + (i + .8) * span).toFixed(3) }));
    state.history = state.history.map(v => v.id === id ? { ...v, lyricWords, lyricTimes: undefined } : v);
    publish(); return true as T;
  }
  // 浏览器预览没有推理引擎：装了识别模型时直接给出一段模拟文字，只用来演示填入参考文本；桌面端才真正识别。
  if (method === 'voice.recognize') {
    const voice = state.voices.find(v => v.id === (data as { id: string }).id);
    if (!voice) throw new CallError('@yovoice.error.audioMissing');
    if (!state.models.some(m => isRecognizer(m.id))) throw new CallError('@yovoice.error.recognizeModelRequired');
    const text = `${voice.name}：浏览器预览不运行识别模型，这是模拟的识别文字。`;
    state.transcript = { id: newId(), voiceId: voice.id, text, language: 'Chinese', createdAt: new Date().toISOString() };
    if (!voice.referenceText?.trim()) state.voices = state.voices.map(v => v.id === voice.id ? { ...v, referenceText: text } : v);
    publish(); return true as T;
  }
  // 浏览器预览没有推理引擎：语音版本的正文按字均匀铺满整段音频；转写给出一段固定的模拟文字，每字 0.3 秒。只用来演示字幕分行与导出。
  if (method === 'generation.alignText') {
    const item = state.history.find(v => v.id === (data as { id: string }).id);
    if (!item) throw new CallError('@yovoice.error.audioMissing');
    if (!state.models.some(m => m.id.startsWith('qwen3-asr-') || m.id.startsWith('confucius4-r2t2-') || m.id.startsWith('moss-transcribe-diarize-') || m.id.startsWith('lyric-align-'))) throw new CallError('@yovoice.error.recognizeModelRequired');
    const letters = ['music', 'sfx', 'score'].includes(item.settings.kind ?? '') ? [] : item.settings.text.replace(/\[[^[\]\n]{1,40}\]/g, '').match(/[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}]|[\p{L}\p{N}']+/gu) ?? [];
    if (!letters.length) throw new CallError('@yovoice.error.alignText');
    const span = item.duration / letters.length;
    const textWords = letters.map((word, i) => ({ word, start: +(i * span).toFixed(3), end: +((i + .8) * span).toFixed(3) }));
    state.history = state.history.map(v => v.id === item.id ? { ...v, textWords } : v);
    publish(); return true as T;
  }
  // 字幕分行与 SRT / WebVTT 由本地服务完成（Go 的 schema.WordCaptions 与 FormatCaptions）；预览只按标点粗略断句、简单排版，供界面演示与测试。
  if (method === 'generation.captions') {
    const item = state.history.find(v => v.id === (data as { id: string }).id);
    if (!item) throw new CallError('@yovoice.error.audioMissing');
    return previewCaptions(item.settings.text.replace(/\[[^[\]\n]{1,40}\]/g, ''), item.textWords ?? []) as T;
  }
  if (method === 'captions.format') {
    const { captions, format, speaker } = data as { captions: { start: number; end: number; text: string; speaker?: string }[]; format: string; speaker?: boolean };
    const clock = (seconds: number, separator: string) => { const ms = Math.max(0, Math.round(seconds * 1000)); return [ms / 3600000, ms / 60000 % 60, ms / 1000 % 60].map(v => String(Math.floor(v)).padStart(2, '0')).join(':') + separator + String(ms % 1000).padStart(3, '0'); };
    const text = (c: { text: string }) => c.text.replace(/\r\n?/g, '\n').replace(/\n\s*\n+/g, '\n');
    if (format === 'srt') return captions.map((c, i) => `${i + 1}\n${clock(c.start, ',')} --> ${clock(c.end, ',')}\n${speaker && c.speaker ? `${c.speaker}: ` : ''}${text(c)}\n`).join('\n') as T;
    if (format === 'vtt') return ['WEBVTT\n', ...captions.map(c => `${clock(c.start, '.')} --> ${clock(c.end, '.')}\n${speaker && c.speaker ? `<v ${c.speaker}>` : ''}${text(c)}\n`)].join('\n') as T;
    throw new CallError('@yovoice.error.requestInvalid');
  }
  // 转写记录与桌面端一样长期保存：记录在状态里，字幕文件存进 IndexedDB；预览不上传音频，没有原音频可试听。
  if (method === 'speech.transcribe') {
    if (!state.models.some(m => isRecognizer(m.id))) throw new CallError('@yovoice.error.recognizeModelRequired');
    const name = String((data as { name?: string }).name ?? '').replace(/^.*[\\/]/, '').replace(/\.[^.]+$/, '').slice(0, 100);
    const text = '浏览器预览不运行识别模型。这是模拟的转写文字，用来演示字幕分行和导出！';
    const words = (text.match(/\p{Script=Han}/gu) ?? []).map((word, i) => ({ word, start: +(i * .3).toFixed(3), end: +(i * .3 + .25).toFixed(3) }));
    const id = newId();
    const content: TranscriptContent = { text, words, captions: null };
    // 选用（或只装了）区分说话人的模型时，第一句算 S01 说的，其余算 S02，演示字幕行上的说话人和带说话人导出。
    const chosen = state.models.find(m => m.id === state.preferences.recognizeModel && isRecognizer(m.id)) ?? state.models.find(m => isRecognizer(m.id) && !m.id.startsWith('moss-transcribe-diarize-')) ?? state.models.find(m => isRecognizer(m.id));
    if (chosen?.id.startsWith('moss-transcribe-diarize-')) content.speakers = [{ speaker: 'S01', start: 0, end: words[11].end }, { speaker: 'S02', start: words[12].start, end: words.at(-1)!.end }];
    await blobStore(id + '.json', new Blob([JSON.stringify(content)], { type: 'application/json' }));
    state.transcripts = [{ id, ...(name ? { name } : {}), language: 'Chinese', duration: +(words.length * .3).toFixed(3), fileName: id + '.json', excerpt: text.slice(0, 80), createdAt: new Date().toISOString() }, ...(state.transcripts ?? [])];
    publish(); return true as T;
  }
  if (method === 'transcript.dismiss') {
    if (state.transcript?.id === (data as { id: string }).id) { delete state.transcript; publish(); }
    return true as T;
  }
  if (method.startsWith('transcript.')) {
    const { id, name, captions } = data as { id: string; name?: string; captions?: TranscriptCaption[] };
    const record = state.transcripts?.find(item => item.id === id);
    if (!record) throw new CallError('@yovoice.error.transcriptMissing');
    const read = async () => {
      const blob = await blobStore(record.fileName);
      if (!blob) throw new CallError('@yovoice.error.transcriptMissing');
      return JSON.parse(await blob.text()) as TranscriptContent;
    };
    if (method === 'transcript.read') { const content = await read(); return { ...content, captions: content.captions ?? previewCaptions(content.text, content.words, content.speakers) } as T; }
    if (method === 'transcript.save') {
      const list = captions ?? [];
      if (list.some((c, i) => c.start < 0 || c.end < c.start || c.end > record.duration + 1 || (i > 0 && c.start < list[i - 1].start))) throw new CallError('@yovoice.error.requestInvalid');
      await blobStore(record.fileName, new Blob([JSON.stringify({ ...await read(), captions: list })], { type: 'application/json' }));
      state.transcripts = state.transcripts!.map(item => item.id === id ? { ...item, excerpt: list.map(c => c.text.trim()).join('').slice(0, 80), updatedAt: new Date().toISOString() } : item);
      publish(); return true as T;
    }
    if (method === 'transcript.rename') {
      if (!name?.trim() || name.trim().length > 120) throw new CallError('@yovoice.error.nameLength');
      state.transcripts = state.transcripts!.map(item => item.id === id ? { ...item, name: name.trim() } : item);
      publish(); return true as T;
    }
    if (method === 'transcript.delete') {
      await blobDelete(record.fileName);
      state.transcripts = state.transcripts!.filter(item => item.id !== id);
      publish(); return true as T;
    }
  }
  // 参考片段挑选与音频体检在桌面端测量；预览后端不分析音频，挑选固定取开头 10 秒，体检返回已有结果。
  if (method === 'voice.suggest') {
    const voice = state.voices.find(v => v.id === (data as { id: string }).id);
    if (!voice) throw new CallError('@yovoice.error.audioMissing');
    return { start: 0, end: Math.min(voice.duration, 10) } as T;
  }
  if (method === 'generation.deleteStems') {
    // 与服务端一致：任一分轨在时间线上时整体拒绝，否则一并删掉。
    const ids = state.history.filter(item => item.stemOf === (data as { id: string }).id).map(item => item.id);
    if (state.drafts.some(d => d.timeline?.tracks.some(t => t.clips.some(c => !!c.generationId && ids.includes(c.generationId))))) throw new CallError('@yovoice.timeline.inUse');
    for (const id of ids) await dispatch('media.delete', { kind: 'outputs', id });
    return true as T;
  }
  if (method === 'media.rename' || method === 'media.delete') {
    const { kind, id, name } = data as { kind: string; id: string; name: string };
    if (!['voices', 'outputs'].includes(kind)) throw new CallError('@yovoice.error.audioKindInvalid');
    if (method === 'media.rename') {
      if (!name?.trim() || name.trim().length > 120) throw new CallError('@yovoice.error.nameLength');
      if (kind === 'voices') state.voices = state.voices.map(v => v.id === id ? { ...v, name: name.trim() } : v);
      else state.history = state.history.map(v => v.id === id ? { ...v, title: name.trim() } : v);
    } else {
      const item = kind === 'voices' ? state.voices.find(v => v.id === id) : state.history.find(v => v.id === id);
      if (kind === 'outputs' && state.drafts.some(d => d.timeline?.tracks.some(t => t.clips.some(c => c.generationId === id)))) throw new CallError('@yovoice.timeline.inUse');
      if (kind === 'voices') {
        const names = voiceUsers(state, id);
        if (names.length) throw new CallError('@yovoice.error.voiceReferenced', { names: names.join(', ') });
        state.voices = state.voices.filter(v => v.id !== id);
        const clear = <T extends SynthesisSettings>(s: T): T => ({ ...s, voiceId: s.voiceId === id ? null : s.voiceId, emotionVoiceId: s.emotionVoiceId === id ? null : s.emotionVoiceId });
        state.drafts = state.drafts.map(d => ({ ...clear(d), performance: d.performance && { ...d.performance, settings: clear(d.performance.settings) } }));
        state.history = state.history.map(g => ({ ...g, settings: { ...g.settings, voiceId: g.settings.voiceId === id ? null : g.settings.voiceId, emotionVoiceId: g.settings.emotionVoiceId === id ? null : g.settings.emotionVoiceId } }));
      } else {
        // 与服务端一致：同时清掉时间轴的已采纳标记和由它保存出的声音的来源。
        state.history = state.history.filter(v => v.id !== id);
        state.drafts = state.drafts.map(d => d.timeline?.acceptedGenerations?.includes(id) ? { ...d, timeline: { ...d.timeline, acceptedGenerations: d.timeline.acceptedGenerations.filter(g => g !== id) } } : d);
        state.voices = state.voices.map(v => v.sourceGenerationId === id ? { ...v, sourceGenerationId: undefined } : v);
      }
      if (item && ![...state.voices, ...state.history].some(v => v.fileName === item.fileName)) await blobDelete(item.fileName);
    }
    publish(); return true as T;
  }
  if (method === 'draft.delete') {
    const id = (data as { id: string }).id;
    if (state.activity?.status === 'running' && state.activity.projectId === id) throw new CallError('@yovoice.error.busy');
    const otherDrafts = state.drafts.filter(d => d.id !== id);
    const referencedGenIds = new Set<string>();
    const referencedAssetIds = new Set<string>();
    for (const d of otherDrafts) {
      for (const track of d.timeline?.tracks ?? []) {
        for (const clip of track.clips) {
          if (clip.generationId) referencedGenIds.add(clip.generationId);
          if (clip.assetId) referencedAssetIds.add(clip.assetId);
        }
      }
    }
    const targetDraft = state.drafts.find(d => d.id === id);
    for (const asset of targetDraft?.timeline?.assets ?? []) {
      if (!referencedAssetIds.has(asset.id)) {
        await blobDelete(asset.fileName);
      }
    }
    const removedGens = state.history.filter(g => g.settings.id === id && !referencedGenIds.has(g.id));
    for (const gen of removedGens) {
      if (![...state.voices, ...state.history.filter(g => !removedGens.includes(g))].some(v => v.fileName === gen.fileName)) {
        await blobDelete(gen.fileName);
      }
    }
    state.history = state.history.filter(g => !removedGens.includes(g));
    state.drafts = otherDrafts;
    publish();
    return true as T;
  }
  if (method === 'storage.info') {
    return {
      root: mockPendingPath || '/Users/preview/.yovoice',
      modelsBytes: 1024 * 1024 * 350,
      outputsBytes: 1024 * 1024 * 15,
      voicesBytes: 1024 * 1024 * 5,
      downloadsBytes: 1024 * 1024 * 80,
      totalBytes: 1024 * 1024 * 450,
      pendingPath: mockPendingPath || undefined,
    } as T;
  }
  if (method === 'storage.directory') {
    mockPendingPath = '/Volumes/Data/yovoice-data';
    return true as T;
  }
  if (method === 'storage.directory.open') return true as T;
  if (method === 'storage.cleanup') {
    return { cleanedCount: 0, freedBytes: 0 } as T;
  }
  if (method === 'localApi.get' || method === 'localApi.save' || method === 'localApi.resetToken') {
    if (method === 'localApi.save') {
      const { enabled, port } = data as { enabled: boolean; port: number };
      if (!Number.isInteger(port) || port < 1024 || port > 65535) throw new CallError('@yovoice.error.localApiPort');
      localApi = { ...localApi, enabled, port };
    }
    if (method === 'localApi.resetToken') localApi = { ...localApi, token: newId().repeat(2) };
    localApi = { ...localApi, running: localApi.enabled, url: localApi.enabled ? `http://127.0.0.1:${localApi.port}` : undefined };
    return structuredClone(localApi) as T;
  }
  if (method === 'preferences.save') { state.preferences = data as Preferences; publish(); return true as T; }
  if (method === 'voice.record') {
    const recording = data as { base64: string; name: string };
    const bytes = Uint8Array.from(atob(recording.base64), c => c.charCodeAt(0));
    return await previewImportVoice(new File([bytes], `${recording.name}.wav`, { type: 'audio/wav' })) as T;
  }
  // AI 服务配置可在预览中编辑（不保存密钥），实际调用模型只在桌面端进行。
  if (method === 'ai.provider.save') {
    const input = data as AIProvider & { key?: string | null };
    const preset = aiPresets.find(p => p.key === input.preset);
    if (!preset) throw new CallError('@yovoice.error.aiProviderInvalid');
    const editable = preset.endpoint !== 'fixed';
    const next: AIProvider = { id: input.id || newId(), preset: preset.key, name: input.name?.trim() || preset.name, format: preset.endpoint === 'custom' ? input.format : preset.format, baseURL: editable ? input.baseURL.trim() : preset.baseURL, modelsPath: preset.endpoint === 'custom' ? input.modelsPath : preset.modelsPath, model: input.model?.trim() ?? '' };
    // ChatGPT 订阅经本机 Codex CLI，没有服务地址。
    if (next.format !== 'codex_cli' && !/^https?:\/\/[^/]+/.test(next.baseURL)) throw new CallError('@yovoice.error.aiProviderInvalid');
    const providers = state.aiProviders ?? [];
    const old = providers.find(p => p.id === next.id);
    next.keyMask = input.key == null ? old?.keyMask : input.key.trim() ? '••••••••' : undefined;
    next.models = old?.models;
    state.aiProviders = old ? providers.map(p => p.id === next.id ? next : p) : [...providers, next];
    state.aiProviderID ||= next.id;
    publish(); return next as T;
  }
  if (method === 'ai.provider.delete' || method === 'ai.provider.use') {
    const id = (data as { id: string }).id;
    if (method === 'ai.provider.delete') {
      state.aiProviders = (state.aiProviders ?? []).filter(p => p.id !== id);
      if (state.aiProviderID === id) state.aiProviderID = state.aiProviders[0]?.id ?? '';
    } else {
      // 写作栏切换模型时同时改服务的当前模型。
      const model = (data as { model?: string }).model?.trim();
      state.aiProviderID = id;
      if (model) state.aiProviders = (state.aiProviders ?? []).map(p => p.id === id ? { ...p, model } : p);
    }
    publish(); return true as T;
  }
  // 预览模拟 OrcaRouter 一键授权：不打开外部页面，稍后直接添加使用免费模型的服务并设为当前服务。
  if (method === 'ai.connect') {
    setTimeout(() => {
      const providers = state.aiProviders ?? [];
      const old = providers.find(p => p.preset === 'orcarouter');
      const next: AIProvider = { id: old?.id ?? newId(), preset: 'orcarouter', name: old?.name ?? 'OrcaRouter', format: 'chat_completions', baseURL: 'https://api.orcarouter.ai/v1', modelsPath: '/models', model: old?.model || 'orcarouter/free', models: old?.models, keyMask: '••••••••' };
      state.aiProviders = old ? providers.map(p => p.id === next.id ? next : p) : [...providers, next];
      state.aiProviderID = next.id; publish();
    }, 300);
    return { url: '' } as T;
  }
  // 旋律谱的完整校验在 Go 中；预览只读出谱头与人声旋律，便于查看导入的谱。
  if (method === 'melody.inspect') return previewInspectMelody((data as { abc: string }).abc) as T;
  // 试听要用音色库渲染，只在桌面里做；预览只检查是否装了音色库。
  // 逐轨渲染要用音色库合成，预览后端只给出与桌面端相同的提示。
  if (method === 'score.renderTracks') throw new CallError(state.models.some(m => m.id.endsWith('-sf2')) ? '@yovoice.error.previewDesktopOnly' : '@yovoice.error.melodySoundFontRequired');
  if (method === 'melody.listen') throw new CallError(state.models.some(m => m.id.endsWith('-sf2')) ? '@yovoice.error.previewDesktopOnly' : '@yovoice.error.melodySoundFontRequired');
  if (method === 'melody.transform') {
    const { abc, op, tempo } = data as { abc: string; op: string; tempo: number };
    return previewTransformMelody(abc, op, tempo) as T;
  }
  // 预览没有 YuE2：重写选中的小节用换音级代替，演示选段、写几版、来回比较的过程。
  if (method === 'melody.rewrite') {
    const { draft, from, to } = data as { draft: Draft; from: number; to: number };
    if (state.activity?.status === 'running') throw new CallError('@yovoice.error.busy');
    if (!state.models.some(model => model.id === draft.modelId)) throw new CallError('@yovoice.error.modelRequired');
    const activity: Activity = { kind: 'generate', task: 'melody', code: '@yovoice.activity.rewriteMelody', params: { from, to }, status: 'running', received: 0, total: to - from + 1, modelId: draft.modelId, projectId: draft.id, startedAt: new Date().toISOString(), errorCode: null, errorParams: null };
    state.activity = activity; publish();
    setTimeout(() => {
      if (state.activity !== activity) return;
      rewrites++;
      state.melody = { id: newId(), projectId: draft.id, source: 'passage', from, to, abc: previewRewriteMelody(draft.abc ?? '', from, to, rewrites % 6 + 1), createdAt: new Date().toISOString() };
      state.activity = { ...activity, status: 'completed', code: '@yovoice.activity.completed' }; publish();
    }, 900);
    return true as T;
  }
  if (method === 'melody.dismiss') {
    if (state.melody?.id === (data as { id: string }).id) { delete state.melody; publish(); }
    return true as T;
  }
  // 预览模拟 AI 后台任务的生命周期：开始后短暂运行，再以“仅桌面可用”结束，便于检查界面闭环。
  if (method === 'ai.cast') {
    const input = { projectId: '', brief: (data as { title: string }).title };
    const provider = state.aiProviders?.find(p => p.id === state.aiProviderID);
    if (!provider?.model) throw new CallError('@yovoice.error.aiNotConfigured');
    if (state.aiTask?.status === 'running') throw new CallError('@yovoice.error.busy');
    const task: AITask = { id: newId(), kind: 'cast', projectId: input.projectId, brief: input.brief, status: 'running', stage: 'writing', provider: provider.name, model: provider.model, startedAt: new Date().toISOString() };
    state.aiTask = task; publish();
    setTimeout(() => {
      if (state.aiTask?.id !== task.id || state.aiTask.status !== 'running') return;
      state.aiTask = { ...state.aiTask, status: 'failed', finishedAt: new Date().toISOString(), errorCode: '@yovoice.error.previewDesktopOnly' }; publish();
    }, 1500);
    return task as T;
  }
  // 社区：预览里登录立即成功，分享走完三个阶段后记为待审核，方便查看整个流程的界面。
  if (method === 'community.login') {
    const login = { code: 'ABCD-EFGH', url: 'https://app.leemysw.com/device?code=ABCD-EFGH', expiresAt: new Date(Date.now() + 600_000).toISOString() };
    state.community = { ...state.community, login }; publish();
    setTimeout(() => { if (state.community?.login?.code === login.code) { state.community = { ...state.community, login: undefined, account: { nickname: 'Preview', email: 'preview@example.com' } }; publish(); } }, 2500);
    return login as T;
  }
  if (method === 'community.login.cancel') { state.community = { ...state.community, login: undefined }; publish(); return true as T; }
  if (method === 'community.logout') { state.community = { ...state.community, login: undefined, account: undefined }; publish(); return true as T; }
  if (method === 'community.share') {
    const input = data as { generationId: string; title: string };
    if (!state.community?.account) throw new CallError('@yovoice.community.loginRequired');
    if (state.community.share?.status === 'running') throw new CallError('@yovoice.error.busy');
    const share = { id: newId(), generationId: input.generationId, status: 'running' as const, stage: 'packing' as const, received: 0, total: 0 };
    state.community = { ...state.community, share }; publish();
    const total = 8_000_000;
    const step = (patch: object, delay: number) => setTimeout(() => {
      if (state.community?.share?.id !== share.id || state.community.share.status !== 'running') return;
      state.community = { ...state.community, share: { ...state.community.share, ...patch } }; publish();
    }, delay);
    step({ stage: 'uploading', total }, 600); step({ received: total / 2 }, 1200); step({ received: total, stage: 'submitting' }, 1800);
    setTimeout(() => { if (state.community?.share?.id === share.id && state.community.share.status === 'running') communityItems.unshift({ id: newId(), kind: 'song', status: 'pending', title: input.title, likeCount: 0, useCount: 0, createdAt: new Date().toISOString() }); }, 2300);
    step({ status: 'completed' }, 2400);
    return share as T;
  }
  if (method === 'community.share.close') {
    const share = state.community?.share;
    if (share) { state.community = { ...state.community, share: share.status === 'running' ? { ...share, status: 'cancelled' } : undefined }; publish(); }
    return true as T;
  }
  if (method === 'community.mine') return [...communityItems] as T;
  if (method === 'community.songs') return previewCommunitySongs(data as Parameters<typeof previewCommunitySongs>[0]) as T;
  if (method === 'community.song') return previewCommunitySong((data as { id: string }).id) as T;
  if (method === 'community.like' || method === 'community.unlike') return previewCommunityLike((data as { id: string }).id, method === 'community.like') as T;
  if (method === 'community.likes') return previewCommunityLikes() as T;
  if (method === 'community.played') return previewCommunityPlayed((data as { id: string }).id) as T;
  if (method === 'community.delete') { const index = communityItems.findIndex(item => item.id === (data as { id: string }).id); if (index >= 0) communityItems.splice(index, 1); return true as T; }
  // 预览没有真正运行的任务：取消只把进行中的活动标成已取消，演示停止按钮。
  if (method === 'operation.cancel') {
    if (state.activity?.status === 'running') { state.activity = { ...state.activity, status: 'cancelled' }; publish(); }
    return true as T;
  }
  if (method === 'ai.cancel') {
    if (state.aiTask?.status === 'running') { state.aiTask = { ...state.aiTask, status: 'cancelled', finishedAt: new Date().toISOString() }; publish(); }
    return true as T;
  }
  if (method === 'ai.dismiss') {
    if (state.aiTask?.id === (data as { id: string }).id && state.aiTask.status !== 'running') { delete state.aiTask; publish(); }
    return true as T;
  }
  // 助手对话、会话与提案的模拟在 assistant.ts；一轮结束后排队的下一条消息经 previewCall 重新进入分发，与真实后端的路径一致。
  if (method === 'assistant.send') return assistantSend(state, data, assistant.available, next => { void previewCall('assistant.send', next); }) as T;
  if (method === 'assistant.cancel') return assistantCancel(state) as T;
  if (method === 'assistant.new') return assistantNew(state) as T;
  if (method === 'assistant.open') return assistantOpen(state, data) as T;
  if (method === 'assistant.proposal') return assistantProposal(state, data) as T;
  if (method === 'assistant.forget') return assistantForget(state, data) as T;
  if (method === 'assistant.delete') return assistantDelete(state, data) as T;
  // 分轨、转为 MIDI 与导入 LoRA 需要本地模型和文件选择框，预览里只给出空列表。
  if (method === 'adapter.list') return [] as T;
  if (method === 'adapter.downloadPack') {
    // 别的下载在进行时和桌面版一样排队，演示排队状态。
    const { id } = data as { id: string };
    if (state.modelActivity?.kind === 'download' && state.modelActivity.status === 'running' && !state.queuedPacks?.includes(id)) {
      state.queuedPacks = [...state.queuedPacks ?? [], id];
      publish();
    }
    return true as T;
  }
  if (method === 'adapter.unqueuePack') {
    const { id } = data as { id: string };
    state.queuedPacks = state.queuedPacks?.filter(queued => queued !== id);
    publish();
    return true as T;
  }
  // 预览没有转写模型：装了 MuScriptor 时用一段固定的两轨编曲代替结果，演示转写设置与“节拍与小节”面板；
  // 当作演奏有快慢的录音，面板里能看到“跟着演奏 / 一个速度”。
  if (method === 'generation.transcribeMidi') {
    const { id, options } = data as { id: string; options?: MidiOptions };
    const source = state.history.find(item => item.id === id);
    if (!source) throw new CallError('@yovoice.error.audioMissing');
    if (!state.models.some(model => isMidiModel(model.id))) throw new CallError('@yovoice.error.midiModelRequired');
    const draft: Draft = { ...createDraft(false, state.preferences.uiLocale), kind: 'score', modelId: 'musescore-general-sf2', title: `${source.title} MIDI`,
      score: previewTranscribed(1, 4), transcription: { sourceId: id, fileName: `${newId()}.transcribed.mid`, steady: false, grid: previewGrid(options?.timing?.quantize), timing: options?.timing ?? {} } };
    state.drafts = [draft, ...state.drafts];
    state.midiImport = { id: newId(), projectId: draft.id, sourceId: id };
    publish();
    return true as T;
  }
  // 换速度、拍号、小节线都在同一段固定结果上重排：速度按倍数或给定值，拍号决定每小节几拍；去掉开头空小节时假定去掉了两秒。
  if (method === 'score.retime') {
    const { projectId, timing } = data as { projectId: string; timing: ScoreTiming };
    const draft = state.drafts.find(d => d.id === projectId);
    if (!draft?.transcription) throw new CallError('@yovoice.error.midiSourceMissing');
    const tempo = timing.tempo || 100 * (timing.scale || 1);
    const score = previewTranscribed(tempo / 100, timing.meter || 4);
    return { score: { ...score, tempo, sections: undefined }, steady: false, grid: previewGrid(timing.quantize), offset: timing.trimLeading ? 2 : 0 } as T;
  }
  // 预览不做推理：换音色和改词换唱把原版本（或示例时长）复制成一个新版本，演示入口、标签和归属。
  if (method === 'generation.convertVoice' || method === 'generation.relyric') {
    const { id, projectId, voiceId, name, lyrics } = data as { id: string; projectId: string; voiceId: string; name: string; lyrics?: string };
    const source = state.history.find(item => item.id === id);
    const settings = source?.settings ?? state.drafts.find(draft => draft.id === projectId);
    if (!settings) throw new CallError('@yovoice.error.audioMissing');
    state.history = [{ id: newId(), title: source?.title ?? name.replace(/\.[^.]+$/, ''), fileName: source?.fileName ?? `${newId()}.wav`, createdAt: new Date().toISOString(), duration: source?.duration ?? 10,
      settings: { ...settings, voiceId, ...(source ? {} : { text: '' }), ...(lyrics === undefined ? {} : { lyrics }) }, adapted: lyrics === undefined ? 'voice' : 'lyrics', adaptedModel: lyrics === undefined ? 'cosyvoice3-0.5b-q8' : 'yingmusic-singer-plus-q8', ...(source ? { adaptedFrom: source.id } : {}) }, ...state.history];
    publish();
    return true as T;
  }
  if (method === 'midi.dismiss') { delete state.midiImport; publish(); return true as T; }
  if (method === 'model.cancel') {
    const { id } = data as { id: string };
    if (state.modelDownloads) delete state.modelDownloads[id];
    if (state.modelActivity?.modelId === id) state.modelActivity = null;
    publish();
    return true as T;
  }
  if (method === 'model.pause') {
    const { id } = data as { id: string };
    if (state.modelDownloads?.[id]) state.modelDownloads[id].status = 'paused';
    if (state.modelActivity?.modelId === id) state.modelActivity = null;
    publish();
    return true as T;
  }
  if (method === 'model.download') {
    // 预览只模拟更新或换版本：记下所选版本的主文件摘要，换到旧版本时不再提示更新。
    const { id, version } = data as { id: string; version?: string };
    const installed = state.models.find(model => model.id === id);
    const definition = catalog.find(model => model.id === id) as (Parameters<typeof modelMainFile>[0] & { size: number }) | undefined;
    // 别的模型正在下载时，和桌面版一样把新请求加入队列，演示排队状态。
    const active = state.modelActivity?.kind === 'download' && state.modelActivity.status === 'running' ? state.modelActivity.modelId : null;
    if (definition && active && active !== id) {
      const job = state.modelDownloads?.[id];
      state.modelDownloads = { ...state.modelDownloads, [id]: { version: job?.version ?? modelMainFile(definition).sha256, received: job?.received ?? 0, total: job?.total ?? definition.size, status: 'queued' } };
      publish();
      return true as T;
    }
    if (!installed || !definition) throw new CallError('@yovoice.error.previewDesktopOnly');
    if (!installed.managed) throw new CallError('@yovoice.error.localModelProtected');
    const latest = modelMainFile(definition).sha256;
    installed.sha256 = state.modelDownloads?.[id]?.version || version || latest;
    if (state.modelDownloads) delete state.modelDownloads[id];
    installed.pinned = installed.sha256 !== latest || undefined;
    publish();
    return true as T;
  }
  throw new CallError('@yovoice.error.previewDesktopOnly');
}

// 预览的粗略断句：逐字时间按原文顺序取字，在句末标点处换行，分句标点前已有 8 个字以上时也换行；行尾保留问号和感叹号。
// 有说话人时每行标上与它重叠最多的那句的说话人，与后端 schema.TurnSpeaker 一致。
function previewCaptions(text: string, words: { word: string; start: number; end: number }[], speakers: TranscriptTurn[] = []): TranscriptCaption[] {
  const lines: TranscriptCaption[] = [];
  let line = '', first = 0, w = 0;
  const flush = (last: number) => { if (line.trim() && words[first]) lines.push({ start: words[first].start, end: Math.max(words[last].end, words[first].start + .2), text: line.trim() }); line = ''; first = last + 1; };
  for (const char of text) {
    if (w < words.length && words[w].word.startsWith(char)) { line += char; w++; continue; }
    if (/[。.；;\n]/.test(char)) flush(w - 1);
    else if (/[！？!?]/.test(char)) { line += char; flush(w - 1); }
    else if (/[，,、：:]/.test(char) && line.length >= 8) flush(w - 1);
    else if (line) line += char;
  }
  flush(words.length - 1);
  for (let i = 0; i + 1 < lines.length; i++) lines[i].end = Math.min(lines[i].end, lines[i + 1].start);
  return lines.map(line => {
    let speaker = '', best = 0;
    for (const t of speakers) { const overlap = Math.min(line.end, t.end) - Math.max(line.start, t.start); if (overlap > best) { speaker = t.speaker; best = overlap; } }
    return speaker ? { ...line, speaker } : line;
  });
}

// 预览里的“转写结果”：100 BPM 的钢琴与贝斯各八小节，scale 换算速度、meter 决定每小节拍数。
// 自动对齐时预览总是挑中十六分。
const previewGrid = (quantize?: number) => quantize === -1 ? 4 : quantize || undefined;

function previewTranscribed(scale: number, meter: number): Score {
  const beats = 32, tracks = [{ id: 'piano', name: 'Piano', program: 0, pitch: 64, step: 1 }, { id: 'bass', name: 'Bass', program: 33, pitch: 40, step: 2 }];
  return {
    tempo: Math.round(100 * scale), timeSignature: [meter, 4], key: 'C',
    tracks: tracks.map(track => ({ id: track.id, name: track.name, program: track.program, notes: Array.from({ length: beats / track.step }, (_, i) => {
      const beat = i * track.step;
      return { bar: Math.floor(beat / meter) + 1, beat: beat % meter + 1, pitch: track.pitch + (i % 3) * 2, length: track.step, velocity: 90 };
    }) })),
  };
}
