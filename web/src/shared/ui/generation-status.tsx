import { HStack, VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { LoaderCircle } from 'lucide-react';
import { useElapsed } from '../lib/use-elapsed';
import { formatTime, type Activity } from '../workbench';
import { Dawn } from './dawn';

/** 生成按钮下方的进行状态：一幅随进度升起的日出，下面写着此刻在做什么和已用时间。 */
export function GenerationStatus({ activity, label }: { activity: Activity; label: string }) {
  const t = useTranslator();
  const elapsed = useElapsed(true, activity.startedAt);
  // 多句或多候选有真实总量；单次离线请求没有总步数，沿用等待态而不按时间推算百分比。
  return <VStack gap={2}>
    <Dawn label={label} value={activity.total > 1 ? Math.min(1, activity.received / activity.total) : undefined} />
    <HStack className="generation-status" gap={2} vAlign="center">
      <LoaderCircle size={14} className="generation-spinner" aria-hidden />
      <small className="grow" role="status">{label}</small>
      <small className="generation-elapsed" aria-label={t('@yovoice.create.elapsed')}>{formatTime(elapsed)}</small>
    </HStack>
  </VStack>;
}
