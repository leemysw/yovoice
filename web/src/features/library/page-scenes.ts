// 列表页页头的画：每一幅都会随作品变多。音乐是五线谱叠成的山，一首歌一个音符；故事是入夜的湖，一个故事一条点着灯的小船；
// 转写是声音的圆点收成一行行文字，一份转写一行；我的声音是水面，一个声音一圈涟漪。画法见 shared/lib/scene.ts。
export type PageSceneKind = 'music' | 'story' | 'transcribe' | 'voices';

// 左侧让给标题，底部化进纸面；有作品时页头较矮，标签页那一行再往右让一些，英文等较长的标签才不会压在画上。
const fade = `
float fade(vec2 p){float u=p.x/R.x,tab=.21*ss(116.,138.,p.y)*(1.-ss(240.,300.,R.y));return ss(.17+tab,.52+tab,u)*(1.-ss(.55,.98,p.y/R.y))*(1.-.30*ss(.70,1.,u));}`;

const music = `
float ridge(int i,float x){float f=float(i),u=x/R.x;float b=R.y*(.36+.135*f);return b+R.y*.05-R.y*.30*(ns(vec2(u*(4.6+f*.7)+f*7.3,f*3.1+1.))-.40)-R.y*.07*sin(u*9.+f*2.1);}
vec4 art(vec2 p){float y=p.y/R.y;
 vec3 c=mix(L(0xcbd5f2,0x10142c),L(0xffdcc4,0x4a2140),ss(.0,.62,y+.25*(p.x/R.x-.7)));
 vec2 sc=vec2(R.x*.655,R.y*.25);float gl=G(p,sc,vec2(R.y*1.1,R.y*.6));c=mix(c,L(0xffc9a0,0xb4472f),gl*.75);
 vec2 q=p-sc;q=rot(-.42)*q;float r=R.y*.155;
 float d=el(q,vec2(r*1.12,r*.80));vec2 q2=rot(-.75)*q;float d2=el(q2,vec2(r*.72,r*.36));float hole=max(d,-d2);
 c=mix(c,mix(H(0xf5702e),H(0xd63a1f),ss(-r,r,p.y-sc.y)),ss(.7,-.7,hole));
 vec3 cr[4]=vec3[](L(0xf2b8ab,0x6b3350),L(0xb58fbd,0x4a2f63),L(0x7f78bd,0x2f2f66),L(0x475aa6,0x1b2450));
 for(int i=0;i<4;i++){float yy=ridge(i,p.x),dy=p.y-yy;if(dy>-1.){vec3 k=cr[i];float mist=ss(R.y*.05,R.y*.30,dy);k=mix(k,mix(P,L(0xffe6da,0x2a1c3c),.35),mist*.9);
   float sl=(ridge(i,p.x+1.)-yy);for(int j=1;j<=4;j++){float ld=abs(dy-float(j)*R.y*.021)/sqrt(1.+sl*sl);k=mix(k,L(0xfff6ee,0xe9cfc4),.62*ss(.95,.25,ld)*(1.-mist));}
   c=mix(c,k,ss(-.7,.7,dy));}
 }
 // 音符画在最后：落点被近处的山挡住时，换到挡住它的那道山上，保证每首歌都看得见。
 for(int n=0;n<16;n++){if(float(n)>=C)break;vec4 m=N[n];float x=m.x*R.x;int i=int(m.y);for(int j=i+1;j<4;j++)if(ridge(j,x)<ridge(i,x)+R.y*(.03+.021*m.z))i=j;vec2 b=vec2(x,ridge(i,x)+R.y*.021*m.z);vec2 e=p-b;float rr=R.y*.0185;vec2 er=rot(-.35)*e;
  float dn=min(el(er,vec2(rr*1.3,rr*.95)),cap(p,b+vec2(rr*1.12,-rr*.2),b+vec2(rr*1.12,-R.y*.125),.8));vec3 nk=i<2?L(0x4b2146,0xffe3d0):L(0xfff4e6,0xffe3d0);c=mix(c,nk,ss(.6,-.6,dn));
 }
 return vec4(c,fade(p));}`;

