import { Renderer, type DeckView, type RecordCut } from './vinyl/render.js';
import {
  ALPHA_REST, PIVOT_X, PIVOT_Y, R_DISC, R_LEADIN, R_LOCK, R_PROGRAM, R_PROGRAM_MIN, REV_SECONDS, TAB_PER_REV, W33, alphaForRadius, stylusXY,
} from './vinyl/geometry.js';
import { seeded, type CoverArt } from '../music/cover-art';
import { reducedMotion } from '../../shared/lib/motion';

// 唱机：画面由 vinyl 的渲染器画（和落地页社区页同一台），这里把“放到哪了”变成唱盘和唱臂的动作，
// 并把鼠标在唱片、唱臂上的操作交回给页面。页面只需要告诉它：放的是哪张唱片、是否在播放、进度多少。
// 背景透明，透出页面的主题底色；拖动唱机周围的空地可以转着看。

const TAU = Math.PI * 2;
// 和真唱片一样：唱盘每转一圈（1.8 秒）唱针往里走一道纹路的间距，三分钟的歌只占外圈两厘米左右。
const PITCH = 1.8e-4;
// 引出纹路用很宽的间距，几圈就走到里圈的闭合纹路。
const LEADOUT_PITCH = 6.4e-3;
// 两首歌之间那一圈多空出来的距离，看上去是一道亮一点的窄环。
const TRACK_GAP = 6e-4;
const GROOVE_COLS = 256;
// 唱针离开唱片时抬起的高度（米）。
const LIFTED = 0.007;
const CAMERA = { az: -0.5, el: 0.6 };
const AT: [number, number, number] = [0.042, 0, -0.015];
// 和渲染器一致的视角（30°）。
const HALF_FOV = Math.tan(15 * Math.PI / 180);
// 唱机的外框：底座的八个角，加上唱臂立柱和配重的顶（唱机上最高的地方）。
const HULL: [number, number, number][] = [];
for (const x of [-0.185, 0.27]) for (const y of [-0.19, 0.19]) for (const z of [-0.07, -0.022]) HULL.push([x, y, z]);
for (const x of [PIVOT_X - 0.03, PIVOT_X + 0.03]) for (const y of [PIVOT_Y - 0.03, PIVOT_Y + 0.07]) HULL.push([x, y, 0.05]);
// 外框离画布边留的空（裁剪坐标，画布宽或高的一半为 1）。
const MARGIN = 0.03;
// 唱机只占画布的这么大：左边贴齐页面内容的左边，上下居中，和右边说明区之间留出呼吸。
const FILL = 0.85;

// 正面视角下外框在画面上占的范围（裁剪坐标）。
function bounds(aspect: number, dist: number) {
  const ce = Math.cos(CAMERA.el);
  const eye = [AT[0] + dist * ce * Math.sin(CAMERA.az), AT[1] - dist * ce * Math.cos(CAMERA.az), AT[2] + dist * Math.sin(CAMERA.el)];
  const unit = (v: number[]) => { const l = Math.hypot(v[0], v[1], v[2]); return v.map(x => x / l); };
  const fwd = unit(AT.map((v, i) => v - eye[i])), right = unit([fwd[1], -fwd[0], 0]);
  const up = [right[1] * fwd[2] - right[2] * fwd[1], right[2] * fwd[0] - right[0] * fwd[2], right[0] * fwd[1] - right[1] * fwd[0]];
  const dot = (a: number[], b: number[]) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  let left = Infinity, rightEdge = -Infinity, bottom = Infinity, top = -Infinity;
  for (const point of HULL) {
    const d = point.map((v, i) => v - eye[i]), depth = dot(d, fwd);
    const x = dot(d, right) / depth / (HALF_FOV * aspect), y = dot(d, up) / depth / HALF_FOV;
    left = Math.min(left, x); rightEdge = Math.max(rightEdge, x); bottom = Math.min(bottom, y); top = Math.max(top, y);
  }
  return { left, right: rightEdge, bottom, top };
}

// 镜头距离：外框装进画布的 FILL；画面平移：外框贴左边、上下居中。
function framing(aspect: number): Pick<DeckView, 'dist' | 'at' | 'shift'> {
  let dist = 1;
  for (let i = 0; i < 4; i++) {
    const box = bounds(aspect, dist);
    dist /= Math.min((2 - 2 * MARGIN) * FILL / (box.right - box.left), (2 - 2 * MARGIN) * FILL / (box.top - box.bottom));
  }
  const box = bounds(aspect, dist);
  return { dist, at: AT, shift: [-1 + MARGIN - box.left, -(box.top + box.bottom) / 2] };
}
// 新唱片从拿起到放稳的秒数。
const DROP_SECONDS = 1.1;

