import { useLayoutEffect, useRef, type KeyboardEventHandler, type ReactNode, type RefObject } from 'react';
import { VStack } from '@astryxdesign/core/Layout';
import { ResizeHandle, percent, useResizable } from '@astryxdesign/core/Resizable';
import { pixel } from '@astryxdesign/core/Resizable/utils';
import { useDockClearance } from '../../shared/lib/dock-clearance';

// 上限与样式里的 max-height: 60vh 一致，否则矮窗口里高度会涨到看不见的地方，往回拖要先空走一段才动。
const viewport = { get current() { return document.documentElement; } };
const maxSize = percent(60, { max: pixel(600) });

// 多轨时间线的外框：上边缘可拖动调整高度，高度记在本机。高度只存在这里，拖动时只重绘外框，不重新渲染里面的片段。
export function AudioPanel({ ref, hasTrack, resizeLabel, onKeyDown, children }: {
  ref: RefObject<HTMLElement | null>; hasTrack: boolean; resizeLabel: string; onKeyDown: KeyboardEventHandler; children: ReactNode;
}) {
  const minSize = hasTrack ? 132 : 100;
  const { size, resize, props } = useResizable({ direction: 'vertical', defaultSize: minSize, minSize, maxSize, containerRef: viewport, autoSaveId: 'audio-multitrack-height' });
  const previousMin = useRef(minSize);
  useLayoutEffect(() => {
    // 删除最后一轨时收回行高，手动拉大的面板保留原高度。
    if (minSize < previousMin.current && size <= previousMin.current) resize(minSize);
    previousMin.current = minSize;
  }, [minSize, size, resize]);
  useDockClearance(ref);
  // tabIndex=-1：点时间线空白处时焦点落到时间线上，只在时间线里响应的快捷键随即可用。
  return <VStack as="footer" ref={ref} tabIndex={-1} className="multitrack audio-panel" gap={0} style={{ height: size }} onKeyDown={onKeyDown}>
    <ResizeHandle label={resizeLabel} direction="vertical" pillPlacement="center" isReversed resizable={props} />
    {children}
  </VStack>;
}
