import { VStack } from '@astryxdesign/core/Layout';
import { SegmentedControl, SegmentedControlItem } from '@astryxdesign/core/SegmentedControl';
import { useTranslator } from '@astryxdesign/core/i18n';
import definitions from '@internal/catalog/generation_options.json';
import { formatTime, type Draft } from '../../shared/workbench';
import { overflowTitle } from '../../shared/ui/overflow-title';

type Family = 'minimax_music3' | 'ace_music' | 'moss_soundeffect';
const songPresets = [30, 60, 120, 180, 300] as const;

/** 时长缺省时取共享定义里的默认值，与后端未设置时发送的时长一致。 */
export const flowDuration = (draft: Draft, family: Family) => Number(draft.modelOptions?.[family]?.duration_seconds ?? definitions[family].find(spec => spec.key === 'duration_seconds')?.default ?? 0);

// MiniMax-Music3、ACE Music 与 MOSS-SoundEffect 的常用设置只有时长；步数、引导强度等在高级设置里按共享定义列出。
export function FlowMusicDuration({ draft, family, change, presets = songPresets }: { draft: Draft; family: Family; change: (patch: Partial<Draft>) => void; presets?: readonly number[] }) {
  const t = useTranslator();
  const duration = flowDuration(draft, family);
  const values = draft.modelOptions?.[family] ?? {};
  return <VStack gap={3}>
    <h3>{t('@yovoice.music.duration')}</h3>
    <SegmentedControl label={t('@yovoice.music.duration')} size="sm" layout="fill" value={presets.includes(duration) ? String(duration) : ''} onChange={value => change({ modelOptions: { ...draft.modelOptions, [family]: { ...values, duration_seconds: Number(value) } } })}>
      {presets.map(value => <SegmentedControlItem onPointerEnter={overflowTitle} key={value} value={String(value)} label={formatTime(value)} />)}
    </SegmentedControl>
  </VStack>;
}
