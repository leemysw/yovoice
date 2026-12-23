import { AudioWaveform, BookHeadphones, FileMusic, Mic, Music } from 'lucide-react';

/** 五种作品各自的图标：侧栏导航、最近作品、新建菜单和开场画面共用，同一种作品到处长一样。 */
export const projectIcons = { text: Mic, story: BookHeadphones, music: Music, score: FileMusic, sfx: AudioWaveform } as const;
