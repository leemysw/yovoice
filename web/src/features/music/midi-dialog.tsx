import { useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { SegmentedControl, SegmentedControlItem } from '@astryxdesign/core/SegmentedControl';
import { Text } from '@astryxdesign/core/Text';
import { ToggleButton } from '@astryxdesign/core/ToggleButton';
import { useTranslator } from '@astryxdesign/core/i18n';
import catalog from '@internal/catalog/catalog.json';
import { Selector } from '../../shared/selector';
import { AppDialog } from '../../shared/ui/app-dialog';
import { readLocal, writeLocal } from '../../shared/lib/local-store';
import { formatBytes, quantizeAuto, type MidiOptions } from '../../shared/workbench';

// 乐器按常见编制分组，界面只让人选组；MuScriptor 区分得更细（如中提琴与大提琴），组内的都交给它。
export const midiGroups: { id: string; instruments: string[] }[] = [
  { id: 'keys', instruments: ['acoustic_piano', 'electric_piano', 'organ', 'chromatic_percussion'] },
  { id: 'guitar', instruments: ['acoustic_guitar', 'clean_electric_guitar', 'distorted_electric_guitar'] },
  { id: 'bass', instruments: ['acoustic_bass', 'electric_bass'] },
  { id: 'strings', instruments: ['violin', 'viola', 'cello', 'contrabass', 'string_ensemble', 'synth_strings', 'orchestral_harp'] },
  { id: 'brass', instruments: ['trumpet', 'trombone', 'tuba', 'french_horn', 'brass_section', 'orchestra_hit'] },
  { id: 'winds', instruments: ['soprano_and_alto_sax', 'tenor_sax', 'baritone_sax', 'oboe', 'english_horn', 'bassoon', 'clarinet', 'flutes'] },
  { id: 'synth', instruments: ['synth_lead', 'synth_pad'] },
  { id: 'voice', instruments: ['voice'] },
  { id: 'drums', instruments: ['drums', 'timpani'] },
];

// 量化：每拍几等分，-1 按演奏自动挑，0 保留演奏时值；顺序是界面里的顺序。
export const quantizeOptions = [quantizeAuto, 0, 1, 2, 4, 8, 3, 6];
export const quantizeKey = (value: number) => value === quantizeAuto ? '@yovoice.midi.quantizeAuto' : `@yovoice.midi.quantize${value}`;

const storeKey = 'yovoice.midi.options';
type Remembered = { model?: string; groups?: string[]; pick?: boolean; quantize?: number };

function remembered(): Remembered {
  try { return JSON.parse(readLocal(storeKey) ?? '{}') as Remembered; } catch { return {}; }
}

const modelSize = (id: string) => catalog.models.find(model => model.id === id)?.size ?? 0;

/**
 * 转为 MIDI 前的选项：装了几个 MuScriptor 时选模型（默认最大的），乐器自动识别或只转选中的几组，
 * 以及是否把音对齐到节拍网格。上次的选择记在本机。hearsBeats 表示已装 Beat This!，没装时提示可以下载。
 */
export function MidiDialog({ title, models, hearsBeats, onCancel, onStart }: { title: string; models: string[]; hearsBeats: boolean; onCancel: () => void; onStart: (options: MidiOptions) => void }) {
  const t = useTranslator();
  const [initial] = useState(remembered);
  const largest = [...models].sort((a, b) => modelSize(b) - modelSize(a))[0];
  const [model, setModel] = useState(initial.model && models.includes(initial.model) ? initial.model : largest);
  const [pick, setPick] = useState(!!initial.pick);
  const [groups, setGroups] = useState<string[]>(initial.groups?.filter(id => midiGroups.some(group => group.id === id)) ?? []);
  const [quantize, setQuantize] = useState(quantizeOptions.includes(initial.quantize ?? quantizeAuto) ? initial.quantize ?? quantizeAuto : quantizeAuto);
  const toggle = (id: string, on: boolean) => setGroups(current => on ? [...current, id] : current.filter(item => item !== id));
  const start = () => {
    writeLocal(storeKey, JSON.stringify({ model, groups, pick, quantize } satisfies Remembered));
    const instruments = pick ? midiGroups.filter(group => groups.includes(group.id)).flatMap(group => group.instruments) : undefined;
    onStart({ modelId: model, instruments, timing: quantize ? { quantize } : undefined });
  };
  return <AppDialog title={t('@yovoice.midi.title')} subtitle={title} width={520} onClose={onCancel} actions={<>
    <Button label={t('@yovoice.action.cancel')} onClick={onCancel} />
    <Button label={t('@yovoice.midi.start')} variant="primary" isDisabled={pick && groups.length === 0} onClick={start} />
  </>}>
    <small className="helper">{t('@yovoice.midi.description')}</small>
    {hearsBeats ? null : <small className="helper" role="note">{t('@yovoice.midi.beatHint')}</small>}
    {models.length > 1 ? <Selector label={t('@yovoice.midi.model')} description={t('@yovoice.midi.modelHint')} value={model} width="100%"
      options={models.map(id => ({ value: id, label: `${catalog.models.find(item => item.id === id)?.name ?? id} · ${formatBytes(modelSize(id))}` }))} onChange={setModel} /> : null}
    <VStack gap={2}>
      <Text type="label" color="secondary">{t('@yovoice.midi.instruments')}</Text>
      <SegmentedControl label={t('@yovoice.midi.instruments')} size="sm" layout="fill" value={pick ? 'pick' : 'auto'} onChange={value => setPick(value === 'pick')}>
        <SegmentedControlItem value="auto" label={t('@yovoice.midi.instrumentsAuto')} />
        <SegmentedControlItem value="pick" label={t('@yovoice.midi.instrumentsPick')} />
      </SegmentedControl>
      {pick ? <>
        <HStack gap={2} wrap="wrap" role="group" aria-label={t('@yovoice.midi.instruments')}>
          {midiGroups.map(group => <ToggleButton key={group.id} size="sm" label={t(`@yovoice.midi.group.${group.id}`)} isPressed={groups.includes(group.id)} onPressedChange={on => toggle(group.id, on)} />)}
        </HStack>
        <small className="helper">{t('@yovoice.midi.instrumentsHint')}</small>
      </> : null}
    </VStack>
    <Selector label={t('@yovoice.midi.quantize')} description={t('@yovoice.midi.quantizeHint')} value={String(quantize)} width="100%"
      options={quantizeOptions.map(value => ({ value: String(value), label: t(quantizeKey(value)) }))} onChange={value => setQuantize(Number(value))} />
  </AppDialog>;
}
