import { useEffect, useRef, useState, type CSSProperties, type PointerEvent as ReactPointerEvent } from 'react';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { Selector } from '../../shared/selector';
import { Button } from '@astryxdesign/core/Button';
import { DropdownMenu } from '@astryxdesign/core/DropdownMenu';
import { Check, Circle, Drum, Volume2, VolumeX } from 'lucide-react';
import { useTranslator } from '@astryxdesign/core/i18n';
import { formatTime, type Draft, type Score, type ScoreRole, type ScoreTrack } from '../../shared/workbench';
import { beatsPerBar, noteCount, scoreBars, scoreDuration, scoreRoles, scoreSeconds, targetLevel } from './score-draft';
import { gmPrograms } from './score-instruments';
import { InstrumentIcon } from './instrument-icon';
import { focusTrack } from './score-focus';
import { useThemeColors } from '../../shared/theme/themes';
import { TrackZoom } from '../media/playback-toolbar';
import { overflowTitle } from '../../shared/ui/overflow-title';
import { useHotkey, useHotkeyAria, useHotkeyText, withHotkey } from '../../shared/hotkeys/hotkeys';

// 一个声部的音块：横向是时间（按段落变速换算），纵向是该声部自己的音域，深浅对应力度；连着演奏的小节垫一块底色。
function ScoreLane({ score, track, zoom }: { score: Score; track: ScoreTrack; zoom: number }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const { dark, paper } = useThemeColors();
  useEffect(() => {
    const element = canvas.current;
    if (!element) return;
    const draw = () => {
      const ratio = window.devicePixelRatio || 1, width = element.clientWidth, height = element.clientHeight;
      if (!width || !height) return;
      element.width = Math.round(width * ratio); element.height = Math.round(height * ratio);
      const context = element.getContext('2d');
      if (!context) return;
      context.setTransform(ratio, 0, 0, ratio, 0, 0);
      // 画布不能解析 CSS 变量：音块用元素的文字色（按角色取色），网格用边框色。
      const style = getComputedStyle(element), color = style.color, grid = style.borderTopColor;
      context.clearRect(0, 0, width, height);
      const total = Math.max(1, scoreDuration(score)), x = (seconds: number) => seconds / total * width;
      const per = beatsPerBar(score), bars = scoreBars(score), line = (bar: number) => Math.round(x(scoreSeconds(score, bar))) + .5;
      // 小节线很淡，段落交界处深一些，和标尺上的段落对上。
      const boundaries = new Set((score.sections ?? []).map(section => section.start));
      context.strokeStyle = grid; context.lineWidth = 1;
      for (let bar = 2; bar <= bars; bar++) {
        context.globalAlpha = boundaries.has(bar) ? 1 : .45;
        context.beginPath(); context.moveTo(line(bar), 0); context.lineTo(line(bar), height); context.stroke();
      }
      const at = (position: number) => { const bar = Math.floor(position / per) + 1; return x(scoreSeconds(score, bar, position - (bar - 1) * per + 1)); };
      const placed = track.notes.map(n => { const start = (n.bar - 1) * per + n.beat - 1; return { ...n, start, end: start + n.length }; }).sort((a, b) => a.start - b.start);
      // 连着演奏的小节合成一块，空出整小节才断开：一眼看出每个声部从哪里进、到哪里停。
      const regions: { from: number; to: number }[] = [];
      for (const n of placed) {
        const from = n.bar, to = Math.max(n.bar, Math.ceil(n.end / per - .001)), last = regions.at(-1);
        if (last && from <= last.to + 1) last.to = Math.max(last.to, to); else regions.push({ from, to });
      }
      const inset = 3;
      context.fillStyle = color; context.globalAlpha = .13;
      for (const region of regions) {
        const left = x(scoreSeconds(score, region.from)) + .5, right = x(scoreSeconds(score, region.to + 1)) - 1;
        context.beginPath(); context.roundRect(left, inset, Math.max(2, right - left), height - inset * 2, 5); context.fill();
      }
      const pitches = track.notes.map(n => n.pitch), low = Math.min(...pitches), high = Math.max(...pitches), span = Math.max(12, high - low);
      const pad = inset + 5, size = Math.max(2, Math.min(4, height / 14));
      for (const n of placed) {
        const y = pad + (.5 - (n.pitch - (low + high) / 2) / span) * (height - pad * 2 - size), start = at(n.start);
        context.globalAlpha = .55 + n.velocity / 127 * .45;
        context.beginPath(); context.roundRect(start + 2, y, Math.max(2, at(n.end) - start - 2), size, size / 2); context.fill();
      }
      context.globalAlpha = 1;
    };
    draw();
    const observer = new ResizeObserver(draw);
    observer.observe(element);
    return () => observer.disconnect();
  }, [score, track, zoom, dark, paper]);
  // 画布绝对定位在外框里，行高由轨头决定，避免画布自身尺寸反过来撑高这一行。
  return <HStack className="score-lane" gap={0}><canvas ref={canvas} aria-hidden="true" /></HStack>;
}

