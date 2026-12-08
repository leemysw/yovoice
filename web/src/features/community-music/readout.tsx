import { useLayoutEffect, useRef, type MutableRefObject } from 'react';
import { VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { formatTime } from '../../shared/workbench';
import type { DeckFrame } from './deck';
import type { Sound } from './scratch';

// 唱针读数（放在唱机下面，思路来自 vinyl 的 HUD）：
// 上面一条纹路是唱针下正经过的那一小段声音，两道槽壁跟着声波一起摆，圆点是唱针，落下时实心、抬起时变淡；
// 下面是转速、线速度、半径、电平、时间和唱片编号。唱机每画一帧调一次 update，直接改 DOM，不走 React 渲染。

export interface ReadoutInput { frame: DeckFrame; time: number; duration: number; sound: Sound | null; id: string }
export type ReadoutUpdate = (input: ReadoutInput) => void;

// 画布坐标：宽 540、高 80，纹路中线在 40。一屏是唱针前后各 15 毫秒的声音。
const W = 540, H = 80, POINTS = 160, WINDOW = 0.03, HALF = 13, SWING = 20;
const NONE = '—';

// 唱针附近的采样：每个点取那一小段里离零最远的值，波形不会因为抽稀而变平。
function wave(sound: Sound | null, time: number) {
  const points = new Float32Array(POINTS);
  if (!sound) return { points, rms: 0 };
  const { samples, rate } = sound, from = Math.round((time - WINDOW / 2) * rate), span = WINDOW * rate;
  let sum = 0, count = 0;
  for (let i = 0; i < POINTS; i++) {
    const start = from + Math.floor(i * span / POINTS), end = from + Math.floor((i + 1) * span / POINTS);
    let peak = 0;
    for (let j = Math.max(0, start); j < Math.min(samples.length, Math.max(end, start + 1)); j++) {
      const value = samples[j];
      if (Math.abs(value) > Math.abs(peak)) peak = value;
      sum += value * value; count++;
    }
    points[i] = peak;
  }
  return { points, rms: count ? Math.sqrt(sum / count) : 0 };
}

// 一道槽壁上的点：两道壁随同一个声波左右摆（单声道的横向刻纹），中间隔着槽宽。
const swing = (value: number) => Math.max(-1, Math.min(1, value)) * SWING;
const wall = (points: Float32Array, offset: number) => Array.from(points, (value, i) => `${(i / (POINTS - 1) * W).toFixed(1)} ${(H / 2 + offset - swing(value)).toFixed(1)}`);
const line = (coords: string[]) => coords.map((xy, i) => `${i ? 'L' : 'M'}${xy}`).join('');

export function Readout({ bind }: { bind: MutableRefObject<ReadoutUpdate | null> }) {
  const t = useTranslator();
  const scope = useRef<HTMLDivElement>(null), band = useRef<SVGPathElement>(null), walls = useRef<SVGPathElement>(null), tip = useRef<HTMLSpanElement>(null);
  const values = useRef<Record<'speed' | 'groove' | 'radius' | 'level' | 'time' | 'cat', HTMLElement | null>>({ speed: null, groove: null, radius: null, level: null, time: null, cat: null });

  useLayoutEffect(() => {
    const write = (key: keyof typeof values.current, text: string) => {
      const element = values.current[key];
      if (element && element.textContent !== text) element.textContent = text;
    };
    bind.current = ({ frame, time, duration, sound, id }) => {
      const onRecord = frame.radius !== null && !!id;
      const { points, rms } = wave(onRecord ? sound : null, time);
      const upper = wall(points, -HALF), lower = wall(points, HALF);
      band.current?.setAttribute('d', `${line(upper)}${lower.reverse().map(xy => `L${xy}`).join('')}Z`);
      walls.current?.setAttribute('d', line(upper) + line(wall(points, HALF)));
      if (tip.current) tip.current.style.top = `${((H / 2 - swing(points[POINTS >> 1])) / H * 100).toFixed(2)}%`;
      if (scope.current) scope.current.toggleAttribute('data-lifted', !(onRecord && frame.down));
      write('speed', `${frame.rpm.toFixed(2)} rpm`);
      write('groove', onRecord ? `${(frame.speed * (frame.radius ?? 0) * 100).toFixed(1)} cm/s` : NONE);
      write('radius', onRecord ? `${((frame.radius ?? 0) * 1000).toFixed(1)} mm` : NONE);
      write('level', onRecord && sound ? `${Math.max(-60, 20 * Math.log10(rms || 1e-6)).toFixed(1)} dB` : NONE);
      write('time', id ? `${formatTime(time)} / ${formatTime(duration)}` : NONE);
      write('cat', id ? `YV-${id.replace(/-/g, '').slice(-5).toUpperCase()}` : NONE);
    };
    return () => { bind.current = null; };
  }, [bind]);

  const gauge = (key: keyof typeof values.current, label: string) => <div>
    <dt>{label}</dt><dd ref={element => { values.current[key] = element; }}>{NONE}</dd>
  </div>;
  return <VStack className="community-music-readout" gap={2} role="group" aria-label={t('@yovoice.communityMusic.readout')}>
    <div ref={scope} className="community-music-scope" title={t('@yovoice.communityMusic.readoutScope')} data-lifted="">
      <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" aria-hidden="true">
        <path ref={band} className="community-music-scope-band" d={`M0 ${H / 2 - HALF}H${W}V${H / 2 + HALF}H0Z`} />
        <path ref={walls} className="community-music-scope-wall" d={`M0 ${H / 2 - HALF}H${W}M0 ${H / 2 + HALF}H${W}`} />
      </svg>
      <span className="community-music-scope-line" aria-hidden="true" />
      <span ref={tip} className="community-music-scope-tip" aria-hidden="true" />
    </div>
    <dl className="community-music-gauges">
      {gauge('speed', t('@yovoice.communityMusic.readoutSpeed'))}
      {gauge('groove', t('@yovoice.communityMusic.readoutGroove'))}
      {gauge('radius', t('@yovoice.communityMusic.readoutRadius'))}
      {gauge('level', t('@yovoice.communityMusic.readoutLevel'))}
      {gauge('time', t('@yovoice.communityMusic.readoutTime'))}
      {gauge('cat', t('@yovoice.communityMusic.readoutCat'))}
    </dl>
  </VStack>;
}
