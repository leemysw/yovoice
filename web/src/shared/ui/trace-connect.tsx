import { useCallback, useEffect, useRef, useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { ArrowUpRight, Link2 } from 'lucide-react';
import { call } from '../lib/client';
import { formatCallError } from '../i18n/format';
import type { AIProvider } from '../workbench';

// Trace Engine 一键连接：本地服务申请密钥，这里显示需要核对的代码并逐次询问是否已批准。
// 取消或离开页面后不再询问，服务端也随之结束，之后批准也不会保存；窗口关闭由宿主取消。
export function TraceConnect({ variant = 'primary', active, onConnected }: { variant?: 'primary' | 'secondary'; active: boolean; onConnected: (provider: AIProvider) => void }) {
  const t = useTranslator();
  const [phase, setPhase] = useState<'idle' | 'opening' | 'waiting'>('idle');
  const [code, setCode] = useState('');
  const [error, setError] = useState('');
  // 每次连接一个编号，取消或被取代后旧的连接不再更新界面，也不影响新的连接。
  const attempt = useRef('');

  const stop = useCallback(() => {
    const id = attempt.current;
    attempt.current = '';
    if (id) void call('ai.trace.cancel', { id }).catch(() => undefined);
  }, []);
  useEffect(() => stop, [stop]);
  // 离开设置后页面只是隐藏，不会卸载。
  useEffect(() => { if (!active) { stop(); setPhase('idle'); } }, [active, stop]);

  async function connect() {
    const id = crypto.randomUUID();
    attempt.current = id;
    setPhase('opening'); setCode(''); setError('');
    try {
      const reply = await call<{ code: string }>('ai.trace.connect', { id });
      if (attempt.current !== id) return;
      setCode(reply.code); setPhase('waiting');
      let result: { provider: AIProvider | null; cancelled?: boolean };
      do {
        result = await call<typeof result>('ai.trace.poll', { id });
        if (attempt.current !== id) return;
      } while (!result.provider && !result.cancelled);
      if (result.provider) onConnected(result.provider);
    } catch (e) {
      if (attempt.current !== id) return;
      setError(formatCallError(t, e));
    }
    attempt.current = ''; setPhase('idle');
  }

  return <VStack gap={2}>
    <HStack gap={2} vAlign="center" wrap="wrap">
      <Button size="sm" variant={variant} icon={<Link2 />} label={t('@yovoice.ai.trace.connect')} isLoading={phase !== 'idle'} isDisabled={phase !== 'idle'} onClick={() => void connect()} />
      {phase === 'idle'
        ? <Button className="ai-link" size="sm" variant="ghost" label={t('@yovoice.ai.trace.download')} endContent={<ArrowUpRight size={14} />} onClick={() => window.open('https://www.yourtraceapp.com/engine/', '_blank', 'noopener')} />
        : <Button size="sm" variant="ghost" label={t('@yovoice.action.cancel')} onClick={() => { stop(); setPhase('idle'); }} />}
    </HStack>
    {phase === 'waiting' ? <code className="ai-value ai-trace-code">{code}</code> : null}
    <small role="status">{t(phase === 'idle' ? '@yovoice.ai.trace.hint' : phase === 'opening' ? '@yovoice.ai.trace.opening' : '@yovoice.ai.trace.waiting')}</small>
    {error ? <small className="ai-composer-error" role="alert">{error}</small> : null}
  </VStack>;
}
