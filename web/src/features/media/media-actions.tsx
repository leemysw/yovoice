import { useState, type ComponentProps } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { DropdownMenu } from '@astryxdesign/core/DropdownMenu';
import { HStack } from '@astryxdesign/core/Layout';
import { AppDialog, ConfirmDelete } from '../../shared/ui/app-dialog';
import { TextInput } from '@astryxdesign/core/TextInput';
import { useTranslator } from '@astryxdesign/core/i18n';
import { FolderOpen, MoreHorizontal, Pencil, Trash2 } from 'lucide-react';
import { call } from '../../shared/lib/client';
import { noticeMessage } from '../../shared/lib/call-error';
import { formatCallError } from '../../shared/i18n/format';
import type { Track } from '../../shared/workbench';

type MenuItems = NonNullable<ComponentProps<typeof DropdownMenu>['items']>;

// 改名、打开位置、删除：默认三个图标按钮；给了 menu 时收进一个“音频操作”菜单，排在 menu 各项后面。
export function MediaActions({ item, beforeDelete, onError, onEdit, menu }: { onEdit?: () => void; menu?: MenuItems; item: Pick<Track, 'id' | 'kind' | 'name'>; beforeDelete: () => void; onError: (message: string) => void }) {
  const t = useTranslator();
  const [action, setAction] = useState<'rename' | 'delete' | null>(null);
  const [name, setName] = useState(item.name);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const noun = item.kind === 'voices' ? t('@yovoice.media.nounVoice') : t('@yovoice.media.nounHistory');
  async function submit() {
    if (busy) return;
    setBusy(true); setError('');
    try {
      // 删除前先停掉它的试听：Windows 上正在播放的文件可能被占用而删不掉。
      if (action === 'delete') beforeDelete();
      await call(action === 'rename' ? 'media.rename' : 'media.delete', { kind: item.kind, id: item.id, name: name.trim() });
      setAction(null);
    } catch (e) { setError(formatCallError(t, e)); }
    finally { setBusy(false); }
  }
  const rename = () => { if (onEdit) { onEdit(); return; } setName(item.name); setError(''); setAction('rename'); };
  const reveal = () => { void call('media.reveal', { kind: item.kind, id: item.id }).catch(e => onError(noticeMessage(e))); };
  const remove = () => { setError(''); setAction('delete'); };
  return <HStack className="media-actions" gap={1}>
    {menu ? <DropdownMenu className="audio-actions-menu" presentation="popover" alignment="end" hasChevron={false} button={{ label: t('@yovoice.history.audioActions'), size: 'sm', variant: 'ghost', isIconOnly: true, icon: <MoreHorizontal /> }} items={[
      ...menu, { type: 'divider' },
      { label: t('@yovoice.project.renameShort'), onClick: rename },
      { label: t('@yovoice.player.reveal'), onClick: reveal },
      { label: t('@yovoice.media.deleteConfirm', { noun }), variant: 'destructive', onClick: remove },
    ]} /> : <>
    <Button label={onEdit ? t('@yovoice.voice.edit') : t('@yovoice.media.rename', { noun, name: item.name })} isIconOnly icon={<Pencil size={15} />} size="sm" variant="ghost" onClick={rename} />
    <Button label={t('@yovoice.media.reveal', { name: item.name })} isIconOnly icon={<FolderOpen size={15} />} size="sm" variant="ghost" onClick={reveal} />
    <Button label={t('@yovoice.media.delete', { noun, name: item.name })} isIconOnly icon={<Trash2 size={15} />} size="sm" variant="ghost" onClick={remove} />
    </>}
    {action === 'delete' ? <ConfirmDelete title={t('@yovoice.media.deleteTitle', { noun })}
      description={t('@yovoice.media.deleteBody', { name: item.name }) + t(item.kind === 'voices' ? '@yovoice.media.deleteVoiceExtra' : '@yovoice.media.deleteHistoryExtra')}
      confirmLabel={t('@yovoice.media.deleteConfirm', { noun })} cancelLabel={t('@yovoice.media.keep', { noun })} busy={busy} error={error} onClose={() => setAction(null)} onConfirm={() => void submit()} /> : null}
    {action === 'rename' ? <AppDialog title={t('@yovoice.media.renameTitle', { noun })} busy={busy} error={error} onClose={() => setAction(null)} actions={<>
      <Button label={t('@yovoice.action.cancel')} isDisabled={busy} onClick={() => setAction(null)} />
      <Button label={t('@yovoice.media.saveName')} variant="primary" isLoading={busy} isDisabled={!name.trim() || name.trim().length > 120} onClick={() => void submit()} />
    </>}><TextInput label={t('@yovoice.media.name')} value={name} onChange={setName} /></AppDialog> : null}
  </HStack>;
}
