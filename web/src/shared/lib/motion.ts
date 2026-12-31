import { readLocal, writeLocal } from './local-store';

// 减弱动态效果：系统打开了“减弱动态效果”，或在设置 › 外观里打开时，<html data-motion="reduce">。
// 样式只认这个属性（不再各写 @media (prefers-reduced-motion)），脚本用 reducedMotion()，两边始终一致。
// 偏好随状态推送到达前先用上次的选择，启动动画不会在关掉动效后还先播一遍。
const cacheKey = 'yovoice-reduce-motion';
const query = typeof window !== 'undefined' ? window.matchMedia?.('(prefers-reduced-motion: reduce)') : undefined;
let chosen = readLocal(cacheKey) === '1';

function apply() {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  if (chosen || query?.matches) root.dataset.motion = 'reduce';
  else delete root.dataset.motion;
}
query?.addEventListener('change', apply);
apply();

/** 应用偏好里的“减弱动态效果”；关掉时仍跟随系统设置。 */
export function setReduceMotion(reduce: boolean) {
  if (reduce === chosen) return;
  chosen = reduce;
  writeLocal(cacheKey, reduce ? '1' : '0');
  apply();
}

/** 此刻是否减弱动态效果：动画直接落到终点，滚动不平滑，过渡不播放。 */
export const reducedMotion = () => typeof document !== 'undefined' && document.documentElement.dataset.motion === 'reduce';
