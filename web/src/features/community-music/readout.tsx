import { useLayoutEffect, useRef, type MutableRefObject } from 'react';
import { VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { formatTime } from '../../shared/workbench';
import { REV_SECONDS } from './vinyl/geometry.js';
import type { DeckFrame } from './deck';
import type { Sound } from './scratch';

// 唱针读数（放在唱机下面，思路来自 vinyl 的 HUD）：
// 上面是几道纹路：最前面那道是唱针正走着的一圈，后面依次是刚放过的几圈，越早越远越淡，起伏是那一刻的响度，从右往左流过唱针；
// 圆点是唱针，落下时实心、抬起时变淡。
// 下面是转速、线速度、半径、电平、时间和唱片编号。唱机每画一帧调一次 update，直接改 DOM，不走 React 渲染。

export interface ReadoutInput { frame: DeckFrame; time: number; duration: number; sound: Sound | null; id: string }
export type ReadoutUpdate = (input: ReadoutInput) => void;

// 画布坐标：宽 540、高 96。一道纹路画唱针前后共 1.6 秒，相邻两道隔一整圈。
const W = 540, H = 96, WINDOW = 1.6, RINGS = 7, GAP = 9, BASE = 90, SWING = 34;
// 响度按固定的时间格算好，画的时候只平移，纹路滚动才不会闪。
const BIN = 1 / 100, POINTS = Math.round(WINDOW / BIN);
const NONE = '—';
const rings = Array.from({ length: RINGS }, (_, i) => i - RINGS + 1);

// 整首歌每一格的响度（均方根）和其中最响的一格；同一段声音只算一次。
const loudness = new WeakMap<Sound, { rms: Float32Array; peak: number }>();
function measure(sound: Sound) {
  let found = loudness.get(sound);
  if (!found) {
    const span = sound.rate * BIN, rms = new Float32Array(Math.ceil(sound.samples.length / span));
    let peak = 0;
    for (let i = 0; i < rms.length; i++) {
      const start = Math.floor(i * span), end = Math.min(sound.samples.length, Math.floor((i + 1) * span));
      let sum = 0;
      for (let j = start; j < end; j++) sum += sound.samples[j] ** 2;
      rms[i] = Math.sqrt(sum / Math.max(1, end - start));
      peak = Math.max(peak, rms[i]);
    }
    found = { rms, peak };
    loudness.set(sound, found);
  }
  return found;
}

// 一圈纹路在 seconds 附近的线：起伏往两头收平，像一段拉直的槽。
function groove(sound: Sound | null, seconds: number, base: number) {
  if (!sound) return `M0 ${base}H${W}`;
  const { rms, peak } = measure(sound), center = seconds / BIN, first = Math.floor(center - POINTS / 2), step = W / POINTS;
  let path = `M0 ${base}`;
  for (let i = first; i <= first + POINTS + 1; i++) {
    const x = (i - center) * step + W / 2;
    if (x <= 0 || x >= W) continue;
    const level = ((rms[i - 1] ?? 0) + 2 * (rms[i] ?? 0) + (rms[i + 1] ?? 0)) / 4;
    path += `L${x.toFixed(1)} ${(base - rise(level, peak, x)).toFixed(1)}`;
  }
  return `${path}L${W} ${base}`;
}
const rise = (level: number, peak: number, x: number) => (level / (peak || 1)) ** .85 * Math.sin(x / W * Math.PI) ** 2 * SWING;

export function Readout({ bind }: { bind: MutableRefObject<ReadoutUpdate | null> }) {
  const t = useTranslator();
  const scope = useRef<HTMLDivElement>(null), lines = useRef<(SVGPathElement | null)[]>([]), tip = useRef<HTMLSpanElement>(null);
  const values = useRef<Record<'speed' | 'groove' | 'radius' | 'level' | 'time' | 'cat', HTMLElement | null>>({ speed: null, groove: null, radius: null, level: null, time: null, cat: null });

  useLayoutEffect(() => {
    const write = (key: keyof typeof values.current, text: string) => {
      const element = values.current[key];
      if (element && element.textContent !== text) element.textContent = text;
    };
    bind.current = ({ frame, time, duration, sound, id }) => {
      const onRecord = frame.radius !== null && !!id;
      const heard = onRecord ? sound : null;
      rings.forEach((ring, i) => lines.current[i]?.setAttribute('d', groove(heard, time + ring * REV_SECONDS, BASE + ring * GAP)));
      const now = heard ? measure(heard) : undefined, level = now?.rms[Math.floor(time / BIN)] ?? 0;
      if (tip.current) tip.current.style.top = `${((BASE - rise(level, now?.peak ?? 0, W / 2)) / H * 100).toFixed(2)}%`;
      if (scope.current) scope.current.toggleAttribute('data-lifted', !(onRecord && frame.down));
      write('speed', `${frame.rpm.toFixed(2)} rpm`);
      write('groove', onRecord ? `${(frame.speed * (frame.radius ?? 0) * 100).toFixed(1)} cm/s` : NONE);
      write('radius', onRecord ? `${((frame.radius ?? 0) * 1000).toFixed(1)} mm` : NONE);
      write('level', onRecord && sound ? `${Math.max(-60, 20 * Math.log10(level || 1e-6)).toFixed(1)} dB` : NONE);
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
        {rings.map((ring, i) => <path key={ring} ref={element => { lines.current[i] = element; }} data-now={ring === 0 || undefined} strokeOpacity={1 + ring * .13} d={`M0 ${BASE + ring * GAP}H${W}`} />)}
      </svg>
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
