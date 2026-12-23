import { useEffect, useLayoutEffect, useRef, type PointerEvent } from 'react';
import { HStack } from '@astryxdesign/core/Layout';
import { useThemeColors } from '../../shared/theme/themes';
import type { Score, ScoreNote, ScoreRole, ScoreTrack } from '../../shared/workbench';
import { barTempo, beatsPerBar, scoreBars, scoreDuration, scoreRoles } from './score-draft';
import { useFocusedTrack } from './score-focus';

// 太矮时画不开，留白。
const minHeight = 96;

type Placed = { x: number; end: number; y: number; velocity: number; length: number; pitch: number };

// 每小节的起始秒数先算好，音符再多也只查表。
function timeline(score: Score) {
  const per = beatsPerBar(score), starts = [0];
  for (let bar = 1; bar <= scoreBars(score) + 1; bar++) starts.push(starts[bar - 1] + (bar === 1 ? 0 : per * 60 / barTempo(score, bar - 1)));
  return (position: number) => { const bar = Math.min(starts.length - 1, Math.floor(position / per) + 1); return starts[bar] + (position - (bar - 1) * per) * 60 / barTempo(score, bar); };
}

// 穿过各个音的平滑曲线：同时响的几个音只取最高的一个，停顿较长就断开。
function thread(context: CanvasRenderingContext2D, notes: Placed[], breakAt: number, sustain: boolean) {
  const tops: Placed[] = [];
  for (const n of notes) { const last = tops.at(-1); if (last && n.x - last.x < 1) { if (n.y < last.y) tops[tops.length - 1] = n; } else tops.push(n); }
  context.beginPath();
  tops.forEach((n, i) => {
    const last = tops[i - 1];
    if (!last || n.x - last.end > breakAt) context.moveTo(n.x, n.y);
    else { const from = sustain ? Math.min(last.end, n.x) - (n.x - last.x) * .35 : last.x, middle = (from + n.x) / 2; if (sustain) context.lineTo(from, last.y); context.bezierCurveTo(middle, last.y, middle, n.y, n.x, n.y); }
    const next = tops[i + 1];
    if (sustain && (!next || next.x - n.end > breakAt)) context.lineTo(n.end, n.y);
  });
  context.stroke();
}

// 每种角色有自己的笔触：铺底是一块块淡色，弦乐是一条流动的带子，低音是粗线，旋律是串起来的圆，琶音和钢琴是散点，鼓落在最底下。
function drawTrack(context: CanvasRenderingContext2D, role: ScoreRole, notes: Placed[], unit: number) {
  const capsule = (n: Placed, height: number) => { context.beginPath(); context.roundRect(n.x, n.y - height / 2, Math.max(height, n.end - n.x - 1), height, height / 2); context.fill(); };
  const dot = (x: number, y: number, radius: number) => { context.beginPath(); context.arc(x, y, radius, 0, Math.PI * 2); context.fill(); };
  const alpha = context.globalAlpha, tone = (value: number) => { context.globalAlpha = alpha * value; };
  context.lineCap = context.lineJoin = 'round';
  if (role === 'pad') {
    // 一起按下的和弦画成一整块，里面留着各个音的细线。
    for (let i = 0; i < notes.length;) {
      let j = i, top = notes[i].y, bottom = top, end = notes[i].end;
      while (j < notes.length && notes[j].x - notes[i].x < 1) { top = Math.min(top, notes[j].y); bottom = Math.max(bottom, notes[j].y); end = Math.max(end, notes[j].end); j++; }
      const inset = unit * 3.5;
      tone(.13); context.beginPath(); context.roundRect(notes[i].x, top - inset, Math.max(2, end - notes[i].x - 1), bottom - top + inset * 2, unit * 2); context.fill();
      i = j;
    }
    tone(.4); for (const n of notes) capsule(n, Math.max(.75, unit * .35));
  } else if (role === 'strings') {
    context.lineWidth = unit * 3; tone(.3); thread(context, notes, unit * 20, true);
    context.lineWidth = Math.max(.75, unit * .4); tone(.7); thread(context, notes, unit * 20, true);
  } else if (role === 'bass') {
    for (const n of notes) { tone(.4 + n.velocity * .4); capsule(n, unit * 2.2); }
  } else if (role === 'melody') {
    context.lineWidth = Math.max(1, unit * .5); tone(.55); thread(context, notes, unit * 26, false);
    // 圆的大小跟着时值，也不超过到下一个音的距离，密集的乐句不会糊成一团；长音外面多一圈光。
    notes.forEach((n, i) => {
      const room = Math.min(...[notes[i + 1]?.x - n.x, n.x - notes[i - 1]?.x].filter(gap => gap > 1), Infinity);
      const radius = Math.max(unit * .9, Math.min(unit * (.9 + Math.sqrt(Math.min(8, n.length)) * 1.25), room * .42));
      if (n.length >= 1.5) { tone(.12); dot(n.x, n.y, radius * 2.2); }
      tone(.75 + n.velocity * .25); dot(n.x, n.y, radius);
    });
  } else if (role === 'drums') {
    for (const n of notes) {
      if (n.pitch <= 36) { tone(.7); dot(n.x, n.y, unit * 1.3); }
      else if (n.pitch <= 40) { tone(.7); context.lineWidth = Math.max(.75, unit * .4); context.beginPath(); context.arc(n.x, n.y, unit * 1.1, 0, Math.PI * 2); context.stroke(); }
      else { tone(.35 + n.velocity * .3); dot(n.x, n.y, unit * .5); }
    }
  } else if (role === 'other') {
    for (const n of notes) { tone(.3 + n.velocity * .4); capsule(n, Math.max(1, unit * .9)); }
  } else {
    for (const n of notes) { tone(.35 + n.velocity * .55); dot(n.x, n.y, unit * (role === 'arp' ? .65 : 1)); }
  }
  context.globalAlpha = alpha;
}