const story = `
vec4 art(vec2 p){float y=p.y/R.y,hz=.46;vec3 c;vec2 mo=vec2(R.x*mix(.655,.60,step(300.,R.y)),R.y*.22);float mr=R.y*.095;
 vec3 top=L(0x5b78bd,0x070d24),low=L(0xe6d3dc,0x34406f);
 if(y<hz){c=mix(top,low,ss(0.,hz,y));c=mix(c,L(0xfff1da,0x9aa0c8),G(p,mo,vec2(mr*3.2))*.55);float d=length(p-mo)-mr;float cr=fb((p-mo)/mr*1.6+4.);c=mix(c,mix(H(0xfff6e4),H(0xe6cfa6),ss(.45,.7,cr)*.7),ss(.8,-.8,d));
  float m1=R.y*(hz-.05-.07*ns(vec2(p.x/R.x*7.,2.))-.03*ns(vec2(p.x/R.x*24.,8.)));c=mix(c,mix(L(0x8f9ccb,0x222c56),low,.35),ss(-.8,.8,p.y-m1)*.85);}
 else{float t=(y-hz)/(1.-hz);c=mix(mix(low,top,.35),L(0x4766b0,0x060b1e),ss(0.,.7,t));float k=1.+t*5.;float w=ns(vec2(p.x*.010/k*2.,t*26./(.4+t)))-.5;c+=w*L(0x5a6fae,0x1c2752)*.35;
  float rx=(p.x-mo.x+w*46.*(.3+t))/(mr*(.75+t*.5));c=mix(c,H(0xfff0d8),exp(-rx*rx)*ss(.42,.75,ns(vec2(p.x*.02,t*30./(.35+t)))+.12)*.7*(1.-t*.6));}
 for(int n=0;n<16;n++){if(float(n)>=C)break;vec4 m=N[n];float s=m.z;vec2 b=vec2(m.x*R.x,R.y*(hz+m.y));vec2 e=(p-b)/s;
  float hull=max(max(-e.y,e.y-3.6*(1.-pow(e.x/12.,4.))),abs(e.x)-12.);float cab=max(abs(e.x+1.)-4.2,abs(e.y+2.4)-2.6);
  c=mix(c,L(0x20305f,0x03060f),ss(.5,-.5,min(hull,cab)));
  c+=H(0xffa64a)*exp(-dot((p-b-vec2(-1.,-2.6)*s),(p-b-vec2(-1.,-2.6)*s))/(90.*s*s))*(.55+.4*D);c=mix(c,H(0xffe2a6),ss(.45,-.45,max(abs(e.x+1.)-2.4,abs(e.y+2.6)-1.25)));
  float t=(p.y-b.y-4.*s)/R.y;if(t>0.){float ww=(ns(vec2(p.y*.55,m.x*90.))-.5)*7.*s;float xx=(p.x-b.x+s+ww)/(2.6*s);c=mix(c,H(0xffb765),exp(-xx*xx)*exp(-t*13.)*ss(.25,.6,ns(vec2(p.y*.7,m.x*40.))));}}
 return vec4(c,fade(p));}`;

const transcribe = `
float env(float x){return .10+1.05*pow(ns(vec2(x*26.,3.)),1.6);}
vec4 art(vec2 p){vec3 c=mix(L(0xf7d9c8,0x2a1118),L(0xf3ab8f,0x7a2523),ss(.3,1.05,p.x/R.x+.35*(p.y/R.y-.4)+.2*(fb(p*.004)-.5)));c=mix(c,L(0xe58a8f,0x4a1236),ss(.75,1.25,p.x/R.x+.2*p.y/R.y)*.6);
 float g=R.y*.042;vec2 id=floor(p/g),q=(fract(p/g)-.5)*g;float u=(id.x+.5)*g/R.x,cy=R.y*.40;float yy=(id.y+.5)*g-cy;
 float t=ss(.545,.66,u);float h=R.y*.33*env(u);float wave=ss(h,0.,abs(yy))*.98*ss(.29,.40,u);
 float row=floor((yy+R.y*.30)/(g*2.)),odd=mod(floor((yy+R.y*.30)/g),2.);float len=.765-.10*h1(vec2(row,9.));float word=step(.12,h1(vec2(id.x,row+3.)));float inr=step(0.,row)*step(row,C-1.)*(1.-odd)*step(u,len)*word;
 float r=g*.47*mix(wave,inr*.72,t);float d=length(q)-r;vec2 bq=abs(q)-vec2(g*.5,g*.24);float bar=max(bq.x,bq.y);
 float dd=mix(d,mix(9.,bar,inr),ss(.55,1.,t));c=mix(c,L(0xfffaf2,0xffd9bd),ss(.6,-.6,dd)*step(.3,r+inr)*.95);
 return vec4(c,fade(p));}`;

