// 小景绘制：页头的画、主题缩略图和生成时的日出都用片元着色器画，这里只管编译、传参和把结果拷到页面的画布上。
// 全应用共用一个离屏 WebGL2 上下文（浏览器限制同时存在的上下文数量），程序按源码缓存；没有 WebGL2 时不画，页面留白即可。

export interface SceneInput {
  // 着色器正文：定义 vec4 art(vec2 p)，p 是以左上角为原点的 CSS 像素，返回线性颜色和不透明度。
  shader: string;
  // 数量、进度或编号，含义由各着色器决定。
  count?: number;
  time?: number;
  points?: readonly (readonly number[])[];
  dark?: boolean;
  // 画要化进去的底色，#RRGGBB。
  paper?: string;
}

const pointLimit = 16;
const library = `#version 300 es
precision highp float; out vec4 o; uniform float S,D,C,T; uniform vec2 R; uniform vec3 P; uniform vec4 N[${pointLimit}];
#define PI 3.14159265
float h1(vec2 p){uvec2 v=floatBitsToUint(p+vec2(.5,.25));v=v*1664525u+1013904223u;v.x+=v.y*1664525u;v.y+=v.x*1664525u;v^=v>>16u;v.x+=v.y*1664525u;v.y+=v.x*1664525u;v^=v>>16u;return float(v.x^v.y)/4294967295.;}
float ns(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);return mix(mix(h1(i),h1(i+vec2(1,0)),f.x),mix(h1(i+vec2(0,1)),h1(i+vec2(1,1)),f.x),f.y);}
float fb(vec2 p){float a=.5,s=0.;for(int i=0;i<5;i++){s+=a*ns(p);p=mat2(1.6,1.2,-1.2,1.6)*p;a*=.5;}return s;}
vec3 H(int h){vec3 c=vec3((h>>16)&255,(h>>8)&255,h&255)/255.;return pow(c,vec3(2.2));}
vec3 L(int a,int b){return mix(H(a),H(b),D);}
float ss(float a,float b,float x){return smoothstep(a,b,x);}
float G(vec2 p,vec2 c,vec2 s){vec2 d=(p-c)/s;return exp(-dot(d,d));}
float cap(vec2 p,vec2 a,vec2 b,float r){vec2 q=p-a,e=b-a;return length(q-e*clamp(dot(q,e)/dot(e,e),0.,1.))-r;}
float el(vec2 p,vec2 r){float k=length(p/r);return (k-1.)*min(r.x,r.y);}
mat2 rot(float a){return mat2(cos(a),sin(a),-sin(a),cos(a));}
`;
// 收尾：按不透明度化进底色，再叠一层胶片颗粒；留白处没有颗粒。
const finish = `
void main(){vec2 p=vec2(gl_FragCoord.x,R.y*S-gl_FragCoord.y)/S;vec4 a=art(p);vec3 c=pow(max(mix(P,a.rgb,a.a),0.),vec3(1./2.2));
 vec2 g=floor(gl_FragCoord.xy/S*1.5);c+=(h1(g+.17)+h1(g*1.31+7.)-1.)*.06*min(1.,a.a*1.4);o=vec4(c,1);}`;
const vertex = '#version 300 es\nvoid main(){vec2 p=vec2(gl_VertexID&1,gl_VertexID>>1)*4.-1.;gl_Position=vec4(p,0,1);}';

type Program = { program: WebGLProgram; state: 'compiling' | 'ready' | 'failed'; places: Map<string, WebGLUniformLocation | null> };
let stage: { gl: WebGL2RenderingContext; programs: Map<string, Program>; parallel: { COMPLETION_STATUS_KHR: number } | null } | null | undefined;

function open() {
  if (stage !== undefined) return stage;
  const gl = document.createElement('canvas').getContext('webgl2', { antialias: false, preserveDrawingBuffer: true });
  // 上下文丢失（显卡重置、休眠）后下次绘制重新建立。
  gl?.canvas.addEventListener('webglcontextlost', () => { stage = undefined; }, { once: true });
  return stage = gl ? { gl, programs: new Map(), parallel: gl.getExtension('KHR_parallel_shader_compile') } : null;
}

// Windows 上着色器要转译成 D3D，首次编译可能要几百毫秒：驱动支持时放在后台编译，好了再画，不卡住换页。
function prepare({ gl, programs, parallel }: NonNullable<typeof stage>, shader: string) {
  let entry = programs.get(shader);
  if (!entry) {
    const program = gl.createProgram();
    for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, library + shader + finish]] as const) {
      const part = gl.createShader(type)!;
      gl.shaderSource(part, source); gl.compileShader(part); gl.attachShader(program, part);
    }
    gl.linkProgram(program);
    entry = { program, state: 'compiling', places: new Map() };
    programs.set(shader, entry);
  }
  if (entry.state === 'compiling' && (!parallel || gl.getProgramParameter(entry.program, parallel.COMPLETION_STATUS_KHR))) {
    entry.state = gl.getProgramParameter(entry.program, gl.LINK_STATUS) ? 'ready' : 'failed';
    if (entry.state === 'failed' && !gl.isContextLost()) console.error('小景着色器编译失败', gl.getProgramInfoLog(entry.program));
  }
  return entry;
}

const linear = (hex: string) => [1, 3, 5].map(i => (parseInt(hex.slice(i, i + 2), 16) / 255) ** 2.2);

/** 按画布此刻的显示尺寸画一次。画布不可见时不画（hidden）；着色器还在编译时稍后再来（compiling）；没有 WebGL2 或编译失败时画不了（unsupported）。 */
export function paintScene(canvas: HTMLCanvasElement, { shader, count = 0, time = 0, points = [], dark = false, paper = '#FFFFFF' }: SceneInput): 'painted' | 'hidden' | 'compiling' | 'unsupported' {
  const width = canvas.clientWidth, height = canvas.clientHeight;
  if (!width || !height) return 'hidden';
  const current = open(), context = canvas.getContext('2d');
  if (!current || !context) return 'unsupported';
  const { program, state, places } = prepare(current, shader);
  if (state !== 'ready') return state === 'compiling' ? 'compiling' : 'unsupported';
  const { gl } = current, at = (name: string) => { if (!places.has(name)) places.set(name, gl.getUniformLocation(program, name)); return places.get(name)!; };
  const scale = Math.min(2, window.devicePixelRatio || 1);
  const w = Math.round(width * scale), h = Math.round(height * scale);
  if (gl.canvas.width !== w || gl.canvas.height !== h) { gl.canvas.width = w; gl.canvas.height = h; }
  gl.viewport(0, 0, w, h); gl.useProgram(program);
  gl.uniform1f(at('S'), scale); gl.uniform1f(at('D'), dark ? 1 : 0); gl.uniform1f(at('C'), count); gl.uniform1f(at('T'), time);
  gl.uniform2f(at('R'), width, height); gl.uniform3fv(at('P'), linear(paper));
  const packed = new Float32Array(pointLimit * 4);
  points.slice(0, pointLimit).forEach((point, i) => packed.set(point, i * 4));
  gl.uniform4fv(at('N'), packed);
  gl.drawArrays(gl.TRIANGLES, 0, 3);
  if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; }
  context.drawImage(gl.canvas, 0, 0);
  return 'painted';
}
