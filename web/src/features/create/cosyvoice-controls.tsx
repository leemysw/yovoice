import { TextArea } from '@astryxdesign/core/TextArea';
import { useTranslator } from '@astryxdesign/core/i18n';
import type { Draft, State, Track } from '../../shared/workbench';
import { AdvancedSettings, ReferenceVoice, SeedInput } from './shared-controls';
import { ModelOptions } from './model-options';
import { RecognizeField } from './recognize-field';

// CosyVoice 3 总是克隆：参考音频必填，原文可选（填了更像原声），演绎指令可选。
// 填了演绎指令就按指令读（方言、情绪、语速），这时引擎不看原文，原文框停用；语言按正文自动识别。
export function CosyVoiceControls({ draft, state, change, chooseVoice, play, advanced, setAdvanced }: { draft: Draft; state: State; change: (patch: Partial<Draft>) => void; chooseVoice: () => void; play: (track: Track) => void; advanced: boolean; setAdvanced: (open: boolean) => void }) {
  const t = useTranslator();
  const voice = state.voices.find(item => item.id === draft.voiceId);
  const instructed = Boolean(draft.voiceDescription?.trim());
  return <>
    <ReferenceVoice voice={voice} choose={chooseVoice} play={play} />
    <RecognizeField state={state} voiceId={draft.voiceId} apply={text => change({ referenceText: text.slice(0, 2000) })}>
      <TextArea label={t('@yovoice.reference.transcript')} description={t(instructed ? '@yovoice.cosy.transcriptUnused' : '@yovoice.reference.transcriptHelp')} isDisabled={instructed} value={draft.referenceText ?? ''} onChange={referenceText => change({ referenceText: referenceText.slice(0, 2000) })} placeholder={t('@yovoice.vox.referenceTextPlaceholder')} rows={3} />
    </RecognizeField>
    <TextArea label={t('@yovoice.cosy.instruction')} description={t('@yovoice.cosy.instructionHelp')} value={draft.voiceDescription ?? ''} onChange={voiceDescription => change({ voiceDescription: voiceDescription.slice(0, 500) })} placeholder={t('@yovoice.cosy.instructionPlaceholder')} rows={2} />
    <AdvancedSettings open={advanced} onOpenChange={setAdvanced}>
      <ModelOptions draft={draft} family="cosyvoice3" change={change} />
      <SeedInput value={draft.seed} change={change} max={4294967295} />
    </AdvancedSettings>
  </>;
}
