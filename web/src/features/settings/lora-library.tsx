import { useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { ProgressBar } from '@astryxdesign/core/ProgressBar';
import { useTranslator } from '@astryxdesign/core/i18n';
import { Download, FolderOpen, Trash2 } from 'lucide-react';
import { call } from '../../shared/lib/client';
import { formatCallError } from '../../shared/i18n/format';
import { formatBytes, type Adapter, type State } from '../../shared/workbench';
import { SettingsGroup } from '../../shared/ui/settings-group';
import { packAdapters, packNotes, packs, packSize, useAdapters } from '../music/yue-packs';

// 设置 › 模型 › LoRA：YuE2 的社区风格包下载与删除，自己训练或下载的 LoRA 文件导入与删除。
// 在音乐检查器里只选用，这里管理文件；两处共用 music/yue-packs 的目录与列表。
const partLabel = { ar: '@yovoice.lora.ar', nar: '@yovoice.lora.nar' } as const;

export function LoraLibrary({ state }: { state: State }) {
  const t = useTranslator();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const { adapters, refresh, downloading } = useAdapters(state.modelActivity, e => setError(formatCallError(t, e)));
  // 风格包和模型共用下载队列：别的模型或风格包在下载时排队，等前面的下完自动开始；导入模型时不能开始。
  const queueBlocked = state.modelActivity?.status === 'running' && state.modelActivity.kind !== 'download';
  const act = (action: () => Promise<unknown>) => {
    setBusy(true); setError('');
    void action().then(refresh).catch(e => setError(formatCallError(t, e))).finally(() => setBusy(false));
  };
  const removeAll = (items: Adapter[]) => act(async () => { for (const item of items) await call('adapter.delete', { id: item.id }); });
  const imported = adapters.filter(item => !item.pack);
  const packRow = (pack: (typeof packs)[number]) => {
    const files = packAdapters(pack, adapters);
    const owned = files.flatMap(item => item.adapter ? [item.adapter] : []);
    const ready = files.every(item => item.adapter);
    const active = downloading === pack.id;
    const queued = state.queuedPacks?.includes(pack.id) ?? false;
    const activity = state.modelActivity;
    return <VStack className="model-row settings-row" data-pack-id={pack.id} data-installed={ready} key={pack.id} gap={3}>
      <HStack className="model-summary" gap={4} vAlign="center" wrap="wrap">
        <VStack className="grow" gap={1}>
          <HStack gap={2} vAlign="center" wrap="wrap">
            <a className="settings-row-title" href={pack.link} target="_blank" rel="noreferrer">{pack.name}</a>
            <small className="model-size">{formatBytes(packSize(pack))}</small>
            {ready ? <small className="ready">{t('@yovoice.settings.verified')}</small> : null}
          </HStack>
          <small>{t(packNotes[pack.id] ?? '')}</small>
          {pack.trigger ? <small>{t('@yovoice.lora.trigger', { word: pack.trigger })}</small> : null}
          <small>{pack.author} · {pack.license}</small>
        </VStack>
        <HStack gap={2} vAlign="center">
          {/* 下载到一半（只有一个阶段的文件）时也可以删掉已有的部分重来。 */}
          {owned.length ? <Button size="sm" variant="ghost" label={t('@yovoice.lora.deletePack')} icon={<Trash2 size={16} />} isDisabled={busy || active} onClick={() => removeAll(owned)} /> : null}
          {queued ? <>
            <small>{t('@yovoice.settings.download.queued')}</small>
            <Button size="sm" variant="secondary" label={t('@yovoice.settings.cancelDownload')} isDisabled={busy} onClick={() => act(() => call('adapter.unqueuePack', { id: pack.id }))} />
          </> : ready || active ? null : <Button size="sm" label={t('@yovoice.lora.download')} icon={<Download size={16} />} isDisabled={busy || queueBlocked} onClick={() => act(() => call('adapter.downloadPack', { id: pack.id }))} />}
        </HStack>
      </HStack>
      {active ? <VStack className="model-download" gap={2} role="status" aria-label={t('@yovoice.lora.downloading')}>
        <HStack hAlign="between" gap={3}><small>{t('@yovoice.lora.downloading')}</small><small className="model-size">{formatBytes(activity?.received ?? 0)} / {formatBytes(activity?.total || packSize(pack))}</small></HStack>
        <ProgressBar label={t('@yovoice.lora.downloading')} isLabelHidden value={activity?.received ?? 0} max={activity?.total || 1} isIndeterminate={!activity?.total} />
      </VStack> : null}
    </VStack>;
  };
  return <>
    <SettingsGroup title={t('@yovoice.lora.packs')} className="model-list lora-packs">{packs.map(packRow)}</SettingsGroup>
    <SettingsGroup title={t('@yovoice.lora.imported')} className="model-list lora-imported"
      actions={<Button size="sm" label={t('@yovoice.lora.import')} icon={<FolderOpen size={16} />} isDisabled={busy} onClick={() => act(() => call<Adapter | null>('adapter.import'))} />}>
      {imported.length ? imported.map(item => <HStack className="model-row settings-row" data-adapter-id={item.id} key={item.id} gap={4} vAlign="center" wrap="wrap">
        <VStack className="grow" gap={1}>
          <HStack gap={2} vAlign="center" wrap="wrap">
            <p className="settings-row-title">{item.name}</p>
            <small className="model-size">{formatBytes(item.size)}</small>
          </HStack>
          <small>{t(partLabel[item.part])}</small>
        </VStack>
        <Button size="sm" variant="ghost" label={t('@yovoice.lora.delete')} icon={<Trash2 size={16} />} isDisabled={busy} onClick={() => removeAll([item])} />
      </HStack>) : <p className="settings-row model-search-empty">{t('@yovoice.lora.importedEmpty')}</p>}
      <small className="settings-row">{t('@yovoice.lora.importHint')}</small>
    </SettingsGroup>
    {error ? <small className="helper" role="alert">{error}</small> : null}
    <HStack className="settings-footnote" gap={3} vAlign="center" wrap="wrap"><small>{t('@yovoice.lora.license')}</small></HStack>
  </>;
}
