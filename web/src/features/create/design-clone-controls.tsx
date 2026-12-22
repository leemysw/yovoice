import { AdvancedSettings, SeedInput, ReferenceVoice } from './shared-controls';
import { ModelOptions } from './model-options';
import { RecognizeField } from './recognize-field';
import { Selector } from '../../shared/selector';
import { VStack } from '@astryxdesign/core/Layout';
import { SegmentedControl, SegmentedControlItem } from '@astryxdesign/core/SegmentedControl';
import { TextArea } from '@astryxdesign/core/TextArea';
import { useTranslator } from '@astryxdesign/core/i18n';
import { isAudio8Model, isDramaModel, isFishModel, isMingModel, isPlapreModel, type Draft, type ModelPackage, type State, type Track } from '../../shared/workbench';
import { overflowTitle } from '../../shared/ui/overflow-title';
import { MingControls, MingTags, mingControlKeys, mingTemplate } from './ming-controls';

// Breeze、Ming、Plapre、Drama、Audio8 与 Fish S2 Pro 共用模式切换；非克隆一侧和参考原文要求按模型区分。
// Drama、Audio8 与 Fish S2 Pro 同源（Fish Audio S2）：默认音色或克隆，克隆必须填原文，没有声音描述。
// Ming 非克隆时按控制方式（声音描述、内置音色、情感等）给出对应设置，两种模式都能插入副语言标签。
export function DesignCloneControls({ draft, model, state, change, chooseVoice, play, advanced, setAdvanced }: {
  draft: Draft; model?: ModelPackage; state: State; change: (patch: Partial<Draft>) => void; chooseVoice: () => void;
  play: (track: Track) => void; advanced: boolean; setAdvanced: (value: boolean) => void;
}) {
  const t = useTranslator();
  const ming = isMingModel(draft.modelId);
  const plapre = isPlapreModel(draft.modelId);
  const audio8 = isAudio8Model(draft.modelId);
  const fish = isFishModel(draft.modelId);
  // fishLike：默认音色 + 必填原文的克隆，Drama、Audio8 与 S2 Pro 一致。
  const fishLike = isDramaModel(draft.modelId) || audio8 || fish;
  const cloning = draft.voiceMode === 'clone';
  const voice = state.voices.find(item => item.id === draft.voiceId);
  return <>
    <VStack gap={3}>
      <h3>{t('@yovoice.vox.generationMode')}</h3>
      <SegmentedControl label={t('@yovoice.vox.generationMode')} size="sm" layout="fill" value={cloning ? 'clone' : 'design'} onChange={value => change({ voiceMode: value as Draft['voiceMode'] })}>
        <SegmentedControlItem onPointerEnter={overflowTitle} value="design" label={t(plapre ? '@yovoice.reference.builtInVoice' : fishLike ? '@yovoice.reference.defaultVoice' : '@yovoice.vox.design')} />
        <SegmentedControlItem onPointerEnter={overflowTitle} value="clone" label={t('@yovoice.vox.clone')} />
      </SegmentedControl>
      {fish ? <small>{t('@yovoice.fish.directionsHelp')}</small> : null}
    </VStack>
    {cloning ? <>
      <ReferenceVoice voice={voice} choose={chooseVoice} play={play} />
      <RecognizeField state={state} voiceId={draft.voiceId} apply={text => change({ referenceText: text.slice(0, 2000) })}>
        <TextArea label={t(ming || plapre ? '@yovoice.reference.transcript' : '@yovoice.vox.referenceText')} description={t(fishLike ? '@yovoice.drama.referenceTextHelp' : ming || plapre ? '@yovoice.reference.transcriptHelp' : '@yovoice.breeze.referenceTextHelp')} isRequired={fishLike} value={draft.referenceText ?? ''} onChange={referenceText => change({ referenceText: referenceText.slice(0, 2000) })} placeholder={t('@yovoice.vox.referenceTextPlaceholder')} rows={3} />
      </RecognizeField>
    </> : null}
    {plapre && !cloning ? <Selector label={t('@yovoice.reference.speaker')} value={draft.speaker || model?.voices?.[0]} options={(model?.voices ?? []).map(value => ({ value, label: value }))} onChange={speaker => change({ speaker })} /> : null}
    {ming && !cloning ? <MingControls draft={draft} change={change} /> : null}
    {!plapre && !fishLike && !ming ? <TextArea label={cloning ? t('@yovoice.vox.styleGuidance') : t('@yovoice.vox.voiceDescription')} description={t('@yovoice.breeze.instructionHelp')} value={draft.voiceDescription ?? ''} onChange={voiceDescription => change({ voiceDescription: voiceDescription.slice(0, 500) })} placeholder={cloning ? t('@yovoice.vox.stylePlaceholder') : t('@yovoice.breeze.voiceDescriptionPlaceholder')} rows={3} /> : null}
    {/* 方言模板不接受目标语言。 */}
    {ming && (cloning || mingTemplate(draft) !== 'dialect') ? <Selector label={t('@yovoice.create.language')} value={draft.synthesisLanguage || 'auto'} options={['auto', 'zh', 'en', 'ja', 'ko', 'de', 'fr', 'es'].map(value => ({ value, label: value === 'auto' ? t('@yovoice.reference.auto') : t(`@yovoice.language.${value}`) }))} onChange={synthesisLanguage => change({ synthesisLanguage })} /> : null}
    {ming ? <MingTags draft={draft} change={change} /> : null}
    <AdvancedSettings open={advanced} onOpenChange={setAdvanced}>
      <ModelOptions draft={draft} omit={ming ? mingControlKeys : []} family={ming ? 'ming3_tts' : plapre ? 'plapre' : audio8 ? 'audio8_tts' : fish ? 'fish_audio' : fishLike ? 'fish_drama3' : 'breeze_tts'} change={change} />
      <SeedInput value={draft.seed} change={change} />
    </AdvancedSettings>
  </>;
}
