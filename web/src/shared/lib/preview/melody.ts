import type { MelodyInspection, ScoreNote } from '../../workbench';
import { CallError } from '../call-error';

// 预览端的 ABC 谱读取：只解析谱头（Q/M/L/K）和 V:Vocal 声部的音符，算出小节数、时长与人声旋律；完整校验在 Go 中。
export function previewInspectMelody(abc: string): MelodyInspection {
  const header = (field: string) => new RegExp(`^${field}:\\s*(.+)$`, 'm').exec(abc)?.[1].trim() ?? '';
  const tempo = Number(/=(\d+)/.exec(header('Q'))?.[1]), meter = header('M').split('/').map(Number), unit = Number(header('L').split('/')[1]);
  if (!(tempo > 0) || meter.length !== 2 || !(unit > 0)) return { issue: { code: 'header', detail: '' } };
  const lines = abc.split('\n'), notes: ScoreNote[] = [], vocalNotes: [number, number][] = [];
  const steps: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }, beatUnits = unit / meter[1];
  let bars = 0, chords = false, position = 0;
  const sections: { name: string; bar: number }[] = [];
  for (let i = 0; i < lines.length; i++) {
    if (lines[i].startsWith('%')) sections.push({ name: lines[i].slice(1).trim(), bar: bars + 1 });
    if (!/^V:\s*Vocal\s*$/.test(lines[i]) || !lines[i + 1]) continue;
    const music = lines[i + 1];
    chords ||= music.includes('"');
    for (const m of music.replace(/"[^"]*"/g, '').matchAll(/(\|)|([_^=]*)([A-Ga-gzZ])([,']*)(\d*)/g)) {
      if (m[1]) { bars++; position = bars * meter[0]; continue; }
      const length = (Number(m[5]) || 1) / beatUnits;
      if (m[3] === 'Z') { bars += (Number(m[5]) || 1) - 1; continue; }
      if (m[3] !== 'z') {
        const accidental = m[2].includes('^') ? 1 : m[2].includes('_') ? -1 : 0;
        const pitch = 60 + steps[m[3].toUpperCase()] + accidental + (m[3] === m[3].toLowerCase() ? 12 : 0) + [...m[4]].reduce((n, c) => n + (c === ',' ? -12 : 12), 0);
        notes.push({ bar: Math.floor(position / meter[0]) + 1, beat: position % meter[0] + 1, length, pitch, velocity: 90 });
        // 预览只按 x/4 拍号换算秒数，不处理连音线。
        vocalNotes.push([position * 60 / tempo, (position + length) * 60 / tempo]);
      }
      position += length;
    }
  }
  if (!bars) return { issue: { code: 'group', detail: '' } };
  const score = { tempo, timeSignature: [meter[0], meter[1]] as [number, number], tracks: [{ id: 'vocal', name: 'Vocal', role: 'melody' as const, program: 53, notes }] };
  const barStarts = Array.from({ length: bars }, (_, bar) => bar * meter[0] * 60 / tempo);
  return { tempo, meter: [meter[0], meter[1]], key: header('K'), bars, seconds: bars * meter[0] * 60 / tempo, chords, score, vocalNotes, sections, barStarts };
}

// 预览没有模型：重写选中的小节时把人声的音逐个换成后面的音级，节奏不变，第 take 版换 take 个。
export function previewRewriteMelody(abc: string, from: number, to: number, take: number): string {
  const letters = 'CDEFGAB';
  let bar = 0, vocal = false;
  return abc.split('\n').map(line => {
    if (line.startsWith('V:')) { vocal = /^V:\s*Vocal\s*$/.test(line); return line; }
    if (!vocal || !line.endsWith('|')) return line;
    return line.slice(0, -1).split('|').map(music => {
      bar += Number(/^Z(\d)$/.exec(music)?.[1] ?? 1);
      return bar < from || bar > to ? music : music.replace(/"[^"]*"|[A-Ga-g]/g, token => {
        if (token.length > 1) return token;
        const next = letters[(letters.indexOf(token.toUpperCase()) + take) % 7];
        return token === token.toLowerCase() ? next.toLowerCase() : next;
      });
    }).join('|') + '|';
  }).join('\n');
}

// 预览端的 ABC 改写只做文本替换：去和弦、改速度；op 或 tempo 不合法时按请求无效报错。
export function previewTransformMelody(abc: string, op: string, tempo: number): string {
  if (op === 'stripChords') return abc.split('\n').map(line => /^[A-Za-z]:|^%/.test(line) ? line : line.replace(/"[^"]*"/g, '')).join('\n');
  // 转器乐谱、移八度、移调与和弦同步的事件级改写只在 Go 中；预览原样返回。
  if (op === 'instrumental' || op === 'octave' || op === 'transpose' || op === 'syncChords') return abc;
  if (op === 'tempo' && tempo >= 30 && tempo <= 300) return abc.replace(/^Q:.*$/m, `Q:1/4=${tempo}`);
  throw new CallError('@yovoice.error.requestInvalid');
}
