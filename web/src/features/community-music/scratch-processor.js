// 搓碟在音频线程里跑的部分（AudioWorklet），和落地页社区页的同一段。
// 页面的内容安全策略不允许 blob: 脚本，所以单独放成文件，由 scratch.ts 以同源地址加载。
// 读头追着手的位置走，差得越多走得越快，像唱盘被手拖着、带一点惯性。
class Scratch extends AudioWorkletProcessor {
  constructor() {
    super();
    this.samples = null; this.rate = 1; this.pos = 0; this.target = 0; this.speed = 0;
    this.on = false; this.gain = 0; this.x1 = 0; this.y1 = 0; this.low = 0;
    this.port.onmessage = ({ data }) => {
      if (data.samples) { this.samples = data.samples; this.rate = data.rate; }
      if ('at' in data) { this.pos = this.target = data.at * this.rate; this.speed = 0; }
      if ('to' in data) this.target = data.to * this.rate;
      if ('on' in data) this.on = data.on;
    };
  }
  process(_, outputs) {
    const out = outputs[0], left = out[0], samples = this.samples;
    if (!samples) return true;
    const ratio = this.rate / sampleRate, lag = 0.03 * sampleRate, follow = 1 / (0.006 * sampleRate), fade = 1 / (0.012 * sampleRate);
    const last = samples.length - 2;
    for (let i = 0; i < left.length; i++) {
      const want = Math.max(-10 * ratio, Math.min(10 * ratio, (this.target - this.pos) / lag));
      this.speed += (want - this.speed) * follow;
      this.pos = Math.max(0, Math.min(last, this.pos + this.speed));
      const at = Math.floor(this.pos), part = this.pos - at;
      const raw = samples[at] + (samples[at + 1] - samples[at]) * part;
      // 停住不动时读头停在一个采样上，滤掉这点直流，免得松手时咔哒一声。
      const y = raw - this.x1 + 0.995 * this.y1;
      this.x1 = raw; this.y1 = y;
      // 唱针刮过纹路的声音偏闷，削掉一点高频。
      this.low += (y - this.low) * 0.55;
      this.gain += ((this.on ? 1 : 0) - this.gain) * fade;
      // 甩得很快时声音会冲过满幅，柔和地压住，不让它破音。
      left[i] = Math.tanh(this.low * this.gain * 0.9);
    }
    for (let c = 1; c < out.length; c++) out[c].set(left);
    return true;
  }
}
registerProcessor('scratch', Scratch);
