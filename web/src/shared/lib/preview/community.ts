import type { CommunitySong, CommunitySongPage } from '../../workbench';
import { CallError } from '../call-error';
import { encodeWav } from '../sound';
import { preview } from './store';

// 预览里的社区音乐：几首固定的歌，试听是本机合成的一小段旋律（预览没有本机服务代理）。
// 喜欢与播放计数只记在内存里；「我的分享」是作者为 Preview 的歌，要先在设置里登录社区。

const SECONDS = 12;
let audioUrl = '';
// 一段 12 秒的短旋律：每半秒一个音，带一点衰减，听得出在放。
function previewAudio() {
  if (audioUrl) return audioUrl;
  const rate = 22050, buffer = new AudioBuffer({ length: rate * SECONDS, sampleRate: rate, numberOfChannels: 1 }), data = buffer.getChannelData(0);
  const notes = [0, 4, 7, 12, 7, 4, 2, 5, 9, 12, 9, 5];
  for (let i = 0; i < data.length; i++) {
    const at = i / rate, note = notes[Math.floor(at * 2) % notes.length], phase = at * 2 % 1;
    data[i] = Math.sin(2 * Math.PI * 330 * 2 ** (note / 12) * at) * 0.3 * Math.exp(-phase * 3);
  }
  audioUrl = URL.createObjectURL(encodeWav(buffer));
  return audioUrl;
}

const author = (id: string, nickname: string) => ({ id, nickname, avatar: '' });
const day = (n: number) => new Date(Date.UTC(2026, 10, 20 - n, 8)).toISOString();
const song = (id: number, title: string, tags: string[], plays: number, likes: number, who = author('u1', '小满'), extra: Partial<CommunitySong> = {}): CommunitySong => ({
  id: `0190a000-0000-7000-8000-${String(id).padStart(12, '0')}`, kind: 'song', status: 'published', title, description: '', tags, language: 'zh', model: 'ace-step-1.5-turbo', license: 'nc',
  duration: SECONDS, gene: '', cover_seed: '', lyric_lines: 0, like_count: likes, play_count: plays, use_count: 0, published_at: day(id), created_at: day(id), author: who, audio: '', ...extra,
});
const words = (text: string, start: number, end: number) => [...text].map((char, i, all) => ({ text: char, start: start + (end - start) * i / all.length, end: start + (end - start) * (i + 1) / all.length }));
const songs: CommunitySong[] = [
  song(1, '晚风停在窗台', ['city pop', 'piano'], 128, 12, undefined, {
    description: '下班路上写的，副歌想要一点海风的感觉。', lyric_lines: 4,
    lyrics: [
      { start: 0.5, end: 3, text: '晚风停在窗台', words: words('晚风停在窗台', 0.5, 3) },
      { start: 3.5, end: 6, text: '灯一盏盏亮起来', words: words('灯一盏盏亮起来', 3.5, 6) },
      { start: 6.5, end: 9, text: '我把今天折好', words: words('我把今天折好', 6.5, 9) },
      { start: 9.5, end: 11.5, text: '放进口袋' },
    ],
  }),
  song(2, 'Neon Rain', ['synthwave'], 342, 40, author('u2', 'Kai')),
  song(3, '山那边的歌', ['folk', 'guitar'], 56, 3, author('u3', '阿禾')),
  song(4, 'Lo-fi Morning', ['lo-fi', 'piano'], 210, 18, author('preview', 'Preview')),
  song(5, '旧唱片', ['jazz'], 97, 9, author('u2', 'Kai')),
  song(6, 'Summer Line', ['city pop'], 15, 1, author('preview', 'Preview')),
  // 再补一些别人的歌，凑满一页（服务端每页 24 首），唱片架看起来和真的一样。
  ...([
    ['雨后的公交站', ['indie'], 88, 7, author('u4', '青柠')], ['Paper Planes', ['pop'], 156, 14, author('u5', 'Mio')],
    ['外婆的厨房', ['folk'], 43, 5, author('u3', '阿禾')], ['Midnight Drive', ['synthwave'], 274, 22, author('u2', 'Kai')],
    ['海盐汽水', ['city pop'], 131, 11, author('u1', '小满')], ['Slow Tide', ['ambient'], 37, 2, author('u6', 'Noa')],
    ['十七岁的夏天', ['pop', 'guitar'], 189, 16, author('u4', '青柠')], ['Cassette Heart', ['lo-fi'], 102, 8, author('u5', 'Mio')],
    ['北方的雪', ['ballad'], 64, 4, author('u7', '老周')], ['Golden Hour', ['jazz'], 118, 10, author('u6', 'Noa')],
    ['猫在打盹', ['lo-fi'], 75, 6, author('u1', '小满')], ['Satellite', ['electronic'], 221, 19, author('u8', 'Rin')],
    ['渡口', ['folk'], 29, 2, author('u7', '老周')], ['Velvet Night', ['r&b'], 143, 12, author('u8', 'Rin')],
    ['晴天便利店', ['indie', 'guitar'], 52, 3, author('u4', '青柠')], ['Echoes', ['ambient'], 21, 1, author('u6', 'Noa')],
    ['小城故事多', ['ballad'], 69, 5, author('u7', '老周')], ['Blue Hour', ['jazz', 'r&b'], 94, 7, author('u5', 'Mio')],
  ] as const).map(([title, tags, plays, likes, who], index) => song(7 + index, title, [...tags], plays, likes, who)),
];
const liked = new Set<string>();

const find = (id: string) => {
  const item = songs.find(entry => entry.id === id);
  if (!item) throw new CallError('@yovoice.error.requestInvalid');
  return item;
};
// 列表不带歌词，和服务端一样只给行数。
const listed = (item: CommunitySong): CommunitySong => ({ ...item, lyrics: undefined, audio: previewAudio() });

export function previewCommunitySongs(input: { sort?: string; tag?: string; search?: string; page?: number; mine?: boolean }): CommunitySongPage {
  if (input.mine && !preview().community?.account) throw new CallError('@yovoice.community.loginRequired');
  const search = (input.search ?? '').trim().toLowerCase();
  const items = songs.filter(item => (!input.mine || item.author.id === 'preview') && (!input.tag || item.tags?.includes(input.tag))
    && (!search || [item.title, item.description, item.author.nickname].some(text => text.toLowerCase().includes(search))));
  if (input.sort === 'hot') items.sort((a, b) => b.play_count - a.play_count);
  const page = Math.max(1, input.page ?? 1), size = 24;
  return { items: items.slice((page - 1) * size, page * size).map(listed), total: items.length };
}

export const previewCommunitySong = (id: string): CommunitySong => ({ ...find(id), audio: previewAudio() });

export function previewCommunityLike(id: string, on: boolean): number {
  const item = find(id);
  if (on !== liked.has(id)) { item.like_count += on ? 1 : -1; if (on) liked.add(id); else liked.delete(id); }
  return item.like_count;
}

export const previewCommunityLikes = () => [...liked];

export function previewCommunityPlayed(id: string) {
  find(id).play_count++;
  return true;
}
