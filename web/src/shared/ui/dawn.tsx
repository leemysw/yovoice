import { useEffect, useRef } from 'react';
import { VStack } from '@astryxdesign/core/Layout';
import { paintScene } from '../lib/scene';

// 生成进度画成一次日出：C 是进度，太阳从左侧的地平线下升到右上方；T 让水面的倒影微微晃动。
const sunrise = `
vec4 art(vec2 p){vec2 u=p/R;float hz=.64,k=C;vec2 sc=vec2(mix(.10,.90,k)*R.x,(hz-.42*sin(k*1.45))*R.y);float ds=length((p-sc)*vec2(.55,1.))/R.y;
 vec3 sky=mix(H(0x0a2b33),H(0x2f6d6b),ss(0.,hz,u.y));sky=mix(sky,mix(H(0xf6b184),H(0xe8743a),ss(.0,hz,u.y)),exp(-ds*ds*1.1)*.95);sky=mix(sky,H(0xffd9a0),exp(-ds*ds*5.)*.8);
 vec3 c=mix(sky,mix(H(0xfff3d8),H(0xff9a4a),ss(-.14,.16,(p.y-sc.y)/R.y)),ss(.7,-.7,length(p-sc)-R.y*.15));
 float m=hz-.03-.13*ns(vec2(u.x*6.,4.))-.05*ns(vec2(u.x*19.,1.));c=mix(c,mix(H(0x0c3438),sky,.28),ss(-.7,.7,p.y-m*R.y));
 if(u.y>hz){float t=(u.y-hz)/(1.-hz);c=mix(mix(sky,H(0x0d3a40),.55),H(0x06232a),t);float g=4.;vec2 q=(fract(p/g)-.5)*g,id=(floor(p/g)+.5)*g;
  float sway=sin(id.y*.5+T*1.6)*R.x*.006;float w=exp(-pow((id.x-sc.x-sway)/(R.x*(.035+.05*t)),2.))*(.86+.14*sin(id.x*.7+id.y*1.3+T*2.));
  c=mix(c,H(0xffc27a),ss(.6,-.6,length(q)-1.75*w*(1.-t*.75))*step(.12,w));}
 return vec4(c,1);}`;

// 每秒 12 帧足够表现缓慢的起伏，不和推理抢显卡。
const frame = 1000 / 12;

/** value 给出 0–1 的真实进度；没有真实进度时不传，太阳停在地平线附近轻轻起伏，不假装百分比。 */
export function Dawn({ label, value }: { label: string; value?: number }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const target = useRef(value);
  const position = useRef(value ?? .12);
  useEffect(() => { target.current = value; }, [value]);
  useEffect(() => {
    const element = canvas.current;
    if (!element) return;
    const still = window.matchMedia('(prefers-reduced-motion: reduce)');
    let request = 0, last = -frame;
    const tick = (now: number) => {
      request = requestAnimationFrame(tick);
      if (now - last < frame) return;
      last = now;
      const time = now / 1000, goal = target.current ?? (still.matches ? .12 : .12 + .05 * Math.sin(time * .8));
      // 进度一格一格跳时，太阳平滑地升过去。
      position.current = still.matches ? goal : position.current + (goal - position.current) * .12;
      paintScene(element, { shader: sunrise, count: position.current, time: still.matches ? 0 : time });
    };
    request = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(request);
  }, []);
  return <VStack className="dawn" gap={0} role="progressbar" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={value === undefined ? undefined : Math.round(value * 100)}>
    <canvas ref={canvas} className="dawn-scene" aria-hidden="true" />
  </VStack>;
}
