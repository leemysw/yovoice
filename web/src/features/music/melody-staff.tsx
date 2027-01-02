import { useEffect, useRef, useState } from 'react';
import { VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import type { NoteTimingEvent } from 'abcjs';
import { reducedMotion } from '../../shared/lib/motion';

// 五线谱视图：用 abcjs 按 ABC 谱面排版，人声与伴奏两行成组、和弦标在人声上方；abcjs 按需加载，不进首屏包。
// 试听时按播放时间高亮正在响的音符，并在谱面框内滚动跟随；点音符跳到对应时间。
// picked 是选中的小节在谱上的起止秒数，这一段的音符用强调色标出并滚到能看见的地方。
// abcjs 没取到（离线、更新后旧文件已不在）或排版出错时，谱面框里说明无法渲染，其余视图照常。
export function MelodyStaff({ abc, label, time, active, picked, seek }: {
  abc: string; label: string; time: number; active: boolean; picked?: [number, number]; seek: (seconds: number) => void;
}) {
  const t = useTranslator();
  const box = useRef<HTMLDivElement>(null);
  const host = useRef<HTMLDivElement>(null);
  const timings = useRef<NoteTimingEvent[]>([]);
  const lit = useRef<Element[]>([]);
  const seekRef = useRef(seek);
  const [failed, setFailed] = useState(false);
  // 每次排好版加一，选中的小节据此重新标上。
  const [drawn, setDrawn] = useState(0);
  useEffect(() => { seekRef.current = seek; });

  useEffect(() => {
    let live = true, observer: ResizeObserver | undefined;
    // 编辑谱面时稍等再排版，避免每个字符都重排整页。
    const timer = setTimeout(() => {
      import('abcjs').then(({ default: abcjs }) => {
        if (!live || !host.current) return;
        const element = host.current;
        const render = (staffwidth: number) => abcjs.renderAbc(element, abc, {
          responsive: 'resize', add_classes: true, paddingtop: 0, paddingbottom: 0, paddingleft: 0, paddingright: 0, foregroundColor: 'currentColor', staffwidth,
          clickListener: clicked => {
            // 按谱面字符位置找到这个音符在时间表里的第一次出现。
            const event = timings.current.find(item => item.startChar === clicked.startChar);
            if (event) seekRef.current(event.milliseconds / 1000);
          },
        });
        // 一行音符太密时 abcjs 会把行尾音符排到谱线外面；量出超出的比例，加宽排版宽度重排，整页按比例缩小放进框里。
        // 谱面不可见时量不出尺寸，等它显示出来（尺寸变化）再量一次。
        let width = 740, [tune] = render(width);
        const fit = () => {
          for (let pass = 0; pass < 3; pass++) {
            const svg = element.querySelector('svg');
            if (!svg) return;
            const box = svg.getBoundingClientRect();
            if (!(box.width > 0)) return;
            // 谱线和小节线本来就画到边上，只看音符、符杠、休止符和文字。
            const marks = [...svg.querySelectorAll('path, text')].filter(item => !/abcjs-(staff|top-line|bar)\b/.test(`${item.getAttribute('class') ?? ''} ${item.parentElement?.getAttribute('class') ?? ''}`));
            const right = Math.max(...marks.map(item => item.getBoundingClientRect().right));
            if (right <= box.right + 1) return;
            width = Math.ceil(width * ((right - box.left) / box.width) * 1.03);
            [tune] = render(width);
            timings.current = tune ? new abcjs.TimingCallbacks(tune, {}).noteTimings.filter(event => event.type === 'event' && event.elements?.length) : [];
          }
        };
        fit();
        observer?.disconnect();
        observer = new ResizeObserver(fit);
        observer.observe(element);
        lit.current = [];
        // 只取音符时间表，不启动 abcjs 自己的计时器，进度以试听音频为准。
        timings.current = tune ? new abcjs.TimingCallbacks(tune, {}).noteTimings.filter(event => event.type === 'event' && event.elements?.length) : [];
        setFailed(false); setDrawn(count => count + 1);
      }, () => { if (live) setFailed(true); }).catch(() => { if (live) setFailed(true); });
    }, 150);
    return () => { live = false; clearTimeout(timer); observer?.disconnect(); };
  }, [abc]);

  const from = picked?.[0], to = picked?.[1];
  useEffect(() => {
    if (from === undefined || to === undefined) return;
    // 半个三十二分音符以内的误差算在边界上。
    const slack = 20, elements = timings.current.filter(event => event.milliseconds >= from * 1000 - slack && event.milliseconds < to * 1000 - slack).flatMap(event => (event.elements ?? []).flat());
    const frame = box.current, first = elements[0];
    // 符杠不在音符时间表里，按同一行、同一小节、同一声部的类名找到。
    const beams = new Set(elements.map(element => ['abcjs-beam-elem', ...(element.getAttribute('class') ?? '').match(/\babcjs-[lmv]\d+/g) ?? []].map(name => `.${name}`).join('')));
    if (beams.size) elements.push(...host.current?.querySelectorAll<HTMLElement>([...beams].join()) ?? []);
    elements.forEach(element => element.classList.add('melody-note-picked'));
    if (frame && first) {
      const top = first.getBoundingClientRect().top - frame.getBoundingClientRect().top;
      if (top < 0 || top > frame.clientHeight * 0.75) frame.scrollTo({ top: frame.scrollTop + top - frame.clientHeight / 3, behavior: reducedMotion() ? 'auto' : 'smooth' });
    }
    return () => elements.forEach(element => element.classList.remove('melody-note-picked'));
  }, [from, to, drawn]);

  useEffect(() => {
    lit.current.forEach(element => element.classList.remove('melody-note-playing'));
    lit.current = [];
    if (!active) return;
    const ms = time * 1000;
    const events = timings.current;
    // 二分找到最后一个已开始的音符事件。
    let low = 0, high = events.length - 1, found = -1;
    while (low <= high) {
      const mid = (low + high) >> 1;
      if (events[mid].milliseconds <= ms) { found = mid; low = mid + 1; } else high = mid - 1;
    }
    if (found < 0) return;
    const elements = (events[found].elements ?? []).flat();
    elements.forEach(element => element.classList.add('melody-note-playing'));
    lit.current = elements;
    // 只在谱面框内滚动，不带动整页。
    const frame = box.current, first = elements[0];
    if (!frame || !first) return;
    const top = first.getBoundingClientRect().top - frame.getBoundingClientRect().top;
    if (top < 0 || top > frame.clientHeight * 0.75) frame.scrollTo({ top: frame.scrollTop + top - frame.clientHeight / 3, behavior: 'smooth' });
  }, [time, active]);

  return <VStack ref={box} className="melody-staff" gap={0} role="img" aria-label={label}>
    {failed ? <p className="muted" role="alert">{t('@yovoice.melody.staffFailed')}</p> : null}
    <div ref={host} />
  </VStack>;
}
