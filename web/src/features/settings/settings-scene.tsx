import { useEffect, useMemo, useRef, useState } from 'react';
import { SceneCanvas } from '../../shared/ui/scene-canvas';
import { reducedMotion } from '../../shared/lib/motion';

// 设置页页头的画：一排推子，推子的位置连成山脊，太阳停在当前这一页对应的推子上。换页时推子自己走到这一页的位置，太阳沿山脊滚过去。
const faders = 16;
const shader = `
float knob(float f){f=clamp(f,0.,15.);int i=int(floor(f));float k=f-float(i);float a=N[max(i-1,0)].x,b=N[i].x,c=N[min(i+1,15)].x,d=N[min(i+2,15)].x;
 return .5*(2.*b+(c-a)*k+(2.*a-5.*b+4.*c-d)*k*k+(3.*b-a-3.*c+d)*k*k*k);}
float left(){return R.x*.44;}
float gap(){return (R.x*.54)/15.;}
float at(float x){return R.y*(.30+.34*(1.-knob((x-left())/gap())));}
vec4 art(vec2 p){float u=p.x/R.x,y=p.y/R.y;
 vec3 c=mix(L(0xe4e9f8,0x10142c),L(0xffebdd,0x33203c),ss(0.,.8,y+.2*(u-.7)));
 float sx=left()+C*gap();vec2 sun=vec2(sx,at(sx)-R.y*.075);
 c=mix(c,L(0xffcdaa,0x9a412f),G(p,sun,vec2(R.y*1.1,R.y*.6))*.75);
 float r=R.y*.075;c=mix(c,mix(H(0xf5702e),H(0xd63a1f),ss(-r,r,p.y-sun.y)),ss(.7,-.7,length(p-sun)-r));
 float dy=p.y-at(p.x);
 c=mix(c,mix(L(0xb9b6e0,0x3b3768),P,ss(-R.y*.02,R.y*.40,dy)),ss(-.8,.8,dy)*.80);
 float n=clamp(floor((p.x-left())/gap()+.5),0.,15.),x=left()+n*gap(),d=abs(p.x-x),k=at(x);
 float up=ss(R.y*.08,R.y*.30,p.y)*(1.-ss(R.y*.62,R.y*.92,p.y));
 c=mix(c,L(0x5a568f,0xd6cfe8),ss(.8,.2,d)*up*(p.y<k?.20:.34));
 c=mix(c,L(0x4a467f,0xe9dfe6),ss(.6,-.6,length(p-vec2(x,k))-2.1));
 float a=ss(.30,.50,u)*(1.-ss(.58,.98,y))*(1.-.25*ss(.85,1.,u));return vec4(c,a);}`;

// 每一页一组固定的推子位置，0 在最低处、1 在最高处。
const height = (page: number, fader: number) => .5 + .26 * Math.sin(fader * .62 + page * 2.1) + .15 * Math.sin(fader * 1.45 - page * 1.3) + .07 * Math.sin(fader * 2.9 + page * 4.7);
const place = (page: number) => ({ sun: page + 1, faders: Array.from({ length: faders }, (_, fader) => height(page, fader)) });
const seconds = .9;
// 临界阻尼附近的弹簧，略过一点再落定。
const settle = (time: number) => time <= 0 ? 0 : time >= 1 ? 1 : 1 - Math.exp(-6.4 * time) * Math.cos(5.2 * time) * (1 - time ** 4);

export function SettingsScene({ page }: { page: number }) {
  const [shown, setShown] = useState(() => place(page));
  const current = useRef(shown);
  useEffect(() => {
    const from = current.current, to = place(page);
    const put = (next: typeof to) => { current.current = next; setShown(next); };
    if (from.sun === to.sun) return;
    if (reducedMotion()) { put(to); return; }
    let frame = 0;
    const start = performance.now();
    const step = (now: number) => {
      const time = (now - start) / 1000 / seconds;
      if (time >= 1) { put(to); return; }
      const mix = (a: number, b: number, delay = 0) => a + (b - a) * settle((time - delay) / (1 - delay));
      // 离新位置越远的推子动得越晚，像被太阳带着走。
      put({ sun: mix(from.sun, to.sun), faders: to.faders.map((value, fader) => mix(from.faders[fader], value, Math.abs(fader - to.sun) / faders * .35)) });
      frame = requestAnimationFrame(step);
    };
    frame = requestAnimationFrame(step);
    return () => cancelAnimationFrame(frame);
  }, [page]);
  const points = useMemo(() => shown.faders.map(value => [value, 0, 0, 0]), [shown]);
  return <SceneCanvas className="settings-scene" shader={shader} count={shown.sun} points={points} />;
}
