import { useMemo } from 'react';
import { manifest } from '../lib/humation/assets';
import { createAvatar, fnv1a } from '../lib/humation/create-avatar';
import { nexusParts } from '../lib/humation/nexus-parts';

const assets = { ...manifest, parts: [...manifest.parts, ...nexusParts] };
// 沿用 Nexus 的素材背景色，资源 ID 决定头像，重命名和刷新不会改变。
const backgrounds = ['8B3DFF', 'B5A1F7', '96C9F4', '8ED9C4', 'F3CE75', 'F6A6B2', 'F5B58C', 'C2D98B'];
// 故事里按说话人的颜色给底色（speakerVoice 的 0–5），和台词圆点、时间线波形同一色系。
const voiceBackgrounds = ['F5B58C', '96C9F4', '8ED9C4', 'B5A1F7', 'F6A6B2', 'C2D98B'];

export function SeededAvatar({ seed, voice }: { seed: string; voice?: number }) {
  const src = useMemo(() => createAvatar(assets, {
    seed,
    background: voice === undefined ? backgrounds[fnv1a(`${seed}:background`) % backgrounds.length] : voiceBackgrounds[voice],
  }).toDataUri(), [seed, voice]);
  return <img className="library-avatar" src={src} alt="" />;
}