const clamp = (value: number, low: number, high: number) => Math.min(high, Math.max(low, value));

interface Cut { rTab: Float64Array; thetaEnd: number; lead: number; music: number; others: [number, number][]; end: number }

// 一张唱片的纹路，像一面真的 LP：外圈两圈空白引入，第一首是这首歌，后面几首是同一面上“别的歌”，
// 只为了让整面都有纹路；再几圈宽间距引出，最后一圈闭合。唱针只走第一首。
function cutRecord(duration: number, seed: string): Cut {
  const music = Math.max(1, (duration || 120) / REV_SECONDS);
  const end = Math.max(R_PROGRAM_MIN, R_PROGRAM - music * PITCH);
  const parts: [number, number, number, boolean?][] = [[2, R_LEADIN, R_PROGRAM], [music, R_PROGRAM, end]];
  const random = seeded(`${seed}:side`);
  let radius = end;
  while (radius - TRACK_GAP - 40 * PITCH > R_PROGRAM_MIN) {
    parts.push([1, radius, radius - TRACK_GAP - PITCH]);
    radius -= TRACK_GAP + PITCH;
    const turns = Math.min((radius - R_PROGRAM_MIN) / PITCH, 70 + random() * 90);
    parts.push([turns, radius, radius - turns * PITCH, true]);
    radius -= turns * PITCH;
  }
  const outro = Math.max(2, Math.ceil((radius - R_LOCK) / LEADOUT_PITCH));
  parts.push([outro, radius, R_LOCK], [1, R_LOCK, R_LOCK]);
  const table: number[] = [], others: [number, number][] = [];
  let musicTurns = 0;
  parts.forEach(([turns, from, to, other], index) => {
    const knots = Math.max(1, Math.round(turns * TAB_PER_REV));
    if (index === 1) musicTurns = knots / TAB_PER_REV;
    if (other) others.push([table.length / TAB_PER_REV, knots / TAB_PER_REV]);
    for (let i = 0; i < knots; i++) table.push(from + (to - from) * i / knots);
  });
  table.push(R_LOCK);
  return { rTab: Float64Array.from(table), thetaEnd: (table.length - 1) * TAU / TAB_PER_REV, lead: 2, music: musicTurns, others, end };
}

// 每一圈每个角度上声音有多响，决定那里的纹路反光有多宽。有解码后的声音就照实画，没有就按 id 编一个固定的起伏。
const level = (loud: number) => Math.round(255 * Math.sqrt(clamp(loud, 0, 1)));
function grooveLoudness(record: Cut, samples: Float32Array | null, seed: string) {
  const rows = Math.ceil(record.thetaEnd / TAU) + 1, data = new Uint8Array(rows * GROOVE_COLS), random = seeded(seed);
  const invent = (start: number, count: number) => {
    let section = 0.5;
    for (let cell = 0; cell < count; cell++) {
      if (cell % (GROOVE_COLS * 12) === 0) section = 0.25 + random() * 0.6;
      data[start + cell] = level(section * (0.55 + random() * 0.6));
    }
  };
  const start = record.lead * GROOVE_COLS, cells = Math.round(record.music * GROOVE_COLS);
  if (samples) {
    for (let cell = 0; cell < cells; cell++) {
      const from = Math.floor(cell / cells * samples.length), to = Math.max(from + 1, Math.floor((cell + 1) / cells * samples.length));
      const step = Math.max(1, Math.floor((to - from) / 64));
      let sum = 0;
      for (let i = from; i < to; i += step) sum += samples[i] * samples[i];
      data[start + cell] = level(Math.sqrt(sum / Math.ceil((to - from) / step)) * 2.6);
    }
  } else {
    invent(start, cells);
  }
  for (const [from, turns] of record.others) invent(Math.round(from * GROOVE_COLS), Math.round(turns * GROOVE_COLS));
  return { data, cols: GROOVE_COLS, rows };
}

