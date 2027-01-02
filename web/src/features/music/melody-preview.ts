import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { call, mediaUrl, releaseMediaUrl } from '../../shared/lib/client';

export type PreviewStatus = 'idle' | 'rendering' | 'playing' | 'paused';

// 旋律谱试听：用音色库把谱渲染成音频，在谱面里自己播放，不占用底部的歌曲播放器。
// 同一份谱、同一种音色只渲染一次；播放中换音色会从当前位置接着播。
// 谱改了就停止并丢掉旧的试听。播放时暂停页面上其他正在播放的音频。
// 也可以只听一段：从 from 播到 to 就停，在这段里再按一次是暂停。
// 渲染是异步的：谱改了或组件卸载后才回来的结果直接丢弃，不会冒出一段停不下来的声音；音频地址用完释放。
export function useMelodyPreview(abc: string, program: number | undefined, onError: (e: unknown) => void) {
  const audio = useRef<HTMLAudioElement | null>(null);
  const url = useRef('');
  // 每次渲染请求的序号：停止后序号前进，之前还没回来的请求作废。
  const seq = useRef(0);
  const [status, setStatus] = useState<PreviewStatus>('idle');
  const [time, setTime] = useState(0);
  // 只听一段时停下来的位置；整首试听时为空。
  const until = useRef<number | undefined>(undefined);
  const [passage, setPassage] = useState(false);

  const stop = () => {
    seq.current++;
    audio.current?.pause();
    audio.current = null;
    if (url.current) { releaseMediaUrl(url.current); url.current = ''; }
    setStatus('idle'); setTime(0);
  };
  useEffect(() => stop, [abc]);

  const start = (element: HTMLAudioElement) => {
    document.querySelectorAll('audio').forEach(other => { if (other !== element) other.pause(); });
    void element.play().catch(onError);
  };
  const limit = (to?: number) => { until.current = to; setPassage(to !== undefined); };
  const playPassage = async (from: number, to: number) => {
    const element = audio.current;
    if (element && !element.paused && until.current === to) { element.pause(); return; }
    limit(to);
    if (!element) { await render(from); return; }
    element.currentTime = from; setTime(from);
    start(element);
  };
  const toggle = async () => {
    const element = audio.current;
    limit();
    if (element) {
      if (element.paused) start(element); else element.pause();
      return;
    }
    await render(0);
  };
  const render = async (from: number) => {
    const token = ++seq.current;
    setStatus('rendering'); setTime(from);
    try {
      const { fileName } = await call<{ fileName: string }>('melody.listen', { abc, program });
      if (token !== seq.current) return;
      const source = await mediaUrl('outputs', fileName);
      if (token !== seq.current) { releaseMediaUrl(source); return; }
      const next = new Audio(source);
      // 播放时逐帧读取进度，音符高亮比 timeupdate 更跟手；变化不足 50ms 不重绘。
      let last = -1;
      const tick = () => {
        if (Math.abs(next.currentTime - last) >= 0.05) { last = next.currentTime; setTime(last); }
        if (!next.paused) requestAnimationFrame(tick);
      };
      next.ontimeupdate = () => { if (until.current !== undefined && next.currentTime >= until.current) next.pause(); };
      next.onplay = () => { setStatus('playing'); requestAnimationFrame(tick); };
      next.onpause = () => setStatus(next.ended ? 'idle' : 'paused');
      next.onended = () => { setStatus('idle'); setTime(0); next.currentTime = 0; };
      audio.current = next; url.current = source;
      if (from) next.currentTime = from;
      start(next);
    } catch (e) {
      if (token !== seq.current) return;
      setStatus('idle'); onError(e);
    }
  };
  // 换音色：正在播放就按新音色重新渲染、从原来的位置接着播；没在播放时丢掉旧的，下次试听再渲染。
  const revoice = useEffectEvent(() => {
    const from = status === 'playing' ? time : undefined, waiting = status === 'rendering';
    stop();
    if (from !== undefined || waiting) void render(from ?? 0);
  });
  const voiced = useRef(program);
  useEffect(() => { if (voiced.current !== program) { voiced.current = program; revoice(); } }, [program]);
  const seek = (seconds: number) => {
    const element = audio.current;
    if (!element) return;
    element.currentTime = seconds; setTime(seconds);
  };
  return { status, time, audio, passage, toggle, playPassage, seek };
}
