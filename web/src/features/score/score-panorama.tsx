import { useMemo, type PointerEvent } from 'react';
import { HStack } from '@astryxdesign/core/Layout';
import { SceneCanvas } from '../../shared/ui/scene-canvas';
import type { Score, ScoreNote } from '../../shared/workbench';
import { beatsPerBar, scoreDuration, scoreSeconds } from './score-draft';

// 全曲图景：整首歌画成一片五线谱的山。四道山脊从远到近是主旋律和其余声部，山势就是音高的起伏；
// 主旋律响着的地方，山脊上落着音符；太阳停在播放位置，走过的音符亮起来。
// 只取平滑后的走势，不逐个画音：转写出来的乐谱音符又碎又密，照实画会散成一片点。

const columns = 16, ridges = 4;
// 曲首和曲尾离画的边缘留一点空，太阳不会贴边。
const inset = .04;

// 着色器：N[k] 是第 k 列四道山脊的高度（0.15 表示这里没有声音），T 是播放进度，小于 0 表示还没播放。
// 标题和按钮占着最上面 100px，太阳和山都画在它们下面，窗口再矮也不会躲到按钮后面。
const shader = `
float cv(int i,float x){float f=clamp(x,0.,.9999)*15.;int k=int(f);f=fract(f);float a=N[max(k-1,0)][i],b=N[k][i],c=N[min(k+1,15)][i],d=N[min(k+2,15)][i];return b+.5*f*(c-a+f*(2.*a-5.*b+4.*c-d+f*(3.*(b-c)+d-a)));}
float top(){return min(100.,R.y*.4);}
float ridge(int i,float x){float f=float(i),u=x/R.x;return top()+(R.y-top())*(.40+.155*f-(.25-.03*f)*cv(i,u)-.05*(ns(vec2(u*3.+f*5.,f*3.+2.))-.5));}
vec4 art(vec2 p){float h=R.y-top(),y=p.y/R.y,u=p.x/R.x,now=${inset.toFixed(2)}+${(1 - inset * 2).toFixed(2)}*T;
 vec3 c=mix(L(0xcbd5f2,0x10142c),L(0xffdcc4,0x4a2140),ss(.05,.6,y+.2*(u-.7)));
 float su=T<0.?.72:now;vec2 sc=vec2(R.x*su,top()+h*(.15+.08*pow(abs(su-.5)*2.,2.)));c=mix(c,L(0xffc9a0,0xb4472f),G(p,sc,vec2(R.y*.9,R.y*.5))*.75);
 vec2 q=rot(-.42)*(p-sc);float r=h*.12;float d=max(el(q,vec2(r*1.12,r*.80)),-el(rot(-.75)*q,vec2(r*.72,r*.36)));
 c=mix(c,mix(H(0xf5702e),H(0xd63a1f),ss(-r,r,p.y-sc.y)),ss(.7,-.7,d));
 vec3 cr[4]=vec3[](L(0xf2b8ab,0x6b3350),L(0xb58fbd,0x4a2f63),L(0x7f78bd,0x2f2f66),L(0x475aa6,0x1b2450));
 for(int i=0;i<4;i++){float yy=ridge(i,p.x),dy=p.y-yy;if(dy>-1.){vec3 k=cr[i];float mist=ss(h*.05,h*.3,dy);k=mix(k,mix(P,L(0xffe6da,0x2a1c3c),.35),mist*.9);
  float sl=ridge(i,p.x+1.)-yy;for(int j=1;j<=4;j++){float ld=abs(dy-float(j)*h*.021)/sqrt(1.+sl*sl);k=mix(k,L(0xfff6ee,0xe9cfc4),.6*ss(.95,.25,ld)*(1.-mist));}c=mix(c,k,ss(-.7,.7,dy));}}
 for(int k=1;k<15;k++){float x=R.x*float(k)/15.;if(N[k].x<=.16||ridge(1,x)<ridge(0,x)+h*.035)continue;vec2 b=vec2(x,ridge(0,x)+h*.021*float(k%3)),e=p-b;float rr=h*.019;
  float dn=min(el(rot(-.35)*e,vec2(rr*1.3,rr*.95)),cap(p,b+vec2(rr*1.12,-rr*.2),b+vec2(rr*1.12,-h*.11),.75));bool lit=T>=0.&&x<=R.x*now;c=mix(c,lit?L(0xd9421c,0xff8a4c):L(0x4b2146,0xffe3d0),ss(.6,-.6,dn));}
 float f=ss(.02,.45,u+.55*ss(.18,.42,y))*(1.-ss(.62,.97,y))*ss(0.,.12,u+ss(.3,.5,y)*.06);return vec4(c,f);}`;