// 唱片中心的纸标签：印的是这首歌的封面图案。渲染器把贴图平方后再打强光，这里先开方并压暗，打完光颜色才对。
function drawLabel(art: CoverArt, image?: HTMLImageElement) {
  const size = 1024, center = size / 2;
  const canvas = Object.assign(document.createElement('canvas'), { width: size, height: size });
  const pen = canvas.getContext('2d', { willReadFrequently: true });
  if (!pen) return canvas;
  pen.fillStyle = art.paper;
  pen.fillRect(0, 0, size, size);
  // 图案的重心偏上，往下挪一点放到标签正中。
  if (image) pen.drawImage(image, -40, 40, size + 80, size + 80);
  pen.strokeStyle = art.ink;
  pen.globalAlpha = 0.35;
  pen.lineWidth = 3;
  pen.beginPath(); pen.arc(center, center, 486, 0, TAU); pen.stroke();
  pen.lineWidth = 1.5;
  pen.beginPath(); pen.arc(center, center, 60, 0, TAU); pen.stroke();
  pen.globalAlpha = 1;
  const picture = pen.getImageData(0, 0, size, size), pixels = picture.data;
  for (let i = 0; i < pixels.length; i += 4) {
    for (let c = 0; c < 3; c++) pixels[i + c] = 255 * Math.sqrt(pixels[i + c] / 255) * 0.3;
  }
  pen.putImageData(picture, 0, 0);
  return canvas;
}

