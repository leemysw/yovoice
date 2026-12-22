import type { AlignedWord, Draft } from '../../shared/workbench';
import type { VocalActivity } from './lyric-align';
import { lyricTokens, type LyricRow } from './lyric-timing';

// 按旋律谱推算逐字歌词时间。YuE2 按谱演唱时一个音唱一个音节：先把每句歌词对到谱上一串人声音符，
// 再用音频里的人声片段校正每句实际起唱的位置，句内按音符的起拍和时值给每个字定时间，长音、切分和休止都保留下来。
// 谱上的绝对时间与实际演唱会慢慢错开，所以只用谱给句内节奏，每句的起点以音频为准。

// 谱面人声音符的起止秒数，来自 melody.inspect 的 vocalNotes。
export type ScoreNote = [number, number];

// 按谱演唱的版本才有可用的谱：YuE2 且没有关掉按谱生成，有歌词。
export function songScore(settings: Draft) {
  const mode = settings.modelOptions?.yue2?.cot;
  return settings.modelId.startsWith('yue2-') && mode !== 'off' && !settings.instrumental ? settings.abc?.trim() ?? '' : '';
}

// 两个音之间短于 breath 秒算连着唱，句子一般不从这里开始；长于 longRest 秒的休止多半是间奏，不在一句里面。
const breath = .1, longRest = 1.5;
// 对谱的代价：音数与音节数每差一个、跳过一个音、句子从连唱处开始或结束、句中有长休止。
const mismatchCost = .6, skipCost = .8, edgeSkipCost = .3, startCost = 1, endCost = .5, restCost = 1.5;
// 可信度门槛：平均每句代价不超过 maxCost，跳过的音不超过 maxSkipped。
const maxCost = 1.2, maxSkipped = .25;

const rowSyllables = (row: LyricRow) => Math.max(1, lyricTokens(row.text).reduce((sum, token) => sum + token.weight, 0));

// 把每个演唱行对到一段连续的音符 [from, to)：动态规划让每句的音数接近音节数，句子从休止后开始、在休止前结束，
// 句中少有长休止；谱里多出来的音（如哼唱、没写进歌词的段落）可以跳过。器乐行为 null。对不上时返回 null。
export function matchScore(rows: LyricRow[], notes: ScoreNote[]): ([number, number] | null)[] | null {
  const sung = rows.flatMap((row, index) => row.instrumental || !row.text ? [] : [index]);
  const n = notes.length, lines = sung.length;
  if (!lines || !n) return null;
  const gap = (k: number) => k <= 0 || k >= n ? Infinity : notes[k][0] - notes[k - 1][1];
  // longBefore[k]：前 k 个音之间的长休止个数，用来数一句里面有几处长休止。
  const longBefore = new Int32Array(n + 1);
  for (let k = 1; k <= n; k++) longBefore[k] = longBefore[k - 1] + (k < n && gap(k) > longRest ? 1 : 0);
  const syllables = sung.map(index => rowSyllables(rows[index]));
  // cost[i][j]：前 i 句已对好、用到第 j 个音时的最小代价；from 记下回溯用的上一状态。
  const cost = Array.from({ length: lines + 1 }, () => new Float64Array(n + 1).fill(Infinity));
  const from = Array.from({ length: lines + 1 }, () => new Int32Array(n + 1).fill(-1));
  cost[0][0] = 0;
  for (let i = 0; i <= lines; i++) {
    for (let j = 0; j <= n; j++) {
      const base = cost[i][j];
      if (!Number.isFinite(base)) continue;
      // 跳过一个音：歌词开始前和唱完后的多余音代价较低。
      if (j < n) {
        const value = base + (i === 0 || i === lines ? edgeSkipCost : skipCost);
        if (value < cost[i][j + 1]) { cost[i][j + 1] = value; from[i][j + 1] = -(j + 1); }
      }
      if (i === lines) continue;
      const count = syllables[i];
      for (let k = j + 1; k <= Math.min(n, j + 2 * count + 3); k++) {
        const value = base + mismatchCost * Math.abs(k - j - count)
          + (gap(j) < breath ? startCost : 0) + (gap(k) < breath ? endCost : 0)
          + restCost * (longBefore[k - 1] - longBefore[j]);
        if (value < cost[i + 1][k]) { cost[i + 1][k] = value; from[i + 1][k] = j; }
      }
    }
  }
  if (!Number.isFinite(cost[lines][n]) || cost[lines][n] / lines > maxCost) return null;
  const ranges: ([number, number] | null)[] = rows.map(() => null);
  let skipped = 0;
  for (let i = lines, j = n; i > 0 || j > 0;) {
    const previous = from[i][j];
    if (previous < 0) { skipped++; j--; continue; }
    ranges[sung[i - 1]] = [previous, j];
    i--; j = previous;
  }
  return skipped <= n * maxSkipped ? ranges : null;
}