// 先画大块的，再画细的，旋律压在最上面。
const order: ScoreRole[] = ['pad', 'strings', 'bass', 'drums', 'other', 'piano', 'arp', 'melody'];

function paint(canvas: HTMLCanvasElement, score: Score, colors: Record<string, string>, dark: boolean, focused?: string) {
  const ratio = window.devicePixelRatio || 1, width = canvas.clientWidth, height = canvas.clientHeight;
  canvas.width = Math.round(width * ratio); canvas.height = Math.round(height * ratio);
  const context = canvas.getContext('2d');
  if (!context || !width || height < minHeight) return;
  context.setTransform(ratio, 0, 0, ratio, 0, 0);
  // 颜色像套印一样叠起来：浅底越叠越深，深底越叠越亮。
  context.globalCompositeOperation = dark ? 'lighter' : 'multiply';
  const seconds = timeline(score), total = Math.max(1, scoreDuration(score)), per = beatsPerBar(score);
  const unit = Math.max(1.4, Math.min(3.2, height / 110)), margin = unit * 8;
  const isDrums = (track: ScoreTrack) => !!track.drums || track.role === 'drums';
  const pitches = score.tracks.filter(track => !isDrums(track)).flatMap(track => track.notes.map(n => n.pitch));
  const drums = score.tracks.some(track => isDrums(track) && track.notes.length);
  const low = pitches.reduce((a, b) => Math.min(a, b), 127), high = pitches.reduce((a, b) => Math.max(a, b), 0);
  // 各声部按真实音高叠在一起；鼓没有音高，单独留出底下一窄条。
  const floor = height - margin - (drums ? height * .14 : 0), semitone = (floor - margin) / Math.max(30, high - low), middle = (low + high) / 2, center = (floor + margin) / 2;
  const x = (position: number) => margin + seconds(position) / total * (width - margin * 2);
  const place = (n: ScoreNote, drum: boolean): Placed => {
    const start = (n.bar - 1) * per + n.beat - 1;
    const y = drum ? height - margin - (n.pitch <= 36 ? 0 : n.pitch <= 40 ? height * .035 : height * .075) : center - (n.pitch - middle) * semitone;
    return { x: x(start), end: x(start + n.length), y, velocity: n.velocity / 127, length: n.length, pitch: n.pitch };
  };
  const roleOf = (track: ScoreTrack): ScoreRole => isDrums(track) ? 'drums' : track.role ?? 'other';
  for (const track of [...score.tracks].sort((a, b) => order.indexOf(roleOf(a)) - order.indexOf(roleOf(b)))) {
    if (!track.notes.length) continue;
    const role = roleOf(track);
    context.fillStyle = context.strokeStyle = colors[track.role ?? 'other'];
    context.globalAlpha = focused ? track.id === focused ? 1 : .12 : track.mute ? .12 : 1;
    drawTrack(context, role, track.notes.map(n => place(n, role === 'drums')).sort((a, b) => a.x - b.x), unit);
  }
}

/**
 * 全曲图景：把所有声部按真实音高和时间画在一张画里，整首歌的起伏一眼看完，每首都不一样。
 * 播放时已经过去的部分是实色、后面的变淡，点一下跳到那里；指针停在底部某个声部上，画里只留它清楚。
 * 纯图形，同样的信息在底部轨道区都能读到，不进无障碍树。
 */
export function ScorePanorama({ score, playhead, seek }: { score: Score; playhead?: { time: number; playing: boolean }; seek?: (time: number) => void }) {
  const base = useRef<HTMLCanvasElement>(null), played = useRef<HTMLCanvasElement>(null), probes = useRef<HTMLElement>(null);
  const { dark, paper } = useThemeColors();
  const focused = useFocusedTrack();
  const known = score.tracks.some(track => track.id === focused) ? focused : undefined;
  const total = Math.max(1, scoreDuration(score));
  const started = !!playhead && playhead.time > 0;
  const draw = useRef(() => {});
  useLayoutEffect(() => {
    draw.current = () => {
      if (!base.current || !played.current || !probes.current) return;
      const colors = Object.fromEntries([...probes.current.children].map(probe => [(probe as HTMLElement).dataset.role!, getComputedStyle(probe).color]));
      paint(base.current, score, colors, dark, known);
      played.current.width = base.current.width; played.current.height = base.current.height;
      if (base.current.width && base.current.height) played.current.getContext('2d')?.drawImage(base.current, 0, 0);
    };
    draw.current();
  }, [score, known, dark, paper]);
  useEffect(() => {
    const element = base.current;
    if (!element) return;
    const observer = new ResizeObserver(() => draw.current());
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  const seekAt = (event: PointerEvent<HTMLElement>) => {
    const rect = event.currentTarget.getBoundingClientRect();
    seek?.(Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width)) * total);
  };
  const rest = `${100 - Math.min(1, (playhead?.time ?? 0) / total) * 100}%`;
  return <HStack className="score-panorama" gap={0} aria-hidden="true" data-started={started} data-seekable={!!playhead} onPointerDown={playhead ? seekAt : undefined}>
    <canvas ref={base} />
    <canvas ref={played} style={{ clipPath: `inset(0 ${started ? rest : '0'} 0 0)` }} />
    <HStack ref={probes} className="score-panorama-colors" gap={0}>{scoreRoles.map(role => <i key={role} data-role={role} />)}</HStack>
  </HStack>;
}
