import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { useTranslator, type TranslatorFn } from '@astryxdesign/core/i18n';
import { formatBytes, isSoundFont, type GenerationGap, type State } from '../../shared/workbench';
import { overflowTitle } from '../../shared/ui/overflow-title';

export const gapTitle = (t: TranslatorFn, gap: GenerationGap) => t(gap.need === 'model' ? isSoundFont(gap.modelId) ? '@yovoice.create.needSoundFont' : '@yovoice.create.needModel'
  : gap.need === 'engine' ? '@yovoice.create.needEngine' : '@yovoice.create.needEngineUpdate');

/** 生成按钮下方的一张小票：写明还缺哪个模型或引擎，撕口右边是去补齐的按钮；那个模型正在下载时，底边是下载进度。 */
export function GenerationGapHint({ gap, state, resolve }: { gap: GenerationGap; state: State; resolve: () => void }) {
  const t = useTranslator();
  const { need, model, version } = gap;
  const activity = state.modelActivity;
  const downloading = need === 'model' && activity?.status === 'running' && activity.kind === 'download' && activity.modelId === gap.modelId;
  const detail = need === 'engine' ? 'audio.cpp' : need === 'engineUpdate' ? t('@yovoice.create.needVersion', { version: version ?? '' })
    : model ? [model.name, isSoundFont(model.id) ? '' : model.precision, formatBytes(model.size)].filter(Boolean).join(' · ') : gap.modelId;
  return <HStack className="generation-gap" gap={0} data-need={need}>
    <VStack className="generation-gap-body grow" gap={0}>
      <small role="status">{downloading ? t('@yovoice.settings.download.running') : gapTitle(t, gap)}</small>
      <b onPointerEnter={overflowTitle}>{detail}</b>
    </VStack>
    <HStack className="generation-gap-stub" gap={0} vAlign="center">
      <Button size="sm" variant="ghost" label={t(need === 'model' ? '@yovoice.score.downloadSoundFont' : need === 'engine' ? '@yovoice.create.installEngine' : '@yovoice.music.updateEngine')} onClick={resolve} />
    </HStack>
    {downloading && activity.total > 0 ? <progress className="generation-gap-progress" aria-label={t('@yovoice.settings.download.running')} max={activity.total} value={activity.received} /> : null}
  </HStack>;
}
