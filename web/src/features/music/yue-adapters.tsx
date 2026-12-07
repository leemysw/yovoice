import { useCallback, useEffect, useRef, useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { ProgressBar } from '@astryxdesign/core/ProgressBar';
import { useTranslator } from '@astryxdesign/core/i18n';
import { Download, FolderOpen, Trash2 } from 'lucide-react';
import stylePacks from '@internal/catalog/yue2_styles.json';
import { Selector } from '../../shared/selector';
import { call } from '../../shared/lib/client';
import { formatCallError } from '../../shared/i18n/format';
import { formatBytes } from '../../shared/workbench/format';
import type { Activity, Adapter, Draft } from '../../shared/workbench';

// YuE2 的 LoRA：作曲（第一阶段）决定旋律与编排风格，音色（第二阶段）决定音质与人声质感。
// 文件导入或风格包下载后复制进数据目录，作品只记适配器 ID；每个下拉框只列对应阶段的适配器。
// 风格包目录与 Go 的 internal/catalog/yue2_styles.json 是同一份，说明文字按包 ID 取。
const parts = [{ key: 'ar', label: '@yovoice.lora.ar' }, { key: 'nar', label: '@yovoice.lora.nar' }] as const;
const packNotes: Record<string, string> = {
  'yue2-instrumental': '@yovoice.lora.pack.instrumental',
  'yue2-instrumental-kto': '@yovoice.lora.pack.instrumentalKto',
  'yue2-real-audio': '@yovoice.lora.pack.realAudio',
  'yue2-ethio': '@yovoice.lora.pack.ethio',
  'yue2-male-voice': '@yovoice.lora.pack.maleVoice',
  'yue2-female-voice': '@yovoice.lora.pack.femaleVoice',
  'yue2-grvl': '@yovoice.lora.pack.grvl',
};
type Pack = (typeof stylePacks.packs)[number] & { lyrics?: string; trigger?: string };
const packs = stylePacks.packs as Pack[];

// hasTrigger 判断风格里是否已有触发词（按逗号或空白分开的整词，不分大小写）。
function hasTrigger(style: string, trigger: string) {
  return style.toLowerCase().split(/[\s,，]+/).includes(trigger.toLowerCase());
}

export function YueAdapters({ draft, change, disabled, activity }: { draft: Draft; change: (patch: Partial<Draft>) => void; disabled?: boolean; activity?: Activity | null }) {
  const t = useTranslator();
  const [adapters, setAdapters] = useState<Adapter[]>([]);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const values = draft.modelOptions?.yue2 ?? {};
  const update = (patch: Record<string, string | number>) => change({ modelOptions: { ...draft.modelOptions, yue2: { ...values, ...patch } } });
  const refresh = useCallback(() => call<Adapter[]>('adapter.list').then(setAdapters).catch(e => setError(formatCallError(t, e))), [t]);
  useEffect(() => { void refresh(); }, [refresh]);
  // 风格包下载占用模型下载的位置：结束后刷新列表，失败的原因由全局提示显示。
  const downloading = activity?.kind === 'download' && activity.status === 'running' ? activity.modelId ?? '' : '';
  const previous = useRef(downloading);
  useEffect(() => {
    if (previous.current && !downloading) void refresh();
    previous.current = downloading;
  }, [downloading, refresh]);
  const act = (action: () => Promise<unknown>) => {
    setBusy(true); setError('');
    void action().then(refresh).catch(e => setError(formatCallError(t, e))).finally(() => setBusy(false));
  };
  const importAdapter = () => act(() => call<Adapter | null>('adapter.import'));
  const removeAdapter = (id: string) => act(() => call('adapter.delete', { id }));
  const downloadPack = (id: string) => act(() => call('adapter.downloadPack', { id }));
  const packAdapters = (pack: Pack) => pack.files.map(file => ({ file, adapter: adapters.find(item => item.pack === pack.id && item.part === file.part) }));
  // 应用风格包：把各阶段换成包里的适配器和推荐强度；歌词为空时填上包推荐的段落骨架；
  // 有触发词而风格里还没有时补到风格开头（训练时它在最前面，不写 LoRA 几乎不起作用）。
  const applyPack = (pack: Pack) => {
    const patch: Record<string, string | number> = {};
    for (const { file, adapter } of packAdapters(pack)) if (adapter) { patch[`${file.part}_lora`] = adapter.id; patch[`${file.part}_lora_scale`] = file.scale; }
    const style = draft.text?.trim() ?? '';
    const triggered = pack.trigger && !hasTrigger(style, pack.trigger) ? { text: style ? `${pack.trigger}, ${style}` : pack.trigger } : {};
    change({ modelOptions: { ...draft.modelOptions, yue2: { ...values, ...patch } }, ...triggered, ...(pack.lyrics && !draft.lyrics?.trim() ? { lyrics: pack.lyrics } : {}) });
  };
  const locked = disabled || busy;
  return <VStack gap={3} className="yue-adapters">
    <h3>LoRA</h3>
    {parts.map(part => {
      const id = String(values[`${part.key}_lora`] ?? '');
      const selected = adapters.find(item => item.id === id);
      const missing = id !== '' && !selected;
      const options = [{ value: '', label: t('@yovoice.lora.none') }, ...adapters.filter(item => item.part === part.key).map(item => ({ value: item.id, label: item.name }))];
      return <VStack key={part.key} gap={2}>
        <HStack gap={2} vAlign="end">
          <Selector label={t(part.label)} value={missing ? '' : id} options={options} isDisabled={locked} onChange={value => update({ [`${part.key}_lora`]: value })} />
          {selected ? <Button size="sm" variant="ghost" isIconOnly label={t('@yovoice.lora.delete')} icon={<Trash2 size={16} />} isDisabled={locked} onClick={() => { update({ [`${part.key}_lora`]: '' }); removeAdapter(selected.id); }} /> : null}
        </HStack>
        {missing ? <small className="helper">{t('@yovoice.error.adapterMissing')}</small> : null}
        {selected ? <label className="number-field">{t('@yovoice.lora.scale')}<input type="number" min={-10} max={10} step={0.1} value={Number(values[`${part.key}_lora_scale`] ?? 1)} onChange={event => { if (event.target.value !== '') update({ [`${part.key}_lora_scale`]: Number(event.target.value) }); }} /></label> : null}
      </VStack>;
    })}
    <HStack gap={2}>
      <Button size="sm" variant="secondary" label={t('@yovoice.lora.import')} icon={<FolderOpen size={16} />} isDisabled={locked} onClick={importAdapter} />
    </HStack>
    <small className="helper">{t('@yovoice.lora.importHint')}</small>
    <h3>{t('@yovoice.lora.packs')}</h3>
    {packs.map(pack => {
      const files = packAdapters(pack);
      const ready = files.every(item => item.adapter);
      // 两阶段合一的文件按阶段各列一次，大小只算一次。
      const size = [...new Map(pack.files.map(file => [file.sha256, file.size])).values()].reduce((sum, value) => sum + value, 0);
      const active = downloading === pack.id;
      const applied = ready && files.every(({ file, adapter }) => values[`${file.part}_lora`] === adapter?.id);
      return <VStack key={pack.id} gap={1} className="yue-pack">
        <HStack gap={2} hAlign="between" vAlign="center">
          <a href={pack.link} target="_blank" rel="noreferrer">{pack.name}</a>
          {ready
            ? <Button size="sm" variant={applied ? 'ghost' : 'secondary'} label={t(applied ? '@yovoice.lora.applied' : '@yovoice.lora.apply')} isDisabled={locked || applied} onClick={() => applyPack(pack)} />
            : <Button size="sm" variant="secondary" label={t('@yovoice.lora.download')} icon={<Download size={16} />} isDisabled={locked || downloading !== ''} onClick={() => downloadPack(pack.id)} />}
        </HStack>
        <small>{t(packNotes[pack.id] ?? '')}</small>
        {pack.trigger ? <small className="helper">{t('@yovoice.lora.trigger', { word: pack.trigger })}</small> : null}
        <small className="helper">{pack.author} · {pack.license} · {formatBytes(size)}</small>
        {active ? <ProgressBar label={t('@yovoice.lora.downloading')} isLabelHidden value={activity?.received ?? 0} max={activity?.total || 1} isIndeterminate={!activity?.total} /> : null}
      </VStack>;
    })}
    <small className="helper">{t('@yovoice.lora.license')}</small>
    {error ? <small className="helper" role="alert">{error}</small> : null}
  </VStack>;
}
