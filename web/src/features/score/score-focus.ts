import { useSyncExternalStore } from 'react';

// 指针停在哪个声部上：底部轨道区写入，全曲图景读取，把这个声部单独衬出来。两处分属编辑区和底部面板，用模块内的小状态相连，不必经过整个工作台重渲染。
let focused: string | undefined;
const listeners = new Set<() => void>();

export function focusTrack(id: string | undefined) {
  if (focused === id) return;
  focused = id;
  listeners.forEach(listener => listener());
}

export const useFocusedTrack = () => useSyncExternalStore(listener => { listeners.add(listener); return () => { listeners.delete(listener); }; }, () => focused);
