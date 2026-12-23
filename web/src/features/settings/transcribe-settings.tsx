import { Button } from '@astryxdesign/core/Button';
import { Switch } from '@astryxdesign/core/Switch';
import { HStack } from '@astryxdesign/core/Layout';
import { NumberInput } from '@astryxdesign/core/NumberInput';
import { useTranslator } from '@astryxdesign/core/i18n';
import { call } from '../../shared/lib/client';
import { transcribeDefaults, transcribeRanges, transcribeSettings, type State, type TranscribeSettings as Settings } from '../../shared/workbench';
import { SettingsGroup, SettingsRow } from '../../shared/ui/settings-group';

// 每一项的文案与步长；提示可选。
type Field = { key: keyof typeof transcribeRanges; label: string; hint?: string; step: number };
const limits: Field[] = [
  { key: 'maxFileMB', label: '@yovoice.settings.transcribeMaxFile', step: 1 },
  { key: 'maxMinutes', label: '@yovoice.settings.transcribeMaxMinutes', hint: '@yovoice.settings.transcribeMaxMinutesHint', step: 1 },
];
const lines: Field[] = [
  { key: 'lineChars', label: '@yovoice.settings.transcribeLineChars', hint: '@yovoice.settings.transcribeLineCharsHint', step: 1 },
  { key: 'lineSeconds', label: '@yovoice.settings.transcribeLineSeconds', step: .5 },
  { key: 'linePause', label: '@yovoice.settings.transcribeLinePause', hint: '@yovoice.settings.transcribeLinePauseHint', step: .1 },
];

// 设置 › 语音转写：文件与时长上限在服务端生效，断句参数用于新的转写和还没编辑过的转写。
// 与默认值相同的项不保存，全部为默认时整组清空。
export function TranscribeSettings({ state, run }: { state: State; run: (task: () => Promise<unknown>) => void }) {
  const t = useTranslator();
  const preferences = state.preferences;
  const current = transcribeSettings(preferences);
  const save = <K extends keyof Settings,>(key: K, value: Required<Settings>[K]) => {
    const next: Settings = { ...preferences.transcribe };
    if (value === transcribeDefaults[key]) delete next[key]; else next[key] = value;
    run(() => call('preferences.save', { ...preferences, transcribe: Object.keys(next).length ? next : undefined }));
  };
  const row = (field: Field) => <SettingsRow key={field.key} label={t(field.label)} hint={field.hint ? t(field.hint) : undefined}>
    <NumberInput size="sm" label={t(field.label)} isLabelHidden isIntegerOnly={field.step === 1} min={transcribeRanges[field.key][0]} max={transcribeRanges[field.key][1]} step={field.step}
      value={current[field.key]} onChange={value => save(field.key, value)} width="calc(var(--spacing-10) * 3)" />
  </SettingsRow>;
  return <><SettingsGroup title={t('@yovoice.settings.transcribePrepare')}>
    <SettingsRow label={t('@yovoice.settings.transcribeNormalize')} hint={t('@yovoice.settings.transcribeNormalizeHint')}>
      <Switch size="sm" label={t('@yovoice.settings.transcribeNormalize')} isLabelHidden value={current.normalizeLoudness} onChange={value => save('normalizeLoudness', value)} />
    </SettingsRow>
    <SettingsRow label={t('@yovoice.settings.transcribeIsolate')} hint={t('@yovoice.settings.transcribeIsolateHint')}>
      <Switch size="sm" label={t('@yovoice.settings.transcribeIsolate')} isLabelHidden value={current.isolateVocals} onChange={value => save('isolateVocals', value)} />
    </SettingsRow>
  </SettingsGroup>
  <SettingsGroup title={t('@yovoice.settings.transcribeLines')} description={t('@yovoice.settings.transcribeHint')}>{lines.map(row)}</SettingsGroup>
  <SettingsGroup title={t('@yovoice.settings.transcribeLimits')}>{limits.map(row)}</SettingsGroup>
  <HStack hAlign="end"><Button size="sm" variant="ghost" label={t('@yovoice.settings.transcribeReset')} isDisabled={!preferences.transcribe} onClick={() => run(() => call('preferences.save', { ...preferences, transcribe: undefined }))} /></HStack></>;
}
