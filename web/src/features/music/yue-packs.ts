import { useCallback, useEffect, useRef, useState } from 'react';
import stylePacks from '@internal/catalog/yue2_styles.json';
import { call } from '../../shared/lib/client';
import type { Activity, Adapter } from '../../shared/workbench';

// YuE2 风格包与已导入的 LoRA：检查器里选用，设置 › 模型 › LoRA 里下载、导入和删除，两处共用这里的目录与列表。
// 风格包目录与 Go 的 internal/catalog/yue2_styles.json 是同一份，说明文字按包 ID 取。
export const packNotes: Record<string, string> = {
  'yue2-instrumental': '@yovoice.lora.pack.instrumental',
  'yue2-instrumental-kto': '@yovoice.lora.pack.instrumentalKto',
  'yue2-real-audio': '@yovoice.lora.pack.realAudio',
  'yue2-ethio': '@yovoice.lora.pack.ethio',
  'yue2-male-voice': '@yovoice.lora.pack.maleVoice',
  'yue2-female-voice': '@yovoice.lora.pack.femaleVoice',
  'yue2-grvl': '@yovoice.lora.pack.grvl',
};
export type Pack = (typeof stylePacks.packs)[number] & { lyrics?: string; trigger?: string };
export const packs = stylePacks.packs as Pack[];

// packAdapters 把风格包的每个文件对上已下载的适配器；没下载的那一项 adapter 为空。
export const packAdapters = (pack: Pack, adapters: Adapter[]) => pack.files.map(file => ({ file, adapter: adapters.find(item => item.pack === pack.id && item.part === file.part) }));

// packSize 是风格包的下载大小：两阶段合一的文件按阶段各列一次，大小只算一次。
export const packSize = (pack: Pack) => [...new Map(pack.files.map(file => [file.sha256, file.size])).values()].reduce((sum, value) => sum + value, 0);

// hasTrigger 判断风格里是否已有触发词（按逗号或空白分开的整词，不分大小写）。
export function hasTrigger(style: string, trigger: string) {
  return style.toLowerCase().split(/[\s,，]+/).includes(trigger.toLowerCase());
}

// downloadingPack 是正在下载的风格包 ID：风格包下载占用模型下载的位置。
export const downloadingPack = (activity?: Activity | null) => activity?.kind === 'download' && activity.status === 'running' ? activity.modelId ?? '' : '';

// useAdapters 读取已导入的适配器列表；风格包下载结束后（包括紧接着开始排队的下一个时）自动刷新。读取失败交给 onError。
export function useAdapters(activity: Activity | null | undefined, onError: (error: unknown) => void) {
  const [adapters, setAdapters] = useState<Adapter[]>([]);
  const report = useRef(onError);
  report.current = onError;
  const refresh = useCallback(() => call<Adapter[]>('adapter.list').then(setAdapters).catch(e => report.current(e)), []);
  useEffect(() => { void refresh(); }, [refresh]);
  const downloading = downloadingPack(activity);
  const previous = useRef(downloading);
  useEffect(() => {
    if (previous.current && previous.current !== downloading) void refresh();
    previous.current = downloading;
  }, [downloading, refresh]);
  return { adapters, refresh, downloading };
}