function artImage(art: CoverArt) {
  const image = new Image();
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(art.svg)}`;
  return image.decode().then(() => image);
}

export interface DeckRecord { id: string; duration: number; art: CoverArt }
export interface DeckHandlers {
  onToggle: () => void;
  // 唱臂放到唱片上的进度（0 到 1）；放回支架是 null。
  onSeek: (progress: number | null) => void;
  // 搓碟：start / move（唱盘转过的秒数，可正可负）/ end。
  onScratch: (phase: 'start' | 'move' | 'end', seconds?: number) => void;
  // 镜头是否转离了原来的角度。
  onOrbit: (moved: boolean) => void;
  // 每画一帧报一次唱盘和唱针的状态，给唱机下面的读数用。
  onFrame?: (frame: DeckFrame) => void;
}
// 唱盘转速（rpm）、角速度（rad/s），唱针离圆心的距离（米，不在唱片上方时是 null），唱针是否落下。
export interface DeckFrame { rpm: number; speed: number; radius: number | null; down: boolean }
export interface Deck {
  setRecord: (item: DeckRecord, options?: { drop?: boolean }) => void;
  setSound: (id: string, samples: Float32Array) => void;
  set: (next: Partial<{ playing: boolean; progress: number; onRecord: boolean }>) => void;
  onRecord: () => boolean;
  resetView: () => void;
  clear: () => void;
  dispose: () => void;
}

// 浏览器没有 WebGL2 时 Renderer 会抛错，页面据此改为只显示封面。
export function createDeck(canvas: HTMLCanvasElement, handlers: DeckHandlers): Deck {
  const renderer = new Renderer(canvas);
  const view: DeckView = { thp: 0, al: ALPHA_REST, zt: LIFTED, zoom: 0, ...CAMERA, motor: false, rpm: 100 / 3, empty: true, bare: true, lift: 0, at: AT, dist: 1 };
  const want = { playing: false, progress: 0, onRecord: false };
  type Drag = { orbit: true; x: number; y: number } | { arm: true; offset: number; alpha: number; from: number } | { angle: number; moved: number; scratching: boolean };
  let speed = 0, frame = 0, last = 0, record: Cut | null = null, seed = '', drag: Drag | null = null, drop = 0;
  let orbitAz = 0, orbitEl = 0, resetting = false, orbited = false, disposed = false;
  const musicEnd = () => record?.end ?? R_PROGRAM - 100 * PITCH;
  const radiusAt = (progress: number) => R_PROGRAM - clamp(progress, 0, 1) * (R_PROGRAM - musicEnd());

  // 取景：按正面视角下唱机的外框，镜头推到装下并留出余地，再把画面挪到靠左、上下居中，和下面的唱片架左对齐、和右边的说明上下呼应。
  // 转着看时沿用这一次的距离和位置，不跟着忽大忽小。
  let framed = '';
  function aim() {
    const width = canvas.clientWidth, height = canvas.clientHeight, size = `${width}x${height}`;
    if (size !== framed && width && height) {
      framed = size;
      Object.assign(view, framing(width / height));
    }
    view.az = CAMERA.az + orbitAz;
    view.el = clamp(CAMERA.el + orbitEl, 0.08, 1.45);
  }

  function step(now: number) {
    frame = 0;
    if (disposed) return;
    const passed = Math.max(0, (now - last) / 1000), elapsed = Math.min(0.05, passed);
    last = now;
    const scratching = !!drag && 'scratching' in drag && drag.scratching;
    const turning = want.playing && !scratching;
    if (reducedMotion()) speed = 0;
    else speed += ((turning ? W33 : 0) - speed) * Math.min(1, elapsed * (turning ? 2.4 : 1.6));
    view.thp = (view.thp + speed * elapsed) % TAU;
    view.motor = want.playing;
    // 唱臂先横着摆到位再落针，离开时先抬针；暂停时唱针抬起停在原处。
    const armDrag = drag && 'arm' in drag ? drag : null;
    const target = armDrag ? armDrag.alpha : want.onRecord ? alphaForRadius(radiusAt(want.progress)) : ALPHA_REST;
    const ease = reducedMotion() ? 1 : Math.min(1, elapsed * 7);
    const near = Math.abs(target - view.al) < 0.004;
    const height = want.onRecord && want.playing && near && !armDrag ? 0 : LIFTED;
    if (view.zt > LIFTED * 0.6 || height === 0) view.al += (target - view.al) * ease;
    // 抬起快，落下慢，像升降杆里的阻尼。
    view.zt += (height - view.zt) * (reducedMotion() ? 1 : Math.min(1, elapsed * (height > view.zt ? 10 : 3.2)));
    // 新唱片被拿着从前方送过来，放平后落到唱盘上，最后轻轻一顿。
    if (drop > 0) drop = reducedMotion() ? 0 : Math.max(0, drop - elapsed / DROP_SECONDS);
    const held = drop * drop * (3 - 2 * drop), land = drop < 0.18 ? Math.sin((drop / 0.18) * Math.PI) * 0.0012 : 0;
    view.lift = 0.11 * held + land;
    view.slide = [-0.06 * held * held, -0.24 * held * held];
    view.tilt = 0.5 * held;
    if (resetting) {
      const back = reducedMotion() ? 1 : Math.min(1, passed * 5);
      orbitAz -= orbitAz * back;
      orbitEl -= orbitEl * back;
      if (Math.abs(orbitAz) < 1e-3 && Math.abs(orbitEl) < 1e-3) { orbitAz = orbitEl = 0; resetting = false; }
    }
    const moved = Math.abs(orbitAz) > 0.01 || Math.abs(orbitEl) > 0.01;
    if (moved !== orbited) { orbited = moved; handlers.onOrbit(moved); }
    aim();
    renderer.draw(view);
    const [sx, sy] = stylusXY(view.al), radius = Math.hypot(sx, sy);
    handlers.onFrame?.({ rpm: speed * 60 / TAU, speed, radius: !view.empty && radius < R_DISC ? radius : null, down: view.zt < LIFTED * 0.1 });
    const settled = Math.abs(speed) < 0.002 && near && Math.abs(height - view.zt) < 1e-4 && drop === 0 && !drag && !resetting;
    if (!settled || want.playing) frame = requestAnimationFrame(step);
  }
  function wake() {
    if (frame || disposed) return;
    last = performance.now();
    frame = requestAnimationFrame(step);
  }

  const armAngle = (point: [number, number]) => Math.atan2(point[1] - PIVOT_Y, point[0] - PIVOT_X);
  const progressOf = (alpha: number) => {
    const [x, y] = stylusXY(alpha);
    return clamp((R_PROGRAM - Math.hypot(x, y)) / (R_PROGRAM - musicEnd()), 0, 1);
  };
  // 指针落在什么上：唱臂、唱片，或者都不是。
  function under(event: PointerEvent) {
    if (!record) return null;
    const high = renderer.pick(event.clientX, event.clientY, 0.018), flat = renderer.pick(event.clientX, event.clientY, 0);
    if (high && renderer.armDistance(high, view.al) < (event.pointerType === 'touch' ? 0.03 : 0.012)) return { arm: true as const, point: high };
    if (flat && Math.hypot(flat[0], flat[1]) < R_DISC) return { arm: false as const, point: flat };
    return null;
  }
  const down = (event: PointerEvent) => {
    if (event.button) return;
    const hit = under(event);
    canvas.setPointerCapture(event.pointerId);
    canvas.dataset.grab = 'grabbing';
    drag = !hit ? { orbit: true, x: event.clientX, y: event.clientY } : hit.arm
      ? { arm: true, offset: view.al - armAngle(hit.point), alpha: view.al, from: view.al }
      : { angle: Math.atan2(hit.point[1], hit.point[0]), moved: 0, scratching: false };
    wake();
  };
  const move = (event: PointerEvent) => {
    if (!drag) {
      if (under(event)) canvas.dataset.grab = 'grab'; else delete canvas.dataset.grab;
      return;
    }
    if ('orbit' in drag) {
      orbitAz -= (event.clientX - drag.x) * 0.006;
      orbitEl = clamp(orbitEl + (event.clientY - drag.y) * 0.005, 0.08 - CAMERA.el, 1.45 - CAMERA.el);
      drag.x = event.clientX;
      drag.y = event.clientY;
      resetting = false;
    } else if ('arm' in drag) {
      const point = renderer.pick(event.clientX, event.clientY, 0.018);
      if (point) drag.alpha = clamp(armAngle(point) + drag.offset, alphaForRadius(musicEnd()), ALPHA_REST);
    } else {
      const point = renderer.pick(event.clientX, event.clientY, 0);
      if (!point) return;
      const angle = Math.atan2(point[1], point[0]);
      let delta = angle - drag.angle;
      if (delta > Math.PI) delta -= TAU; else if (delta < -Math.PI) delta += TAU;
      drag.angle = angle;
      drag.moved += Math.abs(delta) * Math.hypot(point[0], point[1]);
      // 手指挪动超过几毫米才算搓碟，否则是点一下。
      if (drag.moved > 0.004) {
        if (!drag.scratching) { drag.scratching = true; handlers.onScratch('start'); }
        // 唱盘顺时针为正，和画面上的角度方向相反。
        view.thp = (view.thp - delta + TAU) % TAU;
        speed = 0;
        handlers.onScratch('move', -delta / W33);
      }
    }
    wake();
  };
  const release = () => {
    if (!drag) return;
    const done = drag;
    drag = null;
    delete canvas.dataset.grab;
    if ('orbit' in done) return void wake();
    // 点一下唱臂（没怎么挪动）是暂停或接着放；拖到别处是定位，放回支架是停下。点唱片也是暂停或接着放。
    if ('arm' in done) {
      if (Math.abs(done.alpha - done.from) < 0.004) handlers.onToggle();
      else handlers.onSeek(done.alpha > ALPHA_REST - 0.02 ? null : progressOf(done.alpha));
    } else if (done.scratching) handlers.onScratch('end');
    else handlers.onToggle();
    wake();
  };
  canvas.addEventListener('pointerdown', down);
  canvas.addEventListener('pointermove', move);
  canvas.addEventListener('pointerup', release);
  canvas.addEventListener('pointercancel', release);
  const resize = new ResizeObserver(wake);
  resize.observe(canvas);
  aim();
  wake();

  const cut = (samples: Float32Array | null): [RecordCut, ReturnType<typeof grooveLoudness>] => [
    { ...(record as Cut), warp: [{ k: 1, amp: 0.0005, ph: seeded(seed)() * TAU }], scratches: [], condition: { dust: 0.3 }, ecc: [0.0003, 0] },
    grooveLoudness(record as Cut, samples, seed),
  ];
  return {
    setRecord(item, { drop: dropping = false } = {}) {
      record = cutRecord(item.duration, item.id);
      seed = item.id;
      renderer.setRecord(...cut(null));
      // 标签先铺底色，封面图案解码好以后再印上去；这期间换了唱片就不印了。
      renderer.setLabel(drawLabel(item.art));
      artImage(item.art).then(image => {
        if (seed !== item.id || disposed) return;
        renderer.setLabel(drawLabel(item.art, image));
        wake();
      }).catch(() => undefined);
      view.empty = false;
      drop = dropping ? 1 : 0;
      wake();
    },
    // 声音解码出来以后，按真实的响度重画纹路。
    setSound(id, samples) {
      if (id !== seed || !record) return;
      renderer.setRecord(...cut(samples));
      wake();
    },
    set(next) {
      Object.assign(want, next);
      wake();
    },
    onRecord: () => want.onRecord,
    resetView() {
      orbitAz = Math.atan2(Math.sin(orbitAz), Math.cos(orbitAz));
      resetting = orbitAz !== 0 || orbitEl !== 0;
      wake();
    },
    clear() {
      record = null;
      view.empty = true;
      wake();
    },
    dispose() {
      disposed = true;
      cancelAnimationFrame(frame);
      resize.disconnect();
      canvas.removeEventListener('pointerdown', down);
      canvas.removeEventListener('pointermove', move);
      canvas.removeEventListener('pointerup', release);
      canvas.removeEventListener('pointercancel', release);
    },
  };
}
