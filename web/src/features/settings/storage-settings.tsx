import { useEffect, useState, type CSSProperties } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, StackItem, VStack } from '@astryxdesign/core/Layout';
import { ProgressBar } from '@astryxdesign/core/ProgressBar';
import { StatusDot } from '@astryxdesign/core/StatusDot';
import { Text } from '@astryxdesign/core/Text';
import { useTranslator } from '@astryxdesign/core/i18n';
import { FolderCog, FolderOpen, RefreshCw, Trash2 } from 'lucide-react';
import { call, parseCallError } from '../../shared/lib/client';
import { formatCallError } from '../../shared/i18n/format';
import { formatBytes, type CleanupReport, type StorageInfo, type State } from '../../shared/workbench';
import { overflowTitle } from '../../shared/ui/overflow-title';
import { AppDialog } from '../../shared/ui/app-dialog';
import { SettingsGroup, SettingsRow } from '../../shared/ui/settings-group';

// 设置 › 存储：各类占用、数据目录路径、更改存储位置、打开目录和清理残留。
export function StorageSettings({ state, run, busy }: { state: State; run: (task: () => Promise<unknown>) => void; busy?: boolean }) {
  const t = useTranslator();
  const [info, setInfo] = useState<StorageInfo | null>(null);
  // 读取失败时保留分组并显示原因与重试，而不是让整组设置悄悄消失。
  const [loadError, setLoadError] = useState<unknown>(null);
  const [cleaning, setCleaning] = useState(false);
  const [relocating, setRelocating] = useState(false);
  const [cleanupMessage, setCleanupMessage] = useState<string | null>(null);

  const refresh = () => {
    call<StorageInfo>('storage.info').then(next => { setInfo(next); setLoadError(null); }).catch(setLoadError);
  };

  useEffect(() => {
    refresh();
  }, []);

  if (!info) {
    return loadError ? <SettingsGroup>
      <SettingsRow label={t('@yovoice.settings.storageDirectory')} hint={formatCallError(t, parseCallError(loadError))}>
        <Button size="sm" label={t('@yovoice.app.pageError.retry')} icon={<RefreshCw size={16} />} onClick={refresh} />
      </SettingsRow>
    </SettingsGroup> : null;
  }

  const changeLocation = () => run(async () => {
    setRelocating(true);
    try {
      await call('storage.directory');
      refresh();
    } finally {
      setRelocating(false);
    }
  });

  const openFolder = () => run(async () => {
    await call('storage.directory.open');
  });

  const cleanup = () => run(async () => {
    setCleaning(true);
    setCleanupMessage(null);
    try {
      const res = await call<CleanupReport>('storage.cleanup');
      refresh();
      if (res && res.cleanedCount > 0) {
        setCleanupMessage(t('@yovoice.settings.cleanupSuccess', {
          count: res.cleanedCount,
          size: formatBytes(res.freedBytes),
        }));
      } else {
        setCleanupMessage(t('@yovoice.settings.cleanupEmpty'));
      }
    } finally {
      setCleaning(false);
    }
  });

  const breakdown = t('@yovoice.settings.storageBreakdown', {
    total: formatBytes(info.totalBytes),
    models: formatBytes(info.modelsBytes),
    outputs: formatBytes(info.outputsBytes),
    voices: formatBytes(info.voicesBytes),
    downloads: formatBytes(info.downloadsBytes),
  });

  // 颜色跟着类别走，不随大小换；目录里不属于这四类的（工程、日志等）算作其他。
  const parts = [
    { key: 'models', label: t('@yovoice.settings.tabModelLibrary'), bytes: info.modelsBytes },
    { key: 'outputs', label: t('@yovoice.assets.kind.generation'), bytes: info.outputsBytes },
    { key: 'voices', label: t('@yovoice.assets.kind.voice'), bytes: info.voicesBytes },
    { key: 'cache', label: t('@yovoice.settings.storageCache'), bytes: info.downloadsBytes },
  ];
  const rest = info.totalBytes - parts.reduce((sum, part) => sum + part.bytes, 0);
  const shown = [...parts, { key: 'other', label: t('@yovoice.stems.name.other'), bytes: rest }].filter(part => part.bytes > 0);

  const activity = state.activity;
  // 只在服务端真正开始复制后显示进度弹窗；选择目录的系统对话框打开期间不遮挡界面。
  const showRelocateDialog = activity?.kind === 'relocate' && activity.status === 'running';
  const relocateTotal = activity?.total && activity.total > 0 ? activity.total : 0;

  return <><VStack className="storage-usage" gap={3}>
    <VStack gap={0}>
      <small>{t('@yovoice.settings.storageUsed')}</small>
      <p className="storage-total">{formatBytes(info.totalBytes)}</p>
    </VStack>
    <HStack className="storage-bar" gap={0} role="img" aria-label={breakdown}>
      {shown.map(part => <StackItem key={part.key} as="span" data-part={part.key} style={{ '--part': part.bytes } as CSSProperties} />)}
    </HStack>
    <HStack className="storage-legend" gap={5} wrap="wrap" aria-hidden>
      {shown.map(part => <HStack key={part.key} gap={2} vAlign="center" data-part={part.key}><small>{part.label}</small><small className="storage-size">{formatBytes(part.bytes)}</small></HStack>)}
    </HStack>
  </VStack>
  <SettingsGroup description={t('@yovoice.settings.storageRelocateHint')}>
    <SettingsRow
      className="settings-directory"
      label={t('@yovoice.settings.storageDirectory')}
      hint={<VStack gap={1}>
        <Text type="inherit" color="inherit" className="model-path" onPointerEnter={overflowTitle}>{info.root}</Text>
        {info.pendingPath ? <HStack gap={1} vAlign="center">
          <StatusDot variant="warning" label={t('@yovoice.settings.storageRelocatePending')} />
          <Text type="inherit" color="inherit">{t('@yovoice.settings.storageRelocatePending')}</Text>
        </HStack> : null}
      </VStack>}
    >
      <Button
        size="sm"
        label={t('@yovoice.settings.changeLocation')}
        icon={<FolderCog size={16} />}
        isDisabled={busy || relocating || !!info.pendingPath}
        isLoading={relocating}
        onClick={changeLocation}
      />
      <Button
        size="sm"
        label={t('@yovoice.settings.openFolder')}
        icon={<FolderOpen size={16} />}
        onClick={openFolder}
      />
    </SettingsRow>
    <SettingsRow
      label={t('@yovoice.settings.cleanupResiduals')}
      hint={cleanupMessage ? <VStack gap={1}>
        <Text type="inherit" color="inherit">{t('@yovoice.settings.cleanupResidualsHint')}</Text>
        <Text type="inherit" color="inherit">{cleanupMessage}</Text>
      </VStack> : t('@yovoice.settings.cleanupResidualsHint')}
    >
      <Button
        size="sm"
        label={t('@yovoice.settings.cleanupResiduals')}
        icon={<Trash2 size={16} />}
        isLoading={cleaning}
        isDisabled={busy || cleaning}
        onClick={cleanup}
      />
    </SettingsRow>

    {showRelocateDialog ? <AppDialog
      title={t('@yovoice.settings.relocatingTitle')}
      width={460}
      busy={true}
      onClose={() => {}}
    >
      <VStack gap={3}>
        <p>{t('@yovoice.settings.relocatingHint')}</p>
        <ProgressBar label={t('@yovoice.settings.relocatingTitle')} isLabelHidden value={activity?.received ?? 0} max={relocateTotal || 1} isIndeterminate={!relocateTotal} />
        {relocateTotal ? <HStack hAlign="between">
          <small>{formatBytes(activity?.received ?? 0)} / {formatBytes(relocateTotal)}</small>
          <small>{Math.round(((activity?.received ?? 0) / relocateTotal) * 100)}%</small>
        </HStack> : null}
      </VStack>
    </AppDialog> : null}
  </SettingsGroup></>;
}
