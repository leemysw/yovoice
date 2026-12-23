import { useEffect, type RefObject } from 'react';

// 底部播放条、时间轴此刻占的高度写进根元素的 --app-dock-height，右下角的 Ocho 入口据此停在它们上方，不盖住波形。
// 页面常驻挂载、隐藏的高度为 0，取其中最高的一个。
const heights = new Map<Element, number>();
const publish = () => document.documentElement.style.setProperty('--app-dock-height', `${Math.max(0, ...heights.values())}px`);

export function useDockClearance(ref: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const observer = new ResizeObserver(() => { heights.set(element, element.offsetHeight); publish(); });
    observer.observe(element);
    return () => { observer.disconnect(); heights.delete(element); publish(); };
  }, [ref]);
}