const voices = `
vec4 art(vec2 p){vec2 g=vec2(0);float s=0.;for(int n=0;n<16;n++){if(float(n)>=C)break;vec4 m=N[n];vec2 b=vec2(m.x*R.x,m.y*R.y);vec2 e=(p-b)*vec2(1.,1.75);float r=length(e)+.001;float k=2.*PI/m.z;float a=exp(-r/(R.y*m.w))*ss(0.,m.z*.6,r);
  s+=a*cos(r*k);g+=a*(-sin(r*k))*normalize(e);}
 // 还没有声音时，水面只有一圈刚落下的涟漪。
 if(C<1.){vec2 e=(p-vec2(R.x*.62,R.y*.40))*vec2(1.,1.75);float r=length(e)+.001,k=2.*PI/34.,a=exp(-r/(R.y*.42))*ss(0.,20.,r);g+=a*(-sin(r*k))*normalize(e);}
 vec2 w=vec2(fb(p*.02),fb(p*.02+9.))-.5;vec3 nn=normalize(vec3(g*1.15+w*.18,1.));float l=dot(nn,normalize(vec3(-.5,-.75,.62)));
 float t=ss(-.1,1.1,p.y/R.y*.8+.35*(1.-p.x/R.x));vec3 c=mix(L(0x5fb8a8,0x07302f),L(0xd3eee0,0x0f4c48),t+nn.y*.18);c=mix(c,L(0xfbeccb,0x9b8a5b),G(p,vec2(R.x*.98,0.),vec2(R.x*.26,R.y*.9))*.8);
 c*=.78+.42*l;c+=L(0xfffbea,0xbfeadb)*pow(max(0.,l),18.)*.5;return vec4(c,fade(p));}`;

// 每一项落在画里的位置，按出现的先后排好，位置固定，新作品只会添上去、不会挪动已有的。
export const pageScenes: Record<PageSceneKind, { shader: string; points: readonly (readonly number[])[]; limit: number }> = {
  // 横向位置、落在哪道山、落在第几线。
  music: { shader: fade + music, limit: 12, points: [[.475, 1, 1], [.555, 0, 2], [.698, 0, 1], [.625, 1, 2], [.925, 1, 1], [.725, 2, 1], [.86, 1, 2], [.42, 2, 1], [.965, 0, 1], [.585, 2, 2], [.795, 2, 1], [.515, 3, 1]] },
  // 横向位置、离地平线的距离、大小：越近越大。
  story: { shader: fade + story, limit: 7, points: [[.475, .050, .7], [.555, .13, 1.15], [.615, .035, .55], [.425, .15, 1], [.94, .16, 1.1], [.515, .035, .5], [.90, .045, .55]] },
  transcribe: { shader: fade + transcribe, limit: 7, points: [] },
  // 位置、波长、扩散范围。
  voices: { shader: fade + voices, limit: 9, points: [[.50, .34, 15, .30], [.665, .24, 21, .55], [.93, .50, 17, .36], [.585, .60, 12, .18], [.77, .62, 14, .22], [.80, .06, 13, .22], [.41, .20, 12, .16], [.985, .12, 14, .24], [.70, .72, 11, .14]] },
};
