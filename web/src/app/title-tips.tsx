import { useEffect, useRef, useState } from 'react';
import { Tooltip } from '@astryxdesign/core/Tooltip';

const showDelay = 500;

type Tip = { key: number; text: string; open: boolean };

// 元素自带的 title 会弹出系统提示框（Windows 上是方角、系统字体的原生样式），和界面不搭。
// 这里在指针悬停时暂时取下 title，改用与按钮提示一致的应用提示气泡；指针离开后原样放回，
// 可访问名称与动态更新的 title（如播放/暂停切换）都不受影响。
export function TitleTips() {
  const anchor = useRef<HTMLElement | null>(null);
  const [tip, setTip] = useState<Tip | null>(null);
  useEffect(() => {
    let target: HTMLElement | null = null;
    let text = '';
    let labelled = false;
    let timer = 0;
    let key = 0;
    const watcher = new MutationObserver(() => {
      // 悬停期间界面改了 title：记下新文字并再次取下，避免系统提示冒出来。
      if (!target?.hasAttribute('title')) return;
      text = target.getAttribute('title') ?? '';
      target.removeAttribute('title');
      if (labelled) target.setAttribute('aria-label', text);
      setTip(current => current ? { ...current, text } : current);
    });
    const release = () => {
      window.clearTimeout(timer);
      watcher.disconnect();
      if (target) {
        if (!target.hasAttribute('title')) target.setAttribute('title', text);
        if (labelled) target.removeAttribute('aria-label');
      }
      target = null; anchor.current = null; labelled = false;
      setTip(null);
    };
    const hide = () => { window.clearTimeout(timer); setTip(current => current?.open ? { ...current, open: false } : current); };
    const over = (event: PointerEvent) => {
      if (event.pointerType === 'touch' || !(event.target instanceof Element)) return;
      const found = event.target.closest<HTMLElement>('[title]');
      const element = found && found.getAttribute('title')?.trim() ? found : null;
      // 仍在当前元素内部移动且没有碰到更里层的 title，保持现状。
      if (target && target.contains(event.target) && !(element && element !== target && target.contains(element))) return;
      release();
      if (!element || element.closest('[role="tooltip"]')) return;
      target = element;
      text = element.getAttribute('title') ?? '';
      element.removeAttribute('title');
      // title 是图标按钮的可访问名称时，悬停期间改由 aria-label 顶上。
      if (!element.hasAttribute('aria-label') && !element.hasAttribute('aria-labelledby') && !element.textContent?.trim()) {
        element.setAttribute('aria-label', text);
        labelled = true;
      }
      watcher.observe(element, { attributes: true, attributeFilter: ['title'] });
      anchor.current = element;
      key += 1;
      const current = key;
      setTip({ key: current, text, open: false });
      timer = window.setTimeout(() => setTip(tip => tip?.key === current ? { ...tip, open: true } : tip), showDelay);
    };
    const out = (event: PointerEvent) => {
      if (!target) return;
      if (event.relatedTarget instanceof Node && target.contains(event.relatedTarget)) return;
      release();
    };
    // 冒泡阶段监听：React 的 onPointerEnter（如截断文字补 title）先执行，这里再接手。
    document.addEventListener('pointerover', over);
    document.addEventListener('pointerout', out);
    // 与系统提示一致：点击、按键、滚动后收起，直到指针离开再进入才重新出现。
    document.addEventListener('pointerdown', hide, true);
    document.addEventListener('keydown', hide, true);
    document.addEventListener('wheel', hide, { capture: true, passive: true });
    window.addEventListener('blur', release);
    return () => {
      document.removeEventListener('pointerover', over);
      document.removeEventListener('pointerout', out);
      document.removeEventListener('pointerdown', hide, true);
      document.removeEventListener('keydown', hide, true);
      document.removeEventListener('wheel', hide, true);
      window.removeEventListener('blur', release);
      release();
    };
  }, []);
  if (!tip) return null;
  return <Tooltip key={tip.key} anchorRef={anchor} content={tip.text} isOpen={tip.open} focusTrigger="never" touchTrigger="none"
    onOpenChange={open => { if (!open) setTip(current => current ? { ...current, open: false } : current); }} />;
}
