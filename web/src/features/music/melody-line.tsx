import { useId, useMemo, useRef, type KeyboardEvent, type PointerEvent } from 'react';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { scoreSeconds } from '../score/score-draft';
import type { MelodyInspection, Score } from '../../shared/workbench';

/** 选中的小节，1 起，含两端。 */
export interface BarRange { from: number; to: number }

// 画布高度，纵向按比例缩放；上下留出线的粗细。
const height = 100, margin = 12;

// 一个声部连成一条线：短音取中点，长音留一段平的，中间用不越过音高的弧线接上；隔了半拍以上就断开。
function outline(score: Score, id: string, total: number, low: number, high: number) {
  const notes = score.tracks.find(track => track.id === id)?.notes ?? [], beat = 60 / score.tempo;
  const phrases: [number, number][][] = [];
  let end = -1;
  for (const note of notes) {
    const start = scoreSeconds(score, note.bar, note.beat), length = note.length * beat;
    const y = height - margin - (note.pitch - low) / Math.max(1, high - low) * (height - margin * 2), x = (at: number) => (start + length * at) / total * 1000;
    if (end < 0 || start - end > beat / 2) phrases.push([[x(0), y]]);
    phrases[phrases.length - 1].push(...(note.length < 1 ? [[x(.5), y]] : [[x(.3), y], [x(.7), y]]) as [number, number][]);
    end = start + length;
  }
  return phrases.map(points => points.reduce((path, [x, y], i) => {
    if (!i) return `M${x.toFixed(1)} ${y.toFixed(1)}`;
    const [px, py] = points[i - 1], middle = ((px + x) / 2).toFixed(1);
    return `${path}C${middle} ${py.toFixed(1)} ${middle} ${y.toFixed(1)} ${x.toFixed(1)} ${y.toFixed(1)}`;
  }, '')).join('');
}

/** 旋律线：整首歌的人声（细线）和伴奏（更淡的线）从头到尾的走向，上面标着段落。
 * 在线上拖动选几小节，点段落名选整段；键盘用左右键移动，按住 Shift 调整末尾，Esc 取消。 */
