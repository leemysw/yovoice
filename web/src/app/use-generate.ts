import { liveAudioPlayer, prepareLivePlayback } from '../features/media/live-audio-player';
import { call } from '../shared/lib/client';
import { useHotkey } from '../shared/hotkeys/hotkeys';
import { generationGap, projectKind, requiresVoice, type Draft, type EngineInfo, type ModelPackage, type State } from '../shared/workbench';
import type { DraftSession } from './use-draft-session';
import type { VoicePickerMode } from './workbench-overlays';
import { kindHidden } from './use-workbench-navigation';

/** 作品类型对应的生成命令：快捷键与按钮提示共用。 */
export function generateCommand(draft: Draft): string {
  const kind = projectKind(draft);
  return kind === 'story' ? 'story.generate' : kind === 'music' ? 'music.generate' : kind === 'score' ? 'score.render' : kind === 'sfx' ? 'sfx.generate' : 'create.generate';
}

// 生成前的校验与启动：缺模型、推理引擎或参考音频时先引导到对应位置；生成快捷键只在编辑页生效。
export function useGenerate({ state, engine, catalog, draft, page, openSettings, run, persistDraft, setVoicePicker }: Pick<DraftSession, 'draft' | 'persistDraft'> & {
  state: State; engine: EngineInfo; catalog: ModelPackage[]; page: string; openSettings: (modelId?: string, requested?: string) => void; run: (action: () => Promise<unknown>) => void; setVoicePicker: (picker: VoicePickerMode) => void;
}) {
  // 还缺的模型或引擎：生成按钮下方写明，点生成与点那里的按钮去同一个地方。
  const gap = generationGap(state, engine, catalog, draft);
  const resolveGap = () => { if (gap) openSettings(gap.modelId, gap.need === 'model' ? 'models' : 'engine'); };
  const generate = () => {
    if (state.activity?.status === 'running') return;
    const start = () => {
      const streaming = draft.runtime?.streaming || draft.subtitles?.speakers.some(speaker => speaker.settings?.runtime?.streaming) || draft.subtitles?.cues.some(cue => cue.performance?.settings.runtime?.streaming);
      if (streaming) prepareLivePlayback(draft.id);
      run(async () => {
        try { await persistDraft(draft); await call('generation.start', draft); }
        catch (error) { if (streaming) liveAudioPlayer.stop(); throw error; }
      });
    };
    // 还没准备好时：先补模型和推理引擎（跳到设置里对应的页面），都齐了再要参考音频；故事的参考音频跟着各个角色走。
    if (gap) { resolveGap(); return; }
    if (!draft.subtitles && requiresVoice(draft) && !state.voices.some(voice => voice.id === draft.voiceId)) { setVoicePicker('voice'); return; }
    start();
  };
  // 生成快捷键（默认 ⌘↵ / Ctrl+Enter）按作品类型对应不同的命令，只在编辑页生效；对话框或角色编辑器打开时不响应。
  // 作品所属的功能（故事配音、音乐生成）在设置里隐藏后，仍停留在它的编辑页也不响应。
  const command = generateCommand(draft);
  const editing = page === 'create' && !kindHidden(state.preferences, projectKind(draft));
  const shortcut = () => { if (!Array.from(document.querySelectorAll('[data-character-active=true]')).some(e => e.getClientRects().length > 0)) generate(); };
  useHotkey('create.generate', shortcut, { enabled: editing && command === 'create.generate' });
  useHotkey('story.generate', shortcut, { enabled: editing && command === 'story.generate' });
  useHotkey('music.generate', shortcut, { enabled: editing && command === 'music.generate' });
  useHotkey('score.render', shortcut, { enabled: editing && command === 'score.render' });
  useHotkey('sfx.generate', shortcut, { enabled: editing && command === 'sfx.generate' });
  return { generate, gap, resolveGap };
}
