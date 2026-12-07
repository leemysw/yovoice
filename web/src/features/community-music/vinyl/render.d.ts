// render.js 的类型声明：WebGL2 唱机场景，只声明页面用到的部分。
export interface DeckView {
  thp: number; al: number; zt: number; zoom: number; az: number; el: number; motor: boolean; rpm: number;
  empty?: boolean; bare?: boolean; lift?: number; slide?: [number, number]; tilt?: number; at?: [number, number, number]; dist?: number; shift?: [number, number];
}
export interface RecordCut {
  rTab: Float64Array; thetaEnd: number; warp?: { k: number; amp: number; ph: number }[];
  scratches?: { r0: number; r1: number; phi0: number; phi1: number }[]; condition?: { dust: number }; ecc?: [number, number];
}
export interface GrooveLevels { data: Uint8Array; cols: number; rows: number }
export class Renderer {
  constructor(canvas: HTMLCanvasElement);
  setLabel(canvas: HTMLCanvasElement): void;
  setRecord(record: RecordCut, levels: GrooveLevels): void;
  pick(clientX: number, clientY: number, z?: number): [number, number] | null;
  project(point: [number, number, number]): [number, number];
  armDistance(point: [number, number], alpha: number): number;
  draw(view: DeckView): void;
}
