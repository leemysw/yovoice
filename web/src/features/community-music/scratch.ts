import processorUrl from './scratch-processor.js?url';

// 搓碟的声音：手按着唱片转，唱针就按唱片实际转过的角度读这首歌，倒着转就倒着放，快慢跟着手。
// 页面平时用 <audio> 放歌；搓碟的那一会儿换成这里，松手后再交回给 <audio>。
// 声音来自页面已经解码好的单声道采样。

export interface Sound { id: string; samples: Float32Array; rate: number }

export function createScratch() {
  // target 是手最新转到的位置；音频线程还没准备好时先记着，准备好了一起发过去。
  let context: AudioContext | null = null, node: AudioWorkletNode | null = null, loading: Promise<void> | null = null, loaded: Sound | null = null;
  let target = 0, holding = false;

  async function ready() {
    context ??= new AudioContext();
    if (context.state !== 'running') await context.resume();
    const audio = context;
    loading ??= (async () => {
      await audio.audioWorklet.addModule(processorUrl);
      node = new AudioWorkletNode(audio, 'scratch', { outputChannelCount: [2] });
      node.connect(audio.destination);
    })();
    await loading;
  }

  return {
    // 手按上唱片：seconds 是唱针此刻所在的时间。
    async start(sound: Sound, seconds: number) {
      target = seconds;
      holding = true;
      try {
        await ready();
      } catch {
        return;
      }
      if (!node) return;
      if (loaded !== sound) {
        node.port.postMessage({ samples: sound.samples, rate: sound.rate });
        loaded = sound;
      }
      // 准备的这一会儿手可能已经松开了。
      if (holding) node.port.postMessage({ at: seconds, to: target, on: true });
    },
    move(seconds: number) {
      target = seconds;
      if (holding) node?.port.postMessage({ to: seconds });
    },
    stop() {
      holding = false;
      node?.port.postMessage({ on: false });
    },
    close() {
      holding = false;
      void context?.close().catch(() => undefined);
      context = null; node = null; loading = null; loaded = null;
    },
  };
}
