// 启动画面的动画：一条静止的线从左往右展开，折成应用图标里的丝带，随后轻轻起伏，直到 shared/lib/splash.ts 移除它。
// 内容安全策略不允许内联脚本，又要赶在界面脚本之前运行，所以单独成文件、不经打包。
// index.html 里的图形就是最终画面；这里没运行或系统要求减少动态效果时，直接显示它。
(() => {
  const mark = document.querySelector('#splash .mark');
  if (!mark || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const clamp = value => Math.min(1, Math.max(0, value));
  const smooth = (from, to, value) => { const x = clamp((value - from) / (to - from)); return x * x * (3 - 2 * x); };
  // 带一次轻微过冲的弹簧，约 0.6 秒落定。
  const spring = value => value <= 0 ? 0 : 1 - Math.exp(-5.2 * value) * Math.cos(8.2 * value);
  const left = -117, width = 234;
  // 路径拆成命令和坐标：每个点只改纵向位置，横向越靠右展开得越晚。
  const ribbons = [...mark.querySelectorAll('path')].map(path => ({ path, tokens: path.getAttribute('d').match(/[A-Z]|-?[\d.]+/g) }));
  const [back] = ribbons;
  const start = performance.now();

  const draw = now => {
    if (!mark.isConnected) return;
    const time = (now - start) / 1000, idle = .05 * smooth(1.1, 1.7, time);
    const height = x => {
      const along = (x - left) / width;
      return .035 + .965 * spring((time - .12 - along * .42) / .62) * (1 + idle * Math.sin(time * 3.4 - along * 5.5));
    };
    for (const { path, tokens } of ribbons) {
      let d = '', x = null;
      for (const token of tokens) {
        if (/[A-Z]/.test(token)) d += token;
        else if (x === null) x = Number(token);
        else { d += `${x} ${(Number(token) * height(x)).toFixed(2)} `; x = null; }
      }
      path.setAttribute('d', d);
    }
    // 还没展开时丝带薄得会断成几截，用描边连成一条线，折起来时就收掉，不留外圈。
    back.path.style.strokeWidth = String(2 * (1 - smooth(.12, .42, time)));
    const drawn = 1 - Math.pow(1 - clamp(time / .42), 3.2);
    mark.style.clipPath = drawn < 1 ? `inset(-20% ${(1 - drawn) * 100}% -20% 0)` : '';
    requestAnimationFrame(draw);
  };
  draw(start);
})();
