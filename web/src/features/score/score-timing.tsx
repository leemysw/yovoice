import { useState, type ReactNode } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { NumberInput } from '@astryxdesign/core/NumberInput';
import { Switch } from '@astryxdesign/core/Switch';
import { useTranslator } from '@astryxdesign/core/i18n';
import { ChevronDown, ChevronLeft, ChevronRight, RotateCcw, Undo2 } from 'lucide-react';
import { call } from '../../shared/lib/client';
import { noticeMessage } from '../../shared/lib/call-error';
import { Selector } from '../../shared/selector';
import { quantizeAuto, type Draft, type RetimeResult, type Score, type ScoreTiming as Timing, type ScoreTranscription } from '../../shared/workbench';
import { quantizeKey, quantizeOptions } from '../music/midi-dialog';

const meters = [2, 3, 4, 5, 6, 7];
// 对齐力度与补齐休止（拍）的选项，第一项是默认值，存成空。
const strengths = [1, 0.75, 0.5, 0.25];
const gaps = [0, 0.25, 0.5, 1];

// 去掉为零的修正，全是默认时传空对象，与 Go 的 omitempty 一致。
function clean(timing: Timing): Timing {
  return Object.fromEntries(Object.entries(timing).filter(([, value]) => value)) as Timing;
}

/**
 * 转出乐谱的节拍与小节：平时只有一行，写明检测到的速度、拍号和是否匀速；点“调整”展开两列设置。左列是节拍：可以把速度加倍或减半、指定速度、改每小节拍数、
 * 把小节线前后挪一拍；演奏有快慢时可选跟着演奏走还是整首一个速度。右列整理音符：对齐网格（自动时显示挑中的网格）
 * 及力度、把短休止并进前一个音、去掉开头的空小节。每次调整都从转出时的原样音符重新排小节，替换之后对音符的修改；
 * 上一次调整可以撤销。
 */