// 校正句子起点：在预测位置附近找人声片段的开头。第一句前奏长短可能和谱有出入，找得远一些；
// 后面的句子从上一句的实际起点按谱推下一句，只在谱上有换气、附近确实有起唱处时挪过去，误差不会一句句累积。
function sungStarts(starts: number[], gaps: number[], activity?: VocalActivity) {
  const usable = activity && activity.separation >= .4 ? activity : undefined;
  const onsets: number[] = [];
  if (usable) usable.voiced.forEach((value, f) => { if (value && !usable.voiced[f - 1]) onsets.push(f * usable.step); });
  const nearest = (target: number, reach: number, after: number) => {
    let best: number | undefined;
    for (const t of onsets) if (t > after && Math.abs(t - target) <= reach && (best === undefined || Math.abs(t - target) < Math.abs(best - target))) best = t;
    return best;
  };
  const actual: number[] = [];
  starts.forEach((start, i) => {
    if (i === 0) { actual.push(nearest(start, 3, -1) ?? start); return; }
    const step = start - starts[i - 1], predicted = actual[i - 1] + step;
    const snapped = gaps[i] >= .12 ? nearest(predicted, Math.min(1.5, Math.max(.4, step * .45)), actual[i - 1] + .3) : undefined;
    actual.push(snapped ?? predicted);
  });
  return actual;
}

// 谱上时间与实际演唱的速度比：按各句起点做最小二乘拟合，只在 0.9~1.1 之间采用，句子太少时按 1。
function tempoScale(score: number[], actual: number[]) {
  if (score.length < 3) return 1;
  const mx = score.reduce((a, b) => a + b, 0) / score.length, my = actual.reduce((a, b) => a + b, 0) / actual.length;
  let sxy = 0, sxx = 0;
  score.forEach((x, i) => { sxy += (x - mx) * (actual[i] - my); sxx += (x - mx) ** 2; });
  const slope = sxx > 0 ? sxy / sxx : 1;
  return slope >= .9 && slope <= 1.1 ? slope : 1;
}

// 按谱推算整首的逐字时间，格式与对齐模型的结果相同，交给 alignedTimeline 排成歌词行。
// times 是播放页逐行校准的开始时间（行数对得上时作为每句起点），否则按音频校正谱上的起点。对不上谱时返回 null。
export function scoreWords(rows: LyricRow[], notes: ScoreNote[], activity?: VocalActivity, times?: number[]): AlignedWord[] | null {
  const ranges = matchScore(rows, notes);
  if (!ranges) return null;
  const sung = rows.flatMap((row, index) => ranges[index] ? [{ index, range: ranges[index] }] : []);
  const scoreStarts = sung.map(({ range }) => notes[range[0]][0]);
  const gaps = sung.map(({ range }) => range[0] > 0 ? notes[range[0]][0] - notes[range[0] - 1][1] : Infinity);
  const starts = times?.length === rows.length ? sung.map(({ index }) => times[index]) : sungStarts(scoreStarts, gaps, activity);
  const scale = tempoScale(scoreStarts, starts);
  const words: AlignedWord[] = [];
  sung.forEach(({ index, range: [from, to] }, i) => {
    const tokens = lyricTokens(rows[index].text), total = tokens.reduce((sum, token) => sum + token.weight, 0) || 1;
    const count = to - from, origin = notes[from][0], limit = starts[i + 1] ?? Infinity;
    const at = (seconds: number) => Math.min(limit, starts[i] + (seconds - origin) * scale);
    // 音节位置 p（0~count）在谱上的时间：落在音的中间按比例插值；正好在两个音之间时，开始算后一个音的起点，结束算前一个音的终点（不含休止）。
    const time = (p: number, end: boolean) => {
      const k = Math.floor(p), frac = p - k;
      if (end && frac < 1e-6 && k > 0) return notes[from + k - 1][1];
      const [start, stop] = notes[from + Math.min(k, count - 1)];
      return start + Math.min(1, k >= count ? 1 : frac) * (stop - start);
    };
    let weight = 0;
    for (const token of tokens) {
      const a = weight / total * count, b = (weight + token.weight) / total * count;
      weight += token.weight;
      const start = at(time(a, false));
      words.push({ word: token.text, start: Math.round(start * 1000) / 1000, end: Math.round(Math.max(start, at(time(b, true))) * 1000) / 1000 });
    }
  });
  return words;
}
