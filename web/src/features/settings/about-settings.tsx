import { Button } from '@astryxdesign/core/Button';
import { VStack } from '@astryxdesign/core/Layout';
import { useTranslator } from '@astryxdesign/core/i18n';
import { AceMusicCredit } from '../../shared/ui/ace-music-credit';
import { RibbonMark } from '../../shared/ui/ribbon-mark';
import { SettingsGroup, SettingsRow } from '../../shared/ui/settings-group';
import { UpdateSettings } from '../update/update-settings';

// 设置 › 关于：标志和一句话介绍，版本与更新，重看开场动画和功能引导，以及许可要求显示的模型署名。
export function AboutSettings() {
  const t = useTranslator();
  return <>
    <VStack className="about-mark" gap={2} hAlign="center">
      <RibbonMark className="about-ribbon" />
      <p className="about-name">yovoice</p>
      <small>{t('@yovoice.intro.tagline')}</small>
    </VStack>
    <UpdateSettings />
    <SettingsGroup>
      <SettingsRow label={t('@yovoice.settings.intro')}>
        <Button size="sm" label={t('@yovoice.settings.introReplay')} onClick={() => window.dispatchEvent(new Event('workbench-show-intro'))} />
      </SettingsRow>
      <SettingsRow label={t('@yovoice.settings.guide')}>
        <Button size="sm" label={t('@yovoice.settings.guideReplay')} onClick={() => window.dispatchEvent(new Event('workbench-show-tour'))} />
      </SettingsRow>
      <SettingsRow label={t('@yovoice.settings.modelCredits')}><AceMusicCredit /></SettingsRow>
    </SettingsGroup>
  </>;
}