export function ScoreTiming({ draft, transcription, score, change, onError }: {
  draft: Draft; transcription: ScoreTranscription; score: Score;
  change: (patch: Partial<Draft>) => void; onError: (error: string) => void;
}) {
  const t = useTranslator();
  const timing = transcription.timing ?? {};
  const [open, setOpen] = useState(false);
  const [pending, setPending] = useState(false);
  const [previous, setPrevious] = useState<{ id: string; score: Score; transcription: ScoreTranscription } | null>(null);
  async function apply(patch: Timing) {
    const next = clean({ ...timing, ...patch });
    setPending(true);
    try {
      const result = await call<RetimeResult>('score.retime', { projectId: draft.id, timing: next, score });
      setPrevious({ id: draft.id, score, transcription });
      change({ score: result.score, transcription: { ...transcription, timing: next, steady: result.steady, grid: result.grid || undefined, offset: result.offset || undefined } });
    } catch (error) { onError(noticeMessage(error)); }
    finally { setPending(false); }
  }
  // 撤销只对同一个作品有效：切到别的作品时组件可能沿用，不能把上一个作品的乐谱写过去。
  const undoable = previous?.id === draft.id ? previous : null;
  const undo = () => { if (undoable) { change({ score: undoable.score, transcription: undoable.transcription }); setPrevious(null); } };
  // 指定了速度时加倍、减半直接改速度，否则改检测出的拍子。
  const scale = timing.scale ?? 1;
  const half = () => void apply(timing.tempo ? { tempo: Math.max(30, Math.round(timing.tempo / 2)) } : { scale: scale === 2 ? 0 : 0.5 });
  const double = () => void apply(timing.tempo ? { tempo: Math.min(300, Math.round(timing.tempo * 2)) } : { scale: scale === 0.5 ? 0 : 2 });
  const meter = score.timeSignature[0];
  // 小节线挪动按拍数循环：挪满一小节等于没挪。
  const shift = timing.shift ?? 0;
  // 演奏有快慢、又没有指定速度时，才有“跟着演奏 / 一个速度”可选。
  const rubato = !transcription.steady && !timing.tempo;
  const status = t(transcription.steady ? '@yovoice.score.timingSteady' : rubato && !timing.fixed ? '@yovoice.score.timingRubato' : '@yovoice.score.timingFixed');
  const adjusted = [timing.scale, timing.tempo, timing.meter, timing.shift, timing.fixed].some(Boolean);
  const quantize = timing.quantize ?? 0;
  const autoGrid = transcription.grid ? t(quantizeKey(transcription.grid)) : '';
  const offset = transcription.offset ?? 0;
  const shared = { size: 'sm', isLabelHidden: true, isDisabled: pending, width: '100%' } as const;
  return <VStack className="score-timing" gap={4} role="group" aria-label={t('@yovoice.score.timing')} aria-busy={pending}>
    <HStack hAlign="between" vAlign="center" gap={2} wrap="wrap">
      <HStack gap={3} vAlign="center" wrap="wrap">
        <b>{t('@yovoice.score.timing')}</b>
        <small className="score-summary">{[`♩=${score.tempo}`, `${meter}/4`, status].join(' · ')}</small>
      </HStack>
      <HStack gap={1} vAlign="center">
        {undoable ? <Button size="sm" variant="ghost" icon={<Undo2 />} label={t('@yovoice.score.timingUndo')} isDisabled={pending} onClick={undo} /> : null}
        {open && adjusted ? <Button size="sm" variant="ghost" icon={<RotateCcw />} label={t('@yovoice.score.timingReset')} isDisabled={pending} onClick={() => void apply({ scale: 0, tempo: 0, meter: 0, shift: 0, fixed: false })} /> : null}
        <Button size="sm" variant="ghost" icon={<ChevronDown className="score-timing-chevron" />} label={t('@yovoice.score.timingAdjust')} aria-expanded={open} onClick={() => setOpen(value => !value)} />
      </HStack>
    </HStack>
    {open ? <>
      <HStack className="score-timing-columns" gap={0} wrap="wrap" vAlign="start">
        <VStack gap={2}>
          <TimingRow label={t('@yovoice.score.timingTempo')}>
            <Button size="sm" variant="secondary" label="÷2" tooltip={t('@yovoice.score.timingHalf')} aria-label={t('@yovoice.score.timingHalf')} isDisabled={pending || (!timing.tempo && scale === 0.5)} onClick={half} />
            <NumberInput {...shared} label={t('@yovoice.score.timingTempo')} min={30} max={300} step={1} value={timing.tempo ?? Math.round(score.tempo)}
              onChange={value => { if (value !== (timing.tempo ?? Math.round(score.tempo))) void apply({ tempo: value, scale: 0 }); }} />
            <Button size="sm" variant="secondary" label="×2" tooltip={t('@yovoice.score.timingDouble')} aria-label={t('@yovoice.score.timingDouble')} isDisabled={pending || (!timing.tempo && scale === 2)} onClick={double} />
          </TimingRow>
          <TimingRow label={t('@yovoice.score.timingMeter')}>
            <Selector {...shared} label={t('@yovoice.score.timingMeter')} value={String(timing.meter ?? 0)}
              options={[{ value: '0', label: t('@yovoice.score.timingMeterAuto', { meter }) }, ...meters.map(value => ({ value: String(value), label: `${value}/4` }))]}
              onChange={value => void apply({ meter: Number(value), shift: 0 })} />
          </TimingRow>
          <TimingRow label={t('@yovoice.score.timingBarLine')}>
            <Button size="sm" variant="secondary" isIconOnly icon={<ChevronLeft />} label={t('@yovoice.score.timingEarlier')} isDisabled={pending} onClick={() => void apply({ shift: (shift - 1) % meter })} />
            <small aria-live="polite">{shift ? t('@yovoice.score.timingShift', { beats: shift > 0 ? `+${shift}` : String(shift) }) : t('@yovoice.score.timingShiftNone')}</small>
            <Button size="sm" variant="secondary" isIconOnly icon={<ChevronRight />} label={t('@yovoice.score.timingLater')} isDisabled={pending} onClick={() => void apply({ shift: (shift + 1) % meter })} />
          </TimingRow>
          {rubato ? <TimingRow label={t('@yovoice.score.timingMode')}>
            <Selector {...shared} label={t('@yovoice.score.timingMode')} value={timing.fixed ? 'fixed' : 'follow'} onChange={value => void apply({ fixed: value === 'fixed' })}
              options={[{ value: 'follow', label: t('@yovoice.score.timingFollow') }, { value: 'fixed', label: t('@yovoice.score.timingOneTempo') }]} />
          </TimingRow> : null}
        </VStack>
        <VStack gap={2} role="group" aria-label={t('@yovoice.score.cleanup')}>
          <TimingRow label={t('@yovoice.midi.quantize')}>
            <Selector {...shared} label={t('@yovoice.midi.quantize')} value={String(quantize)}
              options={quantizeOptions.map(value => ({ value: String(value), label: value === quantizeAuto && quantize === quantizeAuto && autoGrid ? t('@yovoice.midi.quantizeAutoPicked', { grid: autoGrid }) : t(quantizeKey(value)) }))}
              onChange={value => void apply({ quantize: Number(value) })} />
          </TimingRow>
          {quantize ? <TimingRow label={t('@yovoice.score.quantizeStrength')}>
            <Selector {...shared} label={t('@yovoice.score.quantizeStrength')} value={String(timing.strength || 1)}
              options={strengths.map(value => ({ value: String(value), label: `${value * 100}%` }))} onChange={value => void apply({ strength: Number(value) === 1 ? 0 : Number(value) })} />
          </TimingRow> : null}
          <TimingRow label={t('@yovoice.score.fillGaps')}>
            <Selector {...shared} label={t('@yovoice.score.fillGaps')} value={String(timing.fillGaps ?? 0)}
              options={gaps.map(value => ({ value: String(value), label: t(`@yovoice.score.fillGaps${value * 100}`) }))} onChange={value => void apply({ fillGaps: Number(value) })} />
          </TimingRow>
          <TimingRow label={t('@yovoice.score.trimLeading')}>
            <Switch label={t('@yovoice.score.trimLeading')} isLabelHidden value={!!timing.trimLeading} isDisabled={pending} onChange={trimLeading => void apply({ trimLeading })} />
          </TimingRow>
        </VStack>
      </HStack>
      {offset > 0 ? <small role="note">{t('@yovoice.score.trimmedNote', { seconds: offset.toFixed(1) })}</small> : null}
    </> : null}
  </VStack>;
}

// 一行设置：名称在左，控件在右，所有控件一样宽。控件自己带着同名标签，这里的名称只给眼睛看。
function TimingRow({ label, children }: { label: string; children: ReactNode }) {
  return <HStack className="score-timing-row" gap={3} hAlign="between" vAlign="center">
    <small aria-hidden="true">{label}</small>
    <HStack className="score-timing-control" gap={1} hAlign="end" vAlign="center">{children}</HStack>
  </HStack>;
}
