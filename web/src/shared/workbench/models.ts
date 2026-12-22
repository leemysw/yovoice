// 模型包的判断：按模型 id 识别家族与用途、设置页分组、新作品的默认模型，以及是否需要参考音色。
import type { Draft, Generation, ModelFile, ModelPackage, ModelVersion, State, Voice } from './types';

export const modelMainFile = (model: ModelPackage): ModelFile => model.files?.find(file => file.path === model.remotePath) ?? { path: model.remotePath, size: model.size, sha256: model.sha256 };
export const modelUpdateAvailable = (state: Pick<State, 'models' | 'modelDownloads' | 'modelActivity'>, model: ModelPackage) => {
  const installed = state.models.find(item => item.id === model.id);
  return !(state.modelActivity?.kind === 'download' && state.modelActivity.modelId === model.id && state.modelActivity.status !== 'completed')
    && !state.modelDownloads?.[model.id] && installed?.managed && !installed.converted && installed.sha256 && !installed.pinned && installed.sha256 !== modelMainFile(model).sha256 ? installed : undefined;
};
/** 旧版本的主文件摘要，用来和已安装模型记录的 sha256 比对、作为 model.download 的 version。 */
export const modelVersionDigest = (model: ModelPackage, version: ModelVersion) => version.files?.find(file => file.path === model.remotePath)?.sha256 ?? version.sha256 ?? '';