// 编曲视图：参照 GarageBand、Logic 的轨道区，上方是段落和小节号，每个声部一行——左边窄轨头（色点切换角色，名称、电平、发声一行，音色在下一行），
// 右边是对齐时间的音块。轨道区可以像底部播放器一样缩放、横向滚动，播放时显示指针并跟随，点标尺跳到对应位置。
// 只读时（如由旋律谱换算的轨道）轨头只显示名称，改动回到谱面本身。
// active 表示轨道区此刻显示着（编辑页常驻挂载、切走只隐藏），只读时不注册快捷键。缩放在显示时就能用；
// 换轨、静音、换乐器是单键，只在焦点位于轨道区里时响应（点一下轨道即可），以免抢走页面滚动和播放器的按键。
export function ScoreArrangement({ score, selected, select, label, updateTrack, playhead, seek, readOnly, active = false }: {
  score: Score; selected?: string; select: (id: string) => void; label: string; updateTrack: (id: string, patch: Partial<ScoreTrack>) => void;
  playhead?: { time: number; playing: boolean }; seek: (time: number) => void; readOnly?: boolean; active?: boolean;
}) {
  const t = useTranslator();
  const total = Math.max(1, scoreDuration(score));
  const bars = scoreBars(score);
  const roleLabel = (role: ScoreRole) => t(`@yovoice.score.role.${role}`);
  const sections = score.sections ?? [];
  const [zoom, setZoom] = useState(1);
  const scroller = useRef<HTMLElement>(null);
  // 自然小节宽度：默认视图下保证每个小节具有舒展的横向尺度（每小节约 54px，或每秒约 20px），超出视口时自然可水平滚动浏览；曲目较短时保底填满可视区域。
  const naturalLaneWidth = Math.round(Math.max(bars * 54, total * 20));
  const laneWidth = Math.round(naturalLaneWidth * zoom);
  const laneExpr = `max(calc(100% - var(--score-head)), ${laneWidth}px)`;
  // 小节号隔几小节标一个：1、2、4、8…，每个至少留出两位数字和空隙的宽度。
  const barStep = [1, 2, 4, 8, 16, 32].find(value => value * laneWidth / Math.max(1, bars) >= 48) ?? 64;
  const barMarks = Array.from({ length: Math.ceil(bars / barStep) }, (_, i) => i * barStep + 1);
  const progress = playhead ? Math.min(1, playhead.time / total) : 0;
  const [scrollLeft, setScrollLeft] = useState(0);
  const [scrollerMetrics, setScrollerMetrics] = useState({ scrollWidth: 0, clientWidth: 0, headWidth: 0 });
  useEffect(() => {
    const element = scroller.current;
    if (!element) return;
    const update = () => {
      const head = element.querySelector<HTMLElement>('.score-track-head');
      setScrollLeft(element.scrollLeft);
      setScrollerMetrics({
        scrollWidth: element.scrollWidth,
        clientWidth: element.clientWidth,
        headWidth: head?.offsetWidth ?? 0,
      });
    };
    update();
    element.addEventListener('scroll', update, { passive: true });
    const observer = new ResizeObserver(update);
    observer.observe(element);
    return () => {
      element.removeEventListener('scroll', update);
      observer.disconnect();
    };
  }, [laneWidth]);
  // 播放时指针离开可见区域就翻页，让指针回到轨道区左侧。
  useEffect(() => {
    const element = scroller.current, head = element?.querySelector<HTMLElement>('.score-track-head');
    if (!element || !head || !playhead?.playing) return;
    const lane = element.scrollWidth - head.offsetWidth, x = progress * lane;
    if (x < element.scrollLeft || x > element.scrollLeft + element.clientWidth - head.offsetWidth) element.scrollLeft = x;
  }, [progress, playhead?.playing]);
  // 鼠标滚轮直接横向滚动时间轴；Ctrl/Cmd + 滚轮调节时间轴缩放；下拉浮层和弹出菜单内部保留其自身垂直滚动。
  useEffect(() => {
    const element = scroller.current;
    if (!element) return;
    const wheel = (e: WheelEvent) => {
      const target = e.target as HTMLElement | null;
      // 位于下拉弹窗、菜单、列表框等弹出浮层内部时，保留其自身滚动，绝不拦截并误触发轨道横滚。
      if (target?.closest('[popover], [role="listbox"], [role="menu"], .astryx-selector-popup, .astryx-popover, .astryx-dropdown-menu, .astryx-field')) {
        return;
      }
      if (e.ctrlKey || e.metaKey) {
        e.preventDefault();
        setZoom(current => {
          const factor = e.deltaY < 0 ? 1.25 : 0.8;
          return Number(Math.min(8, Math.max(1, current * factor)).toFixed(2));
        });
        return;
      }
      // 若处于轨头内部且轨道区可纵向滚动，保留正常的垂直滚动浏览声部。
      if (target?.closest('.score-track-head') && element.scrollHeight > element.clientHeight) {
        return;
      }
      // 检查事件目标到滚动容器之间是否有自身的纵向滚动容器。
      let node = target;
      while (node && node !== element) {
        if (node.scrollHeight > node.clientHeight) {
          const overflowY = window.getComputedStyle(node).overflowY;
          if (overflowY === 'auto' || overflowY === 'scroll') return;
        }
        node = node.parentElement;
      }
      if (element.scrollWidth > element.clientWidth && Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
        e.preventDefault();
        element.scrollLeft += e.deltaY;
      }
    };
    element.addEventListener('wheel', wheel, { passive: false });
    return () => element.removeEventListener('wheel', wheel);
  }, []);
  // 快捷键：缩放与底部播放器的缩放一致（倍数 1–8，适应全部回到 1）；换轨后把选中的轨道滚进视野。
  const root = useRef<HTMLElement>(null);
  const keyed = active && !readOnly;
  const current = score.tracks.findIndex(track => track.id === selected);
  const step = (delta: number) => {
    const next = score.tracks[current < 0 ? 0 : Math.max(0, Math.min(score.tracks.length - 1, current + delta))];
    if (!next) return;
    select(next.id);
    requestAnimationFrame(() => root.current?.querySelector('.score-track[aria-current="true"]')?.scrollIntoView({ block: 'nearest' }));
  };
  // 换乐器：打开选中轨道的音色选择器（鼓组没有音色可选）。
  const chooseInstrument = () => {
    const trigger = root.current?.querySelector<HTMLElement>('.score-track[aria-current="true"] .score-instrument button, .score-track[aria-current="true"] button.score-instrument, .score-track[aria-current="true"] select.native-selector');
    trigger?.focus();
    if (trigger instanceof HTMLSelectElement) trigger.showPicker?.(); else trigger?.click();
  };
  const selectedTrack = current >= 0 ? score.tracks[current] : undefined;
  // 焦点进入轨道区时还没选中轨道，就选中第一轨：单键命令总有作用的轨道，M 也不会落到底部播放器的静音上。
  const selectFirst = () => { if (keyed && !selectedTrack && score.tracks[0]) select(score.tracks[0].id); };
  useHotkey('score.prevTrack', () => step(-1), { enabled: keyed && score.tracks.length > 0, within: root, repeat: true });
  useHotkey('score.nextTrack', () => step(1), { enabled: keyed && score.tracks.length > 0, within: root, repeat: true });
  // 没有选中轨道时也由轨道区接下 M：选中第一轨并切换它的发声。
  useHotkey('score.mute', () => {
    const track = selectedTrack ?? score.tracks[0];
    if (!track) return;
    if (!selectedTrack) select(track.id);
    updateTrack(track.id, { mute: !track.mute || undefined });
  }, { enabled: keyed && score.tracks.length > 0, within: root });
  useHotkey('score.instrument', chooseInstrument, { enabled: keyed && !!selectedTrack && !selectedTrack.drums, within: root });
  useHotkey('score.zoomIn', () => setZoom(value => Math.min(8, value * 2)), { enabled: keyed && zoom < 8 });
  useHotkey('score.zoomOut', () => setZoom(value => Math.max(1, value / 2)), { enabled: keyed && zoom > 1 });
  useHotkey('score.zoomFit', () => setZoom(1), { enabled: keyed });
  const muteKeys = useHotkeyText('score.mute'), instrumentAria = useHotkeyAria('score.instrument'), muteAria = useHotkeyAria('score.mute');
  const seekAt = (event: ReactPointerEvent<HTMLElement>) => {
    const rect = event.currentTarget.getBoundingClientRect();
    seek(Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width)) * total);
  };
  const laneActual = Math.max(0, scrollerMetrics.scrollWidth - scrollerMetrics.headWidth);
  const playheadOffset = progress * laneActual;
  // 往右滑时间轴时，若播放位置已滚入轨头左侧（移出可见音轨区），指针应当隐藏；右侧超出可视区也隐藏。
  const isPlayheadVisible = !!playhead && (
    scrollerMetrics.headWidth === 0 || (
      playheadOffset >= scrollLeft - 1 &&
      (scrollerMetrics.clientWidth === 0 || playheadOffset <= scrollLeft + scrollerMetrics.clientWidth - scrollerMetrics.headWidth + 1)
    )
  );
  return <VStack ref={root} tabIndex={keyed ? -1 : undefined} className="score-arrangement" data-readonly={readOnly || undefined} gap={0} role="group" aria-label={label} onFocus={selectFirst}>
    <VStack className="score-scroll" ref={scroller} gap={0}>
      <VStack className="score-content" gap={0} style={{ '--score-lane': laneExpr, width: `calc(var(--score-head) + ${laneExpr})` } as CSSProperties}>
        <HStack className="score-ruler-row" gap={0}>
          <HStack className="score-track-head score-ruler-head" gap={2} vAlign="center"><small>{t('@yovoice.score.tracks')} {score.tracks.length}</small><TrackZoom value={zoom} change={setZoom} disabled={false} /></HStack>
          <VStack className="score-ruler grow" gap={0} onPointerDown={playhead ? seekAt : undefined} data-seekable={!!playhead}>
            {sections.length ? <HStack className="score-ruler-sections" gap={0} role="list" aria-label={t('@yovoice.score.sections')}>{sections.map((section, i) => {
              // 段落直接标在时间轴上：名称，变速段落附上速度；小节号在下一行，起始时间和范围看悬停提示。
              const start = scoreSeconds(score, section.start), end = scoreSeconds(score, section.end + 1);
              const detail = `${formatTime(start)} · ${t('@yovoice.score.bars', { start: section.start, end: section.end })}`;
              return <HStack key={`${i}-${section.start}`} className="score-ruler-section" role="listitem" gap={2} vAlign="center" style={{ flexGrow: Math.max(.01, end - start) } as CSSProperties}>
                <b title={detail}>{section.name || detail}</b>{section.tempo ? <small>{section.tempo} BPM</small> : null}
              </HStack>;
            })}</HStack> : null}
            <HStack className="score-ruler-bars" gap={0} aria-hidden="true">{barMarks.map(bar => <small key={bar} style={{ left: `${scoreSeconds(score, bar) / total * 100}%` }}>{bar}</small>)}</HStack>
          </VStack>
        </HStack>
        {score.tracks.map((track, index) => <HStack key={track.id} className="score-track" data-role={track.role ?? 'other'} data-muted={!!track.mute} aria-current={track.id === selected ? 'true' : undefined} gap={0}
          style={{ '--track-index': Math.min(index, 12) } as CSSProperties} onPointerDown={() => select(track.id)} onPointerEnter={() => focusTrack(track.id)} onPointerLeave={() => focusTrack(undefined)}>
          <HStack className="score-track-head" gap={0.5} vAlign="center">
            {readOnly ? <><Circle className="score-role-dot" aria-hidden="true" /><b className="score-track-name" onPointerEnter={overflowTitle}>{track.name}</b></> : <>
            <DropdownMenu hasChevron={false} button={{ size: 'sm', variant: 'ghost', isIconOnly: true, className: 'score-role-button', icon: <Circle className="score-role-dot" />, label: t('@yovoice.score.roleOf', { name: track.name }) }}
              items={scoreRoles.map(role => ({ label: roleLabel(role), icon: <Circle className="score-role-dot" data-role={role} />, endContent: role === (track.role ?? 'other') ? <Check size={14} aria-hidden /> : undefined, onClick: () => updateTrack(track.id, { role, level: undefined }) }))} />
            <b className="score-track-name" onPointerEnter={overflowTitle}>{track.name}</b>
            {/* 音色不占宽度：只显示所属乐器族的图标，点开后可搜索选择，当前音色放在提示里。 */}
            {track.drums ? <Drum className="score-drum-kit" role="img" aria-hidden={false} aria-label={t('@yovoice.score.drumKit')}><title>{t('@yovoice.score.drumKit')}</title></Drum>
              : <Selector label={t('@yovoice.score.instrumentOf', { name: track.name })} aria-keyshortcuts={track.id === selected ? instrumentAria : undefined} isLabelHidden size="sm" variant="ghost" hasSearch className="score-instrument" value={String(track.program)}
                options={gmPrograms.map((name, program) => ({ value: String(program), label: name }))} renderValue={option => <InstrumentIcon program={track.program} name={option.label ?? ''} />}
                onChange={value => updateTrack(track.id, { program: Number(value) })} />}
            <Button size="sm" variant="ghost" isIconOnly className="score-mute" aria-pressed={!track.mute} icon={track.mute ? <VolumeX /> : <Volume2 />}
              label={t('@yovoice.score.playTrack', { name: track.name })} tooltip={track.id === selected ? withHotkey(t('@yovoice.score.playTrack', { name: track.name }), muteKeys) : t('@yovoice.score.playTrack', { name: track.name })}
              aria-keyshortcuts={track.id === selected ? muteAria : undefined} onClick={() => updateTrack(track.id, { mute: !track.mute || undefined })} />
            {/* 电平推子：常用范围 -48 到 -1 dB，乐谱里更低的值照样能显示；0 表示未设置，所以上限是 -1。具体数值看悬停提示。 */}
            <input type="range" className="score-level" title={`${targetLevel(track)} dB`} aria-label={t('@yovoice.score.levelOf', { name: track.name })} aria-valuetext={`${targetLevel(track)} dB`} min={Math.min(-48, targetLevel(track))} max={-1} step={1} value={targetLevel(track)}
              style={{ '--level': `${(targetLevel(track) - Math.min(-48, targetLevel(track))) / (-1 - Math.min(-48, targetLevel(track))) * 100}%` } as CSSProperties} onChange={event => updateTrack(track.id, { level: Number(event.target.value) })} />
            </>}
          </HStack>
          <ScoreLane score={score} track={track} zoom={zoom} />
        </HStack>)}
        {isPlayheadVisible ? <i className="score-playhead" style={{ left: `calc(var(--score-head) + var(--score-lane) * ${progress})` }} aria-hidden="true" /> : null}
      </VStack>
    </VStack>
  </VStack>;
}

// 底部轨道区：和下方音轨一样横向贯穿整个工作区（含检查器下方），播放器紧随其下。active 表示编辑页此刻显示着，快捷键只在这时生效。
export function ScoreDock({ draft, change, playhead, seek, active }: {
  draft: Draft; change: (patch: Partial<Draft>) => void; playhead?: { time: number; playing: boolean }; seek: (time: number) => void; active: boolean;
}) {
  const t = useTranslator();
  const [selected, setSelected] = useState<string>();
  const score = draft.score;
  const notes = score ? noteCount(score) : 0;
  if (!score || !notes) return null;
  const updateTrack = (id: string, patch: Partial<ScoreTrack>) => change({ score: { ...score, tracks: score.tracks.map(track => track.id === id ? { ...track, ...patch } : track) } });
  return <ScoreArrangement score={score} selected={selected} select={setSelected} updateTrack={updateTrack} playhead={playhead} seek={seek} active={active} label={t('@yovoice.score.rollLabel', { tracks: score.tracks.length, notes })} />;
}
