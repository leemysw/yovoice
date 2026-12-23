import { useLayoutEffect, useRef } from 'react';
import { paintScene, type SceneInput } from '../lib/scene';
import { useThemeColors } from '../theme/themes';

// 一幅静态的小景（data-scene 记着画没画出来，样式据此淡入或退回原来的样子）：大小、主题或内容变化时重画，隐藏时不画、显示出来再补。纯装饰，不进无障碍树。
export function SceneCanvas({ className, shader, count, time, points }: Pick<SceneInput, 'shader' | 'count' | 'time' | 'points'> & { className: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const { dark, paper } = useThemeColors();
  // 换主题带视图过渡，要在过渡截取新画面之前画好，所以用布局副作用。
  useLayoutEffect(() => {
    const element = canvas.current;
    if (!element) return;
    let retry = 0, size = '';
    const draw = () => {
      clearTimeout(retry);
      const result = paintScene(element, { shader, count, time, points, dark, paper });
      element.dataset.scene = result;
      if (result === 'compiling') retry = window.setTimeout(draw, 40);
    };
    const resized = () => {
      const next = `${element.clientWidth}x${element.clientHeight}`;
      if (next !== size) { size = next; draw(); }
    };
    resized();
    const observer = new ResizeObserver(resized);
    observer.observe(element);
    return () => { clearTimeout(retry); observer.disconnect(); };
  }, [shader, count, time, points, dark, paper]);
  return <canvas ref={canvas} className={className} aria-hidden="true" />;
}
