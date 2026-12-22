import { createDraft, isMossSfx, type Draft, type UiLocale } from '../../shared/workbench';

export const sfxModelId = 'stable-audio-3-small-sfx-q8';
export const sfxDurationPresets = [1, 3, 5, 10, 30] as const;

export function createSfxDraft(locale: UiLocale): Draft {
  return {
    ...createDraft(false, locale, sfxModelId),
    kind: 'sfx',
    text: '',
    instrumental: true,
    synthesisLanguage: 'en',
    modelOptions: { stable_audio: { duration_seconds: 5 } },
  };
}

/** 音效时长存在所选模型族的选项里：MOSS-SoundEffect 用自己的一份，其余是 Stable Audio；都缺省为 5 秒。 */
export const sfxDuration = (draft: Draft) => Number(draft.modelOptions?.[isMossSfx(draft.modelId) ? 'moss_soundeffect' : 'stable_audio']?.duration_seconds ?? 5);
