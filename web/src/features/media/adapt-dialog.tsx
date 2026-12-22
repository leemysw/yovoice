import { useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { CheckboxInput } from '@astryxdesign/core/CheckboxInput';
import { FileInput } from '@astryxdesign/core/FileInput';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { TextArea } from '@astryxdesign/core/TextArea';
import { useTranslator } from '@astryxdesign/core/i18n';
import catalog from '@internal/catalog/catalog.json';
import { Selector } from '../../shared/selector';
import { AppDialog } from '../../shared/ui/app-dialog';
import { formatCallError } from '../../shared/i18n/format';
import { adaptAudio } from '../../shared/lib/client';
import { maxUploadBytes } from '../../shared/lib/upload-limit';
import type { Generation, State } from '../../shared/workbench';
import { RecognizeField } from '../create/recognize-field';

/** 要处理的内容：voice 换音色、lyrics 改词换唱；item 为空时在对话框里选一段录音，结果归入作品 projectId。 */
export type AdaptTarget = { kind: 'voice' | 'lyrics'; projectId: string; item?: Generation };

const familyOf = (id: string) => catalog.models.find(model => model.id === id)?.family ?? '';
// 每种处理缺哪个模型：families 里装了任意一个就行，model 是没装时带去下载的那个。
const needs = {
  voice: [{ families: ['cosyvoice3'], model: 'cosyvoice3-0.5b-q8', message: '@yovoice.error.convertModelRequired' }],
  lyrics: [{ families: ['yingmusic_singer_plus'], model: 'yingmusic-singer-plus-q8', message: '@yovoice.error.relyricModelRequired' },
    { families: ['bs_roformer', 'lyric_align'], model: 'bs-roformer-q8', message: '@yovoice.error.relyricSeparatorRequired', split: true }],
} as { [kind in AdaptTarget['kind']]: { families: string[]; model: string; message: string; split?: boolean }[] };

/** 换音色与改词换唱共用的对话框：选录音、选音色，改词时再填新歌词和参考原文。处理在后台运行，结果是一个新版本。 */
export function AdaptDialog({ target, title, state, openModel, onClose }: { target: AdaptTarget; title?: string; state: State; openModel: (id: string) => void; onClose: () => void }) {
  const t = useTranslator();
  const { kind, item, projectId } = target;
  const singing = kind === 'lyrics', group = singing ? 'relyric' : 'convert';
  const initial = state.voices.find(voice => voice.id === item?.settings.voiceId) ?? state.voices[0];
  const [voiceId, setVoiceId] = useState(initial?.id ?? '');
  const [file, setFile] = useState<File | null>(null);
  const [lyrics, setLyrics] = useState(item?.settings.lyrics ?? '');
  const [reference, setReference] = useState(initial?.referenceText ?? '');
  const [acapella, setAcapella] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const missing = needs[kind].find(need => !(need.split && acapella) && !state.models.some(model => need.families.includes(familyOf(model.id))));
  const ready = !!voiceId && (!!item || !!file) && (!singing || !!lyrics.trim() && !!reference.trim());
  const start = async () => {
    setSending(true); setError('');
    try {
      await adaptAudio(kind, { id: item?.id ?? '', projectId, voiceId, ...(singing ? { lyrics, referenceText: reference, acapella } : {}) }, file);
      onClose();
    } catch (e) { setError(formatCallError(t, e)); setSending(false); }
  };
  return <AppDialog title={t(`@yovoice.${group}.title`)} subtitle={title} width={520} onClose={onClose} actions={<>
    <Button label={t('@yovoice.action.cancel')} onClick={onClose} />
    <Button label={t(`@yovoice.${group}.start`)} variant="primary" isLoading={sending} isDisabled={!ready || !!missing || state.activity?.status === 'running'} onClick={() => void start()} />
  </>}>
    <small className="helper">{t(`@yovoice.${group}.description`)}</small>
    {missing ? <HStack role="note" gap={3} vAlign="center" hAlign="between">
      <small className="helper">{t(missing.message)}</small>
      <Button size="sm" label={t('@yovoice.adapt.getModel')} onClick={() => { onClose(); openModel(missing.model); }} />
    </HStack> : null}
    {item ? null : <FileInput maxSize={maxUploadBytes} label={t(`@yovoice.${group}.file`)} mode="dropzone" value={file} accept="audio/*,.aac,.m4a,.mp3,.wav,.flac,.ogg,.opus,.aiff,.aif,.wma,.webm"
      placeholder={t('@yovoice.voice.dropAudio')} onChange={files => setFile((Array.isArray(files) ? files[0] : files) ?? null)} />}
    {state.voices.length ? <Selector label={t('@yovoice.adapt.voice')} value={voiceId} width="100%" options={state.voices.map(voice => ({ value: voice.id, label: voice.name }))}
      onChange={id => { setVoiceId(id); setReference(state.voices.find(voice => voice.id === id)?.referenceText ?? ''); }} />
      : <small className="helper" role="note">{t('@yovoice.adapt.noVoice')}</small>}
    {singing ? <VStack gap={4}>
      <RecognizeField state={state} voiceId={voiceId} apply={setReference}>
        <TextArea label={t('@yovoice.adapt.reference')} description={t('@yovoice.adapt.referenceHint')} rows={2} value={reference} onChange={setReference} />
      </RecognizeField>
      <TextArea label={t('@yovoice.relyric.lyrics')} description={t('@yovoice.relyric.lyricsHint')} rows={6} value={lyrics} onChange={setLyrics} />
      <CheckboxInput label={t('@yovoice.relyric.acapella')} value={acapella} onChange={setAcapella} />
    </VStack> : null}
    {error ? <small role="alert" className="dialog-error">{error}</small> : null}
  </AppDialog>;
}
