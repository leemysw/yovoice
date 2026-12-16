// 歌词节拍尺：同一种段落（主歌、副歌……）通常唱同一段旋律，每行的音节数应当相近。
// 某一行比同段其他行长出一截时，模型只能把多出的字挤进同样的拍子里，唱出来会赶、会糊。这里把这样的行挑出来提醒。
import { stripNotes, syllables } from './lyric-timing';

export interface MeterIssue { line: number; text: string; syllables: number; typical: number }

// 段落名去掉编号与补充说明：[Verse 2]、[verse - soft]、[Chorus: 合唱] 都并到同一组。
function sectionKey(tag: string) {
  return tag.slice(1, -1).split(/[:：\-–—(（]/)[0].replace(/\d+/g, '').trim().toLowerCase();
}

// 同组至少三行才比较；比中位数多出 max(3, 35%) 个音节算偏长。只看偏长：短行可以拖长音，长行没处放。
export function lyricMeter(lyrics: string): MeterIssue[] {
  const groups = new Map<string, { line: number; text: string; syllables: number }[]>();
  let section = '', depth = 0;
  lyrics.split('\n').forEach((raw, line) => {
    const trimmed = raw.trim();
    if (!depth && /^\[[^\]]*\]$/.test(trimmed)) { section = sectionKey(trimmed); return; }
    const stripped = stripNotes(trimmed, depth);
    depth = stripped.depth;
    const count = syllables(stripped.text);
    if (!count) return;
    const group = groups.get(section) ?? [];
    group.push({ line, text: stripped.text, syllables: count });
    groups.set(section, group);
  });
  const issues: MeterIssue[] = [];
  for (const group of groups.values()) {
    if (group.length < 3) continue;
    const sorted = group.map(item => item.syllables).sort((a, b) => a - b);
    const typical = sorted[Math.floor((sorted.length - 1) / 2)];
    const limit = typical + Math.max(3, Math.ceil(typical * 0.35));
    for (const item of group) if (item.syllables >= limit) issues.push({ ...item, typical });
  }
  return issues.sort((a, b) => a.line - b.line);
}

// 文本第 line 行（从 0 数）的起止位置，点提醒时选中那一行。
export function lineRange(text: string, line: number) {
  let start = 0;
  for (let i = 0; i < line; i++) start = text.indexOf('\n', start) + 1;
  const end = text.indexOf('\n', start);
  return { start, end: end < 0 ? text.length : end };
}
