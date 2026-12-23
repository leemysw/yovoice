// 推理内核（audio.cpp）的版本判断：是否安装、是否低于最低/推荐版本，以及模型对内核版本的额外要求。
import type { Draft, ModelPackage, State } from './types';

// version 是推荐安装的 audio.cpp 版本，minimum 是当前应用可用的最低版本。
export interface EngineInfo { version: string; minimum: string }
// 服务未报告版本要求（如浏览器预览）时不做限制。
export const versionAtLeast = (value: string | null, minimum: string) => {
  if (!minimum) return true;
  const parse = (v: string | null) => /^v(\d+)\.(\d+)\.(\d+)$/.exec(v ?? '')?.slice(1).map(Number);
  const a = parse(value), b = parse(minimum);
  if (!a || !b) return false;
  const index = a.findIndex((n, i) => n !== b[i]);
  return index < 0 || a[index] > b[index];
};
// 内核需与所选设备一致：低于最低版本时必须更新；不低于最低版本但低于推荐版本时可继续使用，升级可选。
export type RuntimeStatus = 'ready' | 'upgradable' | 'outdated' | 'missing';
export const runtimeStatus = (state: State, engine: EngineInfo): RuntimeStatus =>
  !state.runtimePath || state.runtimeBackend !== state.preferences.backend ? 'missing'
    : !versionAtLeast(state.runtimeVersion, engine.minimum) ? 'outdated'
      : versionAtLeast(state.runtimeVersion, engine.version) ? 'ready' : 'upgradable';
export const runtimeUsable = (status: RuntimeStatus) => status === 'ready' || status === 'upgradable';
// 部分模型（如音乐）需要比应用最低版本更新的内核。
export const modelEngineReady = (state: State, model?: ModelPackage) => !model?.engineMinimum || versionAtLeast(state.runtimeVersion, model.engineMinimum);

/** 生成前还缺的一样东西：模型没下载、引擎没装好，或引擎版本低于应用或模型的要求（version 是要求的版本）。 */
export interface GenerationGap { need: 'model' | 'engine' | 'engineUpdate'; modelId: string; model?: ModelPackage; version?: string }
// 先看模型、再看引擎：没有模型时别的都用不上。故事逐个看说话人各自的模型；编曲只用音色库，不经过推理引擎。
export function generationGap(state: State, engine: EngineInfo, catalog: ModelPackage[], draft: Draft): GenerationGap | undefined {
  const modelIds = draft.subtitles?.speakers.map(speaker => speaker.settings?.modelId ?? draft.modelId) ?? [draft.modelId];
  const packageOf = (id: string) => catalog.find(model => model.id === id);
  const missing = modelIds.find(id => !state.models.some(model => model.id === id));
  if (missing) return { need: 'model', modelId: missing, model: packageOf(missing) };
  if (draft.kind === 'score') return undefined;
  const status = runtimeStatus(state, engine);
  if (status === 'missing') return { need: 'engine', modelId: draft.modelId };
  if (status === 'outdated') return { need: 'engineUpdate', modelId: draft.modelId, version: engine.minimum };
  const behind = modelIds.find(id => !modelEngineReady(state, packageOf(id)));
  return behind ? { need: 'engineUpdate', modelId: behind, version: packageOf(behind)?.engineMinimum } : undefined;
}
