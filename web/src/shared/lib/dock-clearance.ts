import { useEffect, type RefObject } from 'react';

// 底部播放条、时间轴此刻占的高度写进 --app-dock-height，右下角的 Ocho 入口据此停在它们上方，不盖住波形。
// 只写到用得着的元素上（followDock）：写在根元素会让整页重算样式，拖动调整时间轴高度时每一帧都要付一次。
// 页面常驻挂载、隐藏的高度为 0，取其中最高的一个。
const heights = new Map<Element, number>();
const followers = new Set<HTMLElement>();
const place = (follower: HTMLElement) => follower.style.setProperty('--app-dock-height', `${Math.max(0, ...heights.values())}px`);
const publish = () => followers.forEach(place);

export function useDockClearance(ref: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const observer = new ResizeObserver(() => { heights.set(element, element.offsetHeight); publish(); });
    observer.observe(element);
    return () => { observer.disconnect(); heights.delete(element); publish(); };
  }, [ref]);
}

/** 作为 ref 传给要停在播放条、时间轴上方的元素。 */
export function followDock(element: HTMLElement | null) {
  if (!element) return;
  followers.add(element); place(element);
  return () => { followers.delete(element); };
}