const mean = (notes: ScoreNote[]) => notes.reduce((sum, n) => sum + n.pitch, 0) / notes.length;

// 四道山脊各由哪些音组成：第一道是主旋律，其余声部从高到低并成三道；声部不够时把音最多的一组按音高对半分开。
function groups(score: Score): ScoreNote[][] {
  const voices = score.tracks.filter(track => !track.drums && track.role !== 'drums' && track.notes.length).sort((a, b) => mean(b.notes) - mean(a.notes));
  // 只有鼓时，用鼓点的高低画。
  if (!voices.length) voices.push(...score.tracks.filter(track => track.notes.length));
  const lead = voices.find(track => track.role === 'melody') ?? voices[0];
  if (!lead) return [];
  const rest = voices.filter(track => track !== lead), size = Math.max(1, Math.ceil(rest.length / (ridges - 1)));
  const out = [lead.notes];
  for (let i = 0; i < rest.length; i += size) out.push(rest.slice(i, i + size).flatMap(track => track.notes));
  while (out.length < ridges) {
    const from = out.length > 1 ? 1 : 0;
    let widest = from;
    for (let i = from; i < out.length; i++) if (out[i].length > out[widest].length) widest = i;
    const sorted = [...out[widest]].sort((a, b) => b.pitch - a.pitch), half = Math.ceil(sorted.length / 2);
    out.splice(widest, 1, sorted.slice(0, half), sorted.length > 1 ? sorted.slice(half) : sorted);
  }
  return out;
}

// 每一列附近响着的音按时值和远近加权平均，得到 0.15–1 的高度。
function outline(score: Score) {
  const total = Math.max(1, scoreDuration(score)), per = beatsPerBar(score), spread = .028;
  const curves = groups(score).map(notes => {
    const placed = notes.map(n => ({ at: scoreSeconds(score, n.bar, n.beat) / total + n.length / per * (scoreSeconds(score, n.bar + 1) - scoreSeconds(score, n.bar)) / total / 2, length: n.length, pitch: n.pitch }));
    const raw = Array.from({ length: columns }, (_, k) => {
      const at = (k / (columns - 1) - inset) / (1 - inset * 2);
      let weight = 0, sum = 0;
      for (const n of placed) { const near = Math.exp(-((n.at - at) ** 2) / (2 * spread ** 2)) * n.length; weight += near; sum += near * n.pitch; }
      return weight > .02 ? sum / weight : undefined;
    });
    const heard = raw.filter(value => value !== undefined), low = Math.min(...heard), high = Math.max(...heard);
    return raw.map(value => value === undefined ? .15 : .2 + .8 * (value - low) / Math.max(4, high - low));
  });
  return Array.from({ length: columns }, (_, k) => curves.map(curve => curve[k]));
}

/** 画本身：铺在编辑区背后，和空编曲的开头页同一个位置。纯装饰，同样的信息在底部轨道区都能读到。 */
export function ScoreScene({ score, time }: { score: Score; time?: number }) {
  const points = useMemo(() => outline(score), [score]);
  // 进度分成小格，太阳走一格才重画一次。
  const progress = time ? Math.round(Math.min(1, time / Math.max(1, scoreDuration(score))) * 600) / 600 : -1;
  return <SceneCanvas className="start-scene" shader={shader} points={points} time={progress} />;
}

/** 编辑区剩下的空白：渲染后点一下，跳到画里那个位置对应的时间。 */
export function ScorePanorama({ score, playhead, seek }: { score: Score; playhead?: { time: number; playing: boolean }; seek?: (time: number) => void }) {
  const seekAt = (event: PointerEvent<HTMLElement>) => {
    const rect = event.currentTarget.closest('.writing')!.getBoundingClientRect();
    seek?.(Math.max(0, Math.min(1, ((event.clientX - rect.left) / rect.width - inset) / (1 - inset * 2))) * scoreDuration(score));
  };
  return <HStack className="score-panorama" gap={0} aria-hidden="true" data-started={!!playhead && playhead.time > 0} data-seekable={!!playhead} onPointerDown={playhead ? seekAt : undefined}>{null}</HStack>;
}
