import { useEffect, useRef } from 'react';
import { useThemeColors } from '../../shared/theme/themes';
import { resamplePeaks } from './waveform';

const step = 5, line = 2.2, dot = 1.75, dotGap = 4;

// 单轨波形：上半是声音的线条，下半是圆点组成的倒影；播过的部分上色，没播的用淡墨。铺满一屏，不缩放。
export function WaveformArt({ peaks, progress, tint }: { peaks: number[]; progress: number; tint?: readonly [string, string] }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const { ink, highlight } = useThemeColors();
  const [from, to] = tint ?? [highlight, highlight];
  useEffect(() => {
    const element = canvas.current, context = element?.getContext('2d');
    if (!element || !context) return;
    const draw = () => {
      const width = element.clientWidth, height = element.clientHeight, scale = window.devicePixelRatio || 1;
      if (!width || !height) return;
      element.width = Math.round(width * scale); element.height = Math.round(height * scale);
      context.scale(scale, scale); context.lineCap = 'round'; context.lineWidth = line;
      const base = Math.round(height * .55), played = width * progress;
      // 以最响处为满高；近乎无声的录音不放大成一片响声。
      const levels = resamplePeaks(peaks, Math.floor(width / step)), loudest = Math.max(.05, ...levels);
      const color = context.createLinearGradient(0, 0, Math.max(1, played), 0);
      color.addColorStop(0, from); color.addColorStop(1, to);
      levels.forEach((level, i) => {
        const x = i * step + step / 2, on = x < played, up = Math.max(line, (level / loudest) ** 1.8 * (base - dotGap));
        context.strokeStyle = context.fillStyle = on ? color : ink;
        context.globalAlpha = on ? 1 : .26;
        context.beginPath(); context.moveTo(x, base - 1.6); context.lineTo(x, base - up); context.stroke();
        for (let y = dotGap; y < up * .85 + 2; y += dotGap) {
          const near = 1 - y / (up * .85 + 6);
          context.globalAlpha = (on ? 1 : .42) * (.5 + .5 * near);
          context.beginPath(); context.arc(x, base + y, Math.max(.4, dot * near), 0, Math.PI * 2); context.fill();
        }
      });
    };
    draw();
    const observer = new ResizeObserver(draw);
    observer.observe(element);
    return () => observer.disconnect();
  }, [peaks, progress, from, to, ink]);
  return <canvas ref={canvas} className="waveform-art" aria-hidden="true" />;
}
