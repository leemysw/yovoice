import type { ReactNode } from 'react';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { SceneCanvas } from '../../shared/ui/scene-canvas';
import { pageScenes, type PageSceneKind } from '../library/page-scenes';

// 空作品的开头页：标题、一句说明和几种开始方式落在左下，背后是这一类作品的画。
export function StartPage({ title, hint, children }: { title: string; hint: string; children: ReactNode }) {
  return <VStack className="start-page" gap={4} hAlign="start" vAlign="end">
    <VStack gap={2}><h2>{title}</h2><p>{hint}</p></VStack>
    <HStack gap={2} wrap="wrap">{children}</HStack>
  </VStack>;
}

// 开头页背后的画：放在滚动区外层，不被它裁掉。
export function StartScene({ kind, count = 1 }: { kind: PageSceneKind; count?: number }) {
  const { shader, points } = pageScenes[kind];
  return <SceneCanvas className="start-scene" shader={shader} points={points} count={count} />;
}