export const isKokoroModel = (id: string) => id.startsWith('kokoro-');
/** Stable Audio 3 用英文描述生成纯音乐或音效，不唱歌词；可在作品已有的版本上改编或局部重绘。 */
export const isStableAudio = (id: string) => id.startsWith('stable-audio-');
/** MiniMax-Music3 只能演唱，必须有歌词；ACE Music 歌词留空即纯音乐；MOSS-SoundEffect 只生成音效。 */
export const isMinimaxMusic = (id: string) => id.startsWith('minimax-music3-');
export const isAceMusic = (id: string) => id.startsWith('ace-music-');
export const isMossSfx = (id: string) => id.startsWith('moss-soundeffect-');
/** 这三个模型的设置都来自共享的生成选项（时长、步数、引导强度等），返回选项所属的模型族。 */
export const flowMusicFamily = (id: string) => isMinimaxMusic(id) ? 'minimax_music3' as const : isAceMusic(id) ? 'ace_music' as const : isMossSfx(id) ? 'moss_soundeffect' as const : undefined;
// 音乐模型只用于音乐作品，不出现在配音和角色的模型列表里。
export const isMusicModel = (id: string) => id.startsWith('ace-step-') || id.startsWith('yue2-') || isStableAudio(id) || !!flowMusicFamily(id);
/** YuE2 由歌词或旋律谱决定长度，没有时长设置。 */
export const isYuE = (id: string) => id.startsWith('yue2-');
/** YuE2 RS-FTW 的层结构与 YuE2-3B 不同，不能加载为 3B 训练的风格包与 LoRA。 */
export const isYuERSFTW = (id: string) => id.startsWith('yue2-rs-ftw-');
/** 风格描述上限：YuE2 接受成段的编配描述（乐器怎样进入、段落怎样起落），其余音乐模型保持 512 字。与后端 schema.MusicStyleLimit 一致。 */
export const musicStyleLimit = (id: string) => isYuE(id) ? 2000 : 512;
// 设置 › 模型按用途分子页：语音、音乐（歌曲生成、扒谱、歌词对齐、分轨）、编曲音色库和语音识别。
const musicFamilies = new Set(['ace_step', 'ace_music', 'yue2', 'minimax_music3', 'stable_audio', 'moss_soundeffect', 'sheetsage2', 'lyric_align', 'htdemucs_6stems', 'bs_roformer', 'muscriptor', 'beat_this', 'yingmusic_singer_plus']);
/** 语音识别模型家族，与后端 catalog.IsRecognizer 一致。 */
export const recognizerFamilies = new Set(['qwen3_asr', 'parakeet_tdt', 'confucius4_r2t2', 'moss_transcribe_diarize']);
// default-models 是“默认模型”子页：只放各件事默认用哪个模型的选择，不列模型。
// lora-models 是 YuE2 的风格包与导入的 LoRA，不对应模型目录里的族。
export type ModelKind = 'default-models' | 'voice-models' | 'music-models' | 'soundfonts' | 'lora-models' | 'asr-models';
export const modelTab = (family: string): ModelKind => family === 'soundfont' ? 'soundfonts' : musicFamilies.has(family) ? 'music-models' : recognizerFamilies.has(family) ? 'asr-models' : 'voice-models';
export const modelTabs: string[] = ['default-models', 'voice-models', 'music-models', 'soundfonts', 'lora-models', 'asr-models'];
// 音色库只供编曲作品渲染使用。
export const isSoundFont = (id: string) => id.endsWith('-sf2');
// 扒谱模型只用于从歌曲提取旋律谱。
export const isTranscriber = (id: string) => id.startsWith('sheetsage2-');
// 歌词对齐模型只用于给已生成的歌曲做逐字对齐，可选下载。
export const isAligner = (id: string) => id.startsWith('lyric-align-');
// 语音识别模型只用于把声音样本转成参考文本，可选下载。
export const isRecognizer = (id: string) => id.startsWith('qwen3-asr-') || id.startsWith('parakeet-') || id.startsWith('confucius4-r2t2-') || id.startsWith('moss-transcribe-diarize-');
// 分轨模型把一个版本分成六轨，转为 MIDI 模型把版本转成编曲作品，都是可选下载的工具。
export const isStemModel = (id: string) => id.startsWith('htdemucs-');
export const isMidiModel = (id: string) => id.startsWith('muscriptor-');
// 节拍检测与改词换唱也是工具，不能选作作品的生成模型。
export const isBeatModel = (id: string) => id.startsWith('beat-this-');
export const isRelyricModel = (id: string) => id.startsWith('yingmusic-singer-');
export const isVoiceModel = (id: string) => !isMusicModel(id) && !isSoundFont(id) && !isTranscriber(id) && !isAligner(id) && !isRecognizer(id) && !isStemModel(id) && !isMidiModel(id) && !isBeatModel(id) && !isRelyricModel(id);
// 同名模型的不同量化归为一组，保持目录顺序。
export function groupModels(models: ModelPackage[]) {
  const groups = new Map<string, ModelPackage[]>();
  for (const model of models) groups.set(model.name, [...(groups.get(model.name) ?? []), model]);
  return [...groups.values()];
}
// 音效可用专门的音效模型（Stable Audio SFX、MOSS-SoundEffect）或 Stable Audio Medium；Small Music 只用于歌曲。
export const isSfxOnlyModel = (id: string) => isStableAudio(id) && id.includes('-sfx-') || isMossSfx(id);
export const isSfxModel = (id: string) => isSfxOnlyModel(id) || isStableAudio(id) && id.includes('-medium-');
// 新作品的默认模型：沿用最近一次同类作品用过且已安装的模型，否则取第一个已安装的同类模型，都没有时用 fallback。
export function preferredModel(state: Pick<State, 'models' | 'drafts'>, kind: 'text' | 'story' | 'music' | 'score' | 'sfx', fallback: string) {
  const fits = kind === 'music' ? (id: string) => isMusicModel(id) && !isSfxOnlyModel(id) : kind === 'sfx' ? isSfxModel : kind === 'score' ? isSoundFont : isVoiceModel;
  const installed = new Set(state.models.map(model => model.id));
  const recent = state.drafts.filter(d => installed.has(d.modelId) && fits(d.modelId)).sort((a, b) => (b.updatedAt ?? '').localeCompare(a.updatedAt ?? ''))[0];
  return recent?.modelId ?? state.models.find(model => fits(model.id))?.id ?? fallback;
}
export const isIndexModel = (id: string) => id.startsWith('index-');
export const isVoxModel = (id: string) => id.startsWith('voxcpm2-');
export const isReferenceModel = (id: string) => id.startsWith('omnivoice-') || id.startsWith('qwen3-tts-');
export const isBreezeModel = (id: string) => id.startsWith('breeze-tts-');
export const isMingModel = (id: string) => id.startsWith('ming3-tts-');
export const isVoxtralModel = (id: string) => id.startsWith('voxtral-tts-');
export const isPlapreModel = (id: string) => id.startsWith('plapre-');
export const isXTTSModel = (id: string) => id.startsWith('xtts-v2-');
export const isGradiumModel = (id: string) => id.startsWith('gradium-phonon-');
export const isDramaModel = (id: string) => id.startsWith('fish-drama3-');
export const isAudio8Model = (id: string) => id.startsWith('audio8-tts-');
export const isFishModel = (id: string) => id.startsWith('fish-s2-pro-');
export const isCosyVoiceModel = (id: string) => id.startsWith('cosyvoice3-');
export const requiresVoice = (draft: Draft) => isKokoroModel(draft.modelId) || isVoxtralModel(draft.modelId) || isGradiumModel(draft.modelId) || !isVoiceModel(draft.modelId) ? false : draft.modelId.startsWith('qwen3-tts-') ? !/customvoice|voicedesign/.test(draft.modelId) : draft.modelId.startsWith('omnivoice-') || isBreezeModel(draft.modelId) || isMingModel(draft.modelId) || isPlapreModel(draft.modelId) || isDramaModel(draft.modelId) || isAudio8Model(draft.modelId) || isFishModel(draft.modelId) ? draft.voiceMode === 'clone' : !isVoxModel(draft.modelId) || ['clone', 'continuation'].includes(draft.voxMode ?? 'design');
/** 这一版实际用到的参考音色名：模型不用参考音色时为空；音色删除后历史里的引用会被清掉，也为空。 */
export const generationVoiceName = (voices: Voice[], item: Generation) => requiresVoice(item.settings) && item.settings.voiceId ? voices.find(voice => voice.id === item.settings.voiceId)?.name ?? '' : '';
