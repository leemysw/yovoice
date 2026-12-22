import { HStack, VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { Check } from 'lucide-react';
import { formatActivity } from '../i18n/format';
import { useEngineStatus } from '../lib/use-engine-status';
import type { Activity } from '../workbench';
import { GenerationStatus } from './generation-status';

const phases = {
  stopped: '@yovoice.runtime.modelAbsent',
  starting: '@yovoice.activity.engineStart',
  ready: '@yovoice.runtime.modelReady',
  unloaded: '@yovoice.runtime.modelUnloaded',
  unloading: '@yovoice.runtime.modelUnloading',
  unknown: '@yovoice.runtime.statusUnknown',
} as const;

export function EngineStatus({ activity, modelId, policy = false }: { activity?: Activity | null; modelId?: string; policy?: boolean }) {
  const t = useTranslator();
  const generating = activity?.status === 'running';
  const status = useEngineStatus(generating);
  let label = activity ? formatActivity(t, activity) : '';
  if (activity?.code === '@yovoice.activity.synthesizing' && status && status.phase !== 'unknown') {
    label = t(status.phase === 'ready' && status.modelId === modelId ? '@yovoice.activity.synthesisRunning' : '@yovoice.activity.modelLoading');
  }
  return <VStack gap={2} data-testid="engine-status">
    {status ? <HStack gap={2} vAlign="center">
      {status.phase === 'ready' ? <Check size={14} aria-hidden /> : null}
      <small role="status">{status.modelName ? `${status.modelName} · ` : ''}{t(phases[status.phase] ?? phases.unknown)}</small>
    </HStack> : null}
    {generating && activity ? <GenerationStatus activity={activity} label={label} /> : null}
    {policy && status && status.phase !== 'unknown' ? <small>{status.idleUnloadSeconds > 0
      ? t('@yovoice.runtime.idlePolicy', { seconds: status.idleUnloadSeconds })
      : t('@yovoice.runtime.idleDisabled')}</small> : null}
  </VStack>;
}
