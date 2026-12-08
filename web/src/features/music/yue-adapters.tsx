import { useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { Settings2 } from 'lucide-react';
import { Selector } from '../../shared/selector';
import { formatCallError } from '../../shared/i18n/format';
import type { Activity, Draft } from '../../shared/workbench';
import { hasTrigger, packAdapters, packs, useAdapters, type Pack } from './yue-packs';

// YuE2 的 LoRA：作曲（第一阶段）决定旋律与编排风格，音色（第二阶段）决定音质与人声质感。
// 这里只选用：每个下拉框列对应阶段的适配器，已下载的风格包一键套用；
// 下载风格包、导入和删除在设置 › 模型 › LoRA（manage 打开那里）。
const parts = [{ key: 'ar', label: '@yovoice.lora.ar' }, { key: 'nar', label: '@yovoice.lora.nar' }] as const;

export function YueAdapters({ draft, change, disabled, activity, manage }: { draft: Draft; change: (patch: Partial<Draft>) => void; disabled?: boolean; activity?: Activity | null; manage: () => void }) {
  const t = useTranslator();
  const [error, setError] = useState('');
  const { adapters } = useAdapters(activity, e => setError(formatCallError(t, e)));
  const values = draft.modelOptions?.yue2 ?? {};
  const update = (patch: Record<string, string | number>) => change({ modelOptions: { ...draft.modelOptions, yue2: { ...values, ...patch } } });
  // 应用风格包：把各阶段换成包里的适配器和推荐强度；歌词为空时填上包推荐的段落骨架；
  // 有触发词而风格里还没有时补到风格开头（训练时它在最前面，不写 LoRA 几乎不起作用）。
  const applyPack = (pack: Pack) => {
    const patch: Record<string, string | number> = {};
    for (const { file, adapter } of packAdapters(pack, adapters)) if (adapter) { patch[`${file.part}_lora`] = adapter.id; patch[`${file.part}_lora_scale`] = file.scale; }
    const style = draft.text?.trim() ?? '';
    const triggered = pack.trigger && !hasTrigger(style, pack.trigger) ? { text: style ? `${pack.trigger}, ${style}` : pack.trigger } : {};
    change({ modelOptions: { ...draft.modelOptions, yue2: { ...values, ...patch } }, ...triggered, ...(pack.lyrics && !draft.lyrics?.trim() ? { lyrics: pack.lyrics } : {}) });
  };
  const ready = packs.filter(pack => packAdapters(pack, adapters).every(item => item.adapter));
  return <VStack gap={3} className="yue-adapters">
    <HStack gap={2} hAlign="between" vAlign="center">
      <h3>LoRA</h3>
      <Button size="sm" variant="ghost" label={t('@yovoice.lora.manage')} icon={<Settings2 size={16} />} onClick={manage} />
    </HStack>
    {parts.map(part => {
      const id = String(values[`${part.key}_lora`] ?? '');
      const selected = adapters.find(item => item.id === id);
      const missing = id !== '' && !selected;
      const options = [{ value: '', label: t('@yovoice.lora.none') }, ...adapters.filter(item => item.part === part.key).map(item => ({ value: item.id, label: item.name }))];
      return <VStack key={part.key} gap={2}>
        <Selector label={t(part.label)} value={missing ? '' : id} options={options} isDisabled={disabled} onChange={value => update({ [`${part.key}_lora`]: value })} />
        {missing ? <small className="helper">{t('@yovoice.error.adapterMissing')}</small> : null}
        {selected ? <label className="number-field">{t('@yovoice.lora.scale')}<input type="number" min={-10} max={10} step={0.1} value={Number(values[`${part.key}_lora_scale`] ?? 1)} onChange={event => { if (event.target.value !== '') update({ [`${part.key}_lora_scale`]: Number(event.target.value) }); }} /></label> : null}
      </VStack>;
    })}
    <h3>{t('@yovoice.lora.packs')}</h3>
    {ready.length ? ready.map(pack => {
      const applied = packAdapters(pack, adapters).every(({ file, adapter }) => values[`${file.part}_lora`] === adapter?.id);
      return <HStack key={pack.id} gap={2} hAlign="between" vAlign="center" className="yue-pack">
        <span>{pack.name}</span>
        <Button size="sm" variant={applied ? 'ghost' : 'secondary'} label={t(applied ? '@yovoice.lora.applied' : '@yovoice.lora.apply')} isDisabled={disabled || applied} onClick={() => applyPack(pack)} />
      </HStack>;
    }) : <HStack gap={2} hAlign="between" vAlign="center">
      <small className="helper">{t('@yovoice.lora.packsEmpty')}</small>
      <Button size="sm" variant="secondary" label={t('@yovoice.lora.getPacks')} onClick={manage} />
    </HStack>}
    {error ? <small className="helper" role="alert">{error}</small> : null}
  </VStack>;
}