export function MelodyLine({ inspection, range, pick, writing, playhead }: {
  inspection: MelodyInspection; range: BarRange | null; pick: (range: BarRange | null) => void; writing: boolean; playhead?: number;
}) {
  const t = useTranslator();
  const clip = useId();
  const anchor = useRef<{ bar: number; clears: boolean } | null>(null);
  const starts = inspection.barStarts ?? [], total = inspection.seconds || 1, bars = starts.length;
  const lines = useMemo(() => {
    const score = inspection.score;
    if (!score) return { vocal: '', ins: '' };
    const pitches = score.tracks.filter(track => track.id === 'vocal' || track.id === 'ins').flatMap(track => track.notes.map(note => note.pitch));
    const low = Math.min(...pitches), high = Math.max(...pitches);
    return { vocal: outline(score, 'vocal', total, low, high), ins: outline(score, 'ins', total, low, high) };
  }, [inspection.score, total]);
  // 第 bar 小节开始的位置，0–1；最后一小节之后是 1。
  const edge = (bar: number) => bar > bars ? 1 : starts[bar - 1] / total;
  const barAt = (event: PointerEvent<HTMLElement>) => {
    const box = event.currentTarget.getBoundingClientRect(), seconds = (event.clientX - box.left) / box.width * total;
    let bar = 1;
    while (bar < bars && starts[bar] <= seconds) bar++;
    return bar;
  };
  const sections = (inspection.sections ?? []).map((section, i, all) => ({ name: section.name.replace(/(^|[\s-])[a-z]/g, letter => letter.toUpperCase()), from: section.bar, to: (all[i + 1]?.bar ?? bars + 1) - 1 }));
  const same = (a: BarRange | null, b: BarRange) => a?.from === b.from && a.to === b.to;
  const press = (event: PointerEvent<HTMLElement>) => {
    if (event.button) return;
    const bar = barAt(event);
    event.currentTarget.setPointerCapture(event.pointerId);
    // 再点一次只选着的那一小节，就取消选择；按住 Shift 从已选的开头延伸过来。
    const from = event.shiftKey && range ? range.from : bar;
    anchor.current = { bar: from, clears: same(range, { from: bar, to: bar }) };
    pick({ from: Math.min(from, bar), to: Math.max(from, bar) });
  };
  const drag = (event: PointerEvent<HTMLElement>) => {
    const from = anchor.current;
    if (!from) return;
    const bar = barAt(event), next = { from: Math.min(from.bar, bar), to: Math.max(from.bar, bar) };
    if (bar !== from.bar) from.clears = false;
    if (!same(range, next)) pick(next);
  };
  const release = () => { if (anchor.current?.clears) pick(null); anchor.current = null; };
  const key = (event: KeyboardEvent) => {
    const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
    if (event.key === 'Escape' && range) { event.stopPropagation(); pick(null); return; }
    if (!step) return;
    event.preventDefault();
    if (!range) { pick({ from: 1, to: 1 }); return; }
    if (event.shiftKey) { pick({ from: range.from, to: Math.min(bars, Math.max(range.from, range.to + step)) }); return; }
    const from = Math.min(bars, Math.max(1, range.from + step));
    pick({ from, to: from });
  };
  const picked = range ? { x: edge(range.from) * 1000, width: (edge(range.to + 1) - edge(range.from)) * 1000 } : null;
  return <VStack className="melody-line" gap={0} data-writing={writing}>
    {sections.length ? <HStack className="melody-line-sections" gap={0}>
      {sections.map(section => <button key={section.from} type="button" aria-pressed={same(range, section)} style={{ insetInlineStart: `${edge(section.from) * 100}%`, width: `${(edge(section.to + 1) - edge(section.from)) * 100}%` }}
        title={section.name} disabled={writing} onClick={() => pick(same(range, section) ? null : { from: section.from, to: section.to })}>{section.name}</button>)}
    </HStack> : null}
    <HStack className="melody-line-track" gap={0} role="slider" tabIndex={0} aria-label={t('@yovoice.melody.line')} aria-disabled={writing}
      aria-valuemin={1} aria-valuemax={bars} aria-valuenow={range?.from ?? 0} aria-valuetext={range ? t('@yovoice.melody.passage.bars', { from: range.from, to: range.to }) : t('@yovoice.melody.passage.none')}
      onPointerDown={writing ? undefined : press} onPointerMove={drag} onPointerUp={release} onPointerCancel={release} onKeyDown={writing ? undefined : key}>
      <svg viewBox={`0 0 1000 ${height}`} preserveAspectRatio="none" aria-hidden="true">
        {range ? null : <title>{t('@yovoice.melody.line')}</title>}
        {picked ? <clipPath id={clip}><rect x={picked.x} y={0} width={picked.width} height={height} /></clipPath> : null}
        {starts.slice(1).map((_, i) => <line key={i} className={sections.some(section => section.from === i + 2) ? 'melody-line-edge' : 'melody-line-bar'} x1={edge(i + 2) * 1000} x2={edge(i + 2) * 1000} y1={0} y2={height} />)}
        {picked ? <rect className="melody-line-picked" x={picked.x} y={0} width={picked.width} height={height} /> : null}
        <path className="melody-line-ins" d={lines.ins} />
        <path className="melody-line-vocal" d={lines.vocal} />
        {picked ? <g clipPath={`url(#${clip})`}><path className="melody-line-ins" data-picked d={lines.ins} /><path className="melody-line-vocal" data-picked d={lines.vocal} /></g> : null}
        {playhead === undefined ? null : <line className="melody-line-head" x1={playhead / total * 1000} x2={playhead / total * 1000} y1={0} y2={height} />}
      </svg>
    </HStack>
  </VStack>;
}
