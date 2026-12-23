import { Theme } from '@astryxdesign/core/theme';
import { Grid } from '@astryxdesign/core/Grid';
import { HStack, StackItem, VStack } from '@astryxdesign/core/Layout';
import { SelectableCard } from '@astryxdesign/core/SelectableCard';
import { Text } from '@astryxdesign/core/Text';
import { useTranslator } from '@astryxdesign/core/i18n';
import { call } from '../../shared/lib/client';
import { withViewTransition } from '../../shared/lib/view-transition';
import { appThemes, type State } from '../../shared/workbench';
import { setThemeChoice, themeEntries, type ThemeChoice } from '../../shared/theme/themes';
import { SceneCanvas } from '../../shared/ui/scene-canvas';
import { SettingsGroup } from '../../shared/ui/settings-group';
import { themeScene, themeSceneIndex } from './theme-scenes';

// 主题的小景，角上留着这套主题的主按钮色和点缀色，选之前就能看到换过去的颜色。跟随系统用浅色一套的颜色。
function ThemePreview({ option }: { option: ThemeChoice }) {
  const entry = themeEntries[option === 'system' ? 'paper' : option];
  return <Theme theme={entry.theme} mode={entry.dark ? 'dark' : 'light'}>
    <VStack className="settings-theme-preview" gap={0} aria-hidden>
      <SceneCanvas className="settings-theme-scene" shader={themeScene} count={themeSceneIndex[option]} />
      <HStack className="settings-theme-colors" gap={1} vAlign="center">
        <StackItem as="span" className="settings-theme-action" />
        <StackItem as="span" className="settings-theme-dot" />
      </HStack>
    </VStack>
  </Theme>;
}

// 设置 › 常规 › 外观：卡片单选主题，点一下立即换色（视图过渡淡入），同时保存到偏好；保存失败时退回原来的主题。
export function AppearanceSettings({ state, run }: { state: State; run: (task: () => Promise<unknown>) => void }) {
  const t = useTranslator();
  const preferences = state.preferences;
  const current: ThemeChoice = preferences.theme ?? 'system';
  const choose = (choice: ThemeChoice) => {
    if (choice === current) return;
    const theme = choice === 'system' ? undefined : choice;
    withViewTransition(() => setThemeChoice(theme), 'theme');
    run(async () => {
      try { await call('preferences.save', { ...preferences, theme }); }
      catch (error) { setThemeChoice(preferences.theme); throw error; }
    });
  };
  const options: ThemeChoice[] = ['system', ...appThemes];
  return <SettingsGroup title={t('@yovoice.settings.appearance')}>
    <VStack className="settings-row settings-theme" gap={3}>
      <VStack className="settings-row-label" gap={1}>
        <p className="settings-row-title">{t('@yovoice.settings.theme')}</p>
        <small>{t('@yovoice.settings.themeHint')}</small>
      </VStack>
      <Grid columns={{ minWidth: 168 }} gap={3} data-testid="theme-options">
        {options.map(option => {
          const name = t(option === 'system' ? '@yovoice.settings.themeSystem' : `@yovoice.settings.theme.${option}`);
          const hint = option === 'system' ? t('@yovoice.settings.themeSystemHint') : t(themeEntries[option].dark ? '@yovoice.settings.themeDark' : '@yovoice.settings.themeLight');
          return <SelectableCard key={option} label={name} isSelected={option === current} onChange={() => choose(option)} padding={2}>
            <VStack gap={2}>
              <ThemePreview option={option} />
              <VStack gap={0}>
                <Text weight="semibold">{name}</Text>
                <Text type="supporting">{hint}</Text>
              </VStack>
            </VStack>
          </SelectableCard>;
        })}
      </Grid>
    </VStack>
  </SettingsGroup>;
}
