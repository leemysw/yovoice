import type { ReactNode } from 'react';
import { AudioWaveform, Bell, Guitar, KeyboardMusic, MicVocal, Orbit, Piano, Waves, type LucideIcon } from 'lucide-react';

// lucide 里没有的弦乐、铜管、木管：同样 24 格、圆头描边，和其他图标一个粗细。
const drawn = {
  strings: <><path d="m21 3-9.5 9.5" /><path d="m18.5 2.5 3 3" /><path d="M13.4 8.6c-1.6-1.3-4-1-5.2.5-1 1.3-.6 2.4-2 3-2.3.9-3.7 3-3 5.300a4.6 4.6 0 0 0 3.4 3.400c2.3.7 4.4-.7 5.3-3 .6-1.4 1.7-1 3-2 1.5-1.2 1.8-3.6.5-5.2" /><path d="m7 14 3 3" /></>,
  brass: <><path d="M2 10h12c3 0 5-1.5 7-4v12c-2-2.5-4-4-7-4H6a3 3 0 0 0 0 6h7a3 3 0 0 0 3-3v-3" /><path d="M8 6v4" /><path d="M11 6v4" /></>,
  winds: <><path d="m3.5 18 13-13a2.1 2.1 0 0 1 3 0 2.1 2.1 0 0 1 0 3l-13 13a2.1 2.1 0 0 1-3 0 2.1 2.1 0 0 1 0-3Z" /><path d="M10 14.500v.01" /><path d="M12.5 12v.01" /><path d="M15 9.500v.01" /></>,
} satisfies Record<string, ReactNode>;

// General MIDI 按 8 个一组分乐器族；民族乐器组里弦管混排，单独列出。
const families: (LucideIcon | keyof typeof drawn)[] = [Piano, Bell, KeyboardMusic, Guitar, Guitar, 'strings', 'strings', 'brass', 'winds', 'winds', AudioWaveform, Waves, Orbit, Guitar, Bell, AudioWaveform];
const exceptions: Record<number, LucideIcon | keyof typeof drawn> = { 52: MicVocal, 53: MicVocal, 54: MicVocal, 85: MicVocal, 91: MicVocal, 108: Bell, 109: 'winds', 110: 'strings', 111: 'winds' };

/** 声部的乐器图标：按 General MIDI 音色编号取乐器族，悬停显示音色名。 */
export function InstrumentIcon({ program, name }: { program: number; name: string }) {
  const icon = exceptions[program] ?? families[program >> 3] ?? Piano;
  if (typeof icon !== 'string') { const Icon = icon; return <Icon size={14} role="img" aria-label={name}><title>{name}</title></Icon>; }
  return <svg width={14} height={14} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" role="img" aria-label={name}><title>{name}</title>{drawn[icon]}</svg>;
}
