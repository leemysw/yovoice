import { lazy, Suspense, useEffect, useState, type ReactNode } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { TabList, Tab } from '@astryxdesign/core/TabList';
import { AppDialog } from '../../shared/ui/app-dialog';
import { Selector } from '../../shared/selector';
import { Text } from '@astryxdesign/core/Text';
import { TextInput } from '@astryxdesign/core/TextInput';
import { Switch } from '@astryxdesign/core/Switch';
import { useTranslator } from '@astryxdesign/core/i18n';
import { ArrowLeft, Bot, Box, Captions, Cpu, Disc3, FolderCog, FolderOpen, HardDrive, Info, Keyboard, Library, MessageCircle, Palette, Plug, ScrollText, SlidersHorizontal } from 'lucide-react';
import { call, isLinux, isMac } from '../../shared/lib/client';
import { aiServiceHidden, featureHidden, runtimeStatus, type EngineInfo, type ModelPackage, type State, type Draft, type UiLocale, modelTab, modelTabs, type ModelKind } from '../../shared/workbench';
import { CallError } from '../../shared/lib/call-error';
import { useHotkeyAria, useHotkeyText, withHotkey } from '../../shared/hotkeys/hotkeys';
import { uiLocales } from '../../shared/i18n/locale';
import { AISettings } from './ai-settings';
import { LocalModelSources } from './local-model-sources';
import { ModelGroups } from './model-list';
import { DefaultModels } from './default-models';
import { LoraLibrary } from './lora-library';
import { SettingsGroup, SettingsRow } from '../../shared/ui/settings-group';
import { overflowTitle } from '../../shared/ui/overflow-title';
import { LocalAPISettings } from './local-api-settings';
import { StorageSettings } from './storage-settings';
import { LogViewer } from './log-viewer';
import { AboutSettings } from './about-settings';
import { SettingsNav, type SettingsSectionGroup } from './settings-nav';
import { SettingsScene } from './settings-scene';
import { AssistantSettings } from './assistant-settings';
import { CommunitySettings } from '../community/community-settings';
import { EngineRuntimeSettings } from './engine-runtime-settings';
import { FeatureSettings } from './feature-settings';
import { AppearanceSettings } from './appearance-settings';
import { TranscribeSettings } from './transcribe-settings';
import { HotkeySettings } from './hotkey-settings';

// 资源表格依赖较多，切到资源页时才加载。
const AssetsPage = lazy(() => import('../library/assets-page').then(module => ({ default: module.AssetsPage })));

function Panel({ id, label, className = '', children }: { id: string; label: string; className?: string; children: ReactNode }) {
  return <VStack className={`settings-panel ${className}`} gap={6} id={`${id}-panel`} role="tabpanel" aria-label={label}>{children}</VStack>;
}

// 设置页：打开时不显示应用侧栏，左边是分组导航和返回，右边是当前这一页；页头的画随所在的页变化。
export function Settings({ state, catalog, engine, draft, run, focus, active, onError, openProject, back }: {
  focus?: { tab: string; modelId: string; request: number }; state: State; catalog: ModelPackage[]; engine: EngineInfo; draft: Draft; run: (task: () => Promise<unknown>) => void;
  active: boolean; onError: (error: string) => void; openProject: (id: string) => void; back: () => void;
}) {
  const t = useTranslator();
  const [license, setLicense] = useState<string | null>(null);
  const [tab, setTab] = useState('general'); const busy = state.activity?.status === 'running'; const modelBusy = state.modelActivity?.status === 'running';
  const recoveringModels = busy && state.activity?.kind === 'import' && !state.activity.modelId;
  // 模型页上方是共用的下载设置，下面按用途分子页，第一页是各件事默认用哪个模型；从别处带着模型跳来时直接打开它所在的子页。
  const [kind, setKind] = useState<ModelKind>('default-models');
  useEffect(() => {
    if (!focus) return;
    if (modelTabs.includes(focus.tab)) { setTab('models'); setKind(focus.tab as ModelKind); } else setTab(focus.tab);
  }, [focus]);
  const musicHidden = featureHidden(state.preferences, 'music');
  // 音乐类的子页（音乐模型、编曲音色、LoRA）随音乐功能一起隐藏。
  const musicKinds: ModelKind[] = ['music-models', 'soundfonts', 'lora-models'];
  const shownKind: ModelKind = musicHidden && musicKinds.includes(kind) ? 'voice-models' : kind;
  const kindLabel: Record<ModelKind, string> = { 'default-models': t('@yovoice.settings.tabDefaultModels'), 'voice-models': t('@yovoice.settings.tabModels'), 'music-models': t('@yovoice.settings.tabMusicModels'), soundfonts: t('@yovoice.settings.tabSoundfonts'), 'lora-models': t('@yovoice.settings.tabLora'), 'asr-models': t('@yovoice.settings.tabAsrModels') };
  useEffect(() => {
    if (!focus || tab !== 'models') return;
    const row = Array.from(document.querySelectorAll<HTMLElement>('[data-model-ids]')).find(row => row.dataset.modelIds?.split(' ').includes(focus.modelId));
    row?.scrollIntoView({ block: 'nearest' });
  }, [focus, tab, shownKind]);
  const preferences = state.preferences;
  const [proxyURL, setProxyURL] = useState(preferences.proxyURL ?? '');
  const [savingProxy, setSavingProxy] = useState(false);
  const proxyEnabled = preferences.proxyEnabled ?? !!preferences.proxyURL;
  const saveProxy = (enabled: boolean, address = proxyURL.trim()) => run(async () => {
    setSavingProxy(true);
    try { await call('preferences.save', { ...preferences, proxyURL: address, proxyEnabled: enabled }); }
    finally { setSavingProxy(false); }
  });
  useEffect(() => setProxyURL(preferences.proxyURL ?? ''), [preferences.proxyURL]);
  const runtime = runtimeStatus(state, engine);
  // 显示已安装内核的版本；尚未安装时显示将要安装的推荐版本。
  const runtimeVersion = state.runtimeVersion ?? engine.version;
  const backLabel = t('@yovoice.character.close'), backKeys = useHotkeyText('global.back'), backAria = useHotkeyAria('global.back');
  // 顺序就是页头那排推子的顺序：每一页对应一根，隐藏的页照样占位，太阳的位置不随功能开关变。
  const all: SettingsSectionGroup[] = [
    { id: 'app', title: t('@yovoice.settings.groupApp'), sections: [
      { id: 'general', label: t('@yovoice.settings.tabGeneral'), icon: SlidersHorizontal },
      { id: 'appearance', label: t('@yovoice.settings.appearance'), icon: Palette },
      { id: 'hotkeys', label: t('@yovoice.hotkeys.title'), icon: Keyboard },
    ] },
    { id: 'create', title: t('@yovoice.settings.groupCreate'), sections: [
      { id: 'models', label: t('@yovoice.settings.tabModelLibrary'), icon: Box },
      { id: 'engine', label: t('@yovoice.settings.tabEngine'), icon: Cpu },
      { id: 'transcribe', label: t('@yovoice.settings.transcribe'), icon: Captions },
    ] },
    { id: 'connect', title: t('@yovoice.settings.groupConnect'), sections: [
      { id: 'ai', label: t('@yovoice.settings.tabAI'), icon: Bot },
      { id: 'assistant', label: t('@yovoice.assistant.title'), icon: MessageCircle },
      { id: 'community', label: t('@yovoice.community.settings'), icon: Disc3 },
      { id: 'local-api', label: t('@yovoice.settings.localApi'), icon: Plug },
    ] },
    { id: 'data', title: t('@yovoice.settings.groupData'), sections: [
      { id: 'storage', label: t('@yovoice.settings.storageGroup'), icon: HardDrive },
      { id: 'assets', label: t('@yovoice.nav.assets'), icon: Library },
      { id: 'logs', label: t('@yovoice.settings.tabLogs'), icon: ScrollText },
    ] },
    { id: 'about', sections: [{ id: 'about', label: t('@yovoice.settings.tabAbout'), icon: Info }] },
  ];
  const hidden = new Set([aiServiceHidden(preferences) && 'ai', featureHidden(preferences, 'assistant') && 'assistant', featureHidden(preferences, 'transcribe') && 'transcribe']);
  const groups = all.map(group => ({ ...group, sections: group.sections.filter(section => !hidden.has(section.id)) }));
  const order = all.flatMap(group => group.sections);
  const current = order.find(section => section.id === tab && !hidden.has(tab)) ?? order[0];
  return <VStack className="settings-page" gap={0}>
    <SettingsScene page={order.indexOf(current)} />
    <HStack className="settings-layout" gap={8}>
      <VStack className="settings-side" gap={4}>
        <Button data-testid="settings-back" className="settings-back" size="sm" variant="ghost" icon={<ArrowLeft />} label={backLabel} tooltip={withHotkey(backLabel, backKeys, undefined)} aria-keyshortcuts={backAria} onClick={back} />
        <h1>{t('@yovoice.settings.title')}</h1>
        <SettingsNav label={t('@yovoice.settings.title')} groups={groups} value={current.id} onChange={setTab} />
      </VStack>
      <VStack className="settings-content grow" gap={5}>
        <h2>{current.label}</h2>
        {current.id === 'general' ? <Panel id="general" label={current.label}>
          <SettingsGroup>
            <SettingsRow label={t('@yovoice.settings.uiLocale')}>
              <Selector data-testid="ui-locale" size="sm" label={t('@yovoice.settings.uiLocale')} isLabelHidden value={preferences.uiLocale}
                options={uiLocales.map(locale => ({ value: locale.id, label: locale.name }))}
                onChange={uiLocale => run(() => call('preferences.save', { ...preferences, uiLocale: uiLocale as UiLocale }))} width="calc(var(--spacing-10) * 5)" />
            </SettingsRow>
            <SettingsRow label={t('@yovoice.settings.proxy')} hint={t('@yovoice.settings.proxyHint')}>
              <TextInput size="sm" label={t('@yovoice.settings.proxyAddress')} isLabelHidden value={proxyURL} onChange={setProxyURL} onBlur={event => {
                // 点击开关时由开关一起保存地址，避免失焦保存抢先禁用开关。
                if (event.relatedTarget?.getAttribute('role') === 'switch') return;
                if (proxyURL.trim() !== (preferences.proxyURL ?? '')) saveProxy(proxyEnabled && !!proxyURL.trim());
              }} placeholder="http://127.0.0.1:7890" isDisabled={savingProxy} width="calc(var(--spacing-10) * 6)" />
              <Switch label={t('@yovoice.settings.proxyEnabled')} isLabelHidden value={proxyEnabled} isLoading={savingProxy} isDisabled={savingProxy || (!proxyEnabled && !proxyURL.trim())} onChange={enabled => saveProxy(enabled)} />
            </SettingsRow>
          </SettingsGroup>
          <FeatureSettings state={state} run={run} />
        </Panel> : current.id === 'appearance' ? <Panel id="appearance" label={current.label}><AppearanceSettings state={state} run={run} /></Panel>
          : current.id === 'hotkeys' ? <HotkeySettings state={state} run={run} active={active} />
          : current.id === 'models' ? <Panel id="models" label={current.label}>
          <TabList className="model-kinds" size="sm" value={shownKind} onChange={value => setKind(value as ModelKind)} role="tablist">
            {(['default-models', 'voice-models', 'music-models', 'soundfonts', 'lora-models', 'asr-models'] as const).filter(value => !musicHidden || !musicKinds.includes(value))
              .map(value => <Tab key={value} value={value} label={kindLabel[value]} panelId={`${value}-panel`} />)}
          </TabList>
          <VStack gap={6} id={`${shownKind}-panel`} role="tabpanel" aria-label={kindLabel[shownKind]}>
            {shownKind === 'default-models' ? <>
              <DefaultModels state={state} catalog={catalog} musicHidden={musicHidden} run={run} open={setKind} />
              <SettingsGroup title={t('@yovoice.settings.downloads')}>
                <SettingsRow label={t('@yovoice.settings.downloadSource')}>
                  <Selector size="sm" label={t('@yovoice.settings.downloadSource')} isLabelHidden value={preferences.downloadSource} options={[{ value: 'modelscope', label: t('@yovoice.settings.source.modelscope') }, { value: 'huggingface', label: t('@yovoice.settings.source.huggingface') }, { value: 'mirror', label: t('@yovoice.settings.source.mirror') }]} onChange={downloadSource => run(() => call('preferences.save', { ...preferences, downloadSource }))} width="calc(var(--spacing-10) * 5)" className="download-source" />
                </SettingsRow>
                <SettingsRow className="settings-directory" label={t('@yovoice.settings.modelDirectory')} hint={<Text type="inherit" color="inherit" className="model-path" onPointerEnter={overflowTitle}>{preferences.modelDirectory ?? t('@yovoice.settings.defaultDirectory')}</Text>}>
                  <Button size="sm" label={t('@yovoice.settings.changeLocation')} icon={<FolderCog size={16} />} isDisabled={modelBusy || recoveringModels} onClick={() => run(() => call('model.directory'))} />
                  <Button size="sm" label={t('@yovoice.settings.openFolder')} icon={<FolderOpen size={16} />} onClick={() => run(() => call('model.directory.open'))} />
                </SettingsRow>
                <SettingsRow label={t('@yovoice.settings.localSources')}>
                  <LocalModelSources catalog={catalog} busy={busy || modelBusy} />
                </SettingsRow>
              </SettingsGroup>
            </>
              : shownKind === 'lora-models' ? <LoraLibrary state={state} />
              : <ModelGroups key={shownKind} models={catalog.filter(model => modelTab(model.family) === shownKind)} state={state} draft={draft} run={run} focus={focus?.modelId} />}
          </VStack>
          {shownKind === 'soundfonts' || shownKind === 'default-models' || shownKind === 'lora-models' ? null : <HStack className="settings-footnote" gap={3} vAlign="center" wrap="wrap"><small>{t('@yovoice.settings.licenseBlurb')}</small><Button size="sm" label={t('@yovoice.settings.licenseButton')} variant="ghost" onClick={() => run(async () => { const response = await fetch('./model-license.txt'); if (!response.ok) throw new CallError('@yovoice.error.licenseReadFailed'); setLicense(await response.text()); })} /></HStack>}
        </Panel> : current.id === 'engine' ? <Panel id="engine" label={current.label} className="engine-settings">
          <SettingsGroup title={<>audio.cpp{runtimeVersion ? <small className="model-size">{runtimeVersion}</small> : null}</>}>
            <SettingsRow className="engine-setting-row" label={t('@yovoice.settings.computeDevice')}>
              <Selector size="sm" label={t('@yovoice.settings.computeDevice')} isLabelHidden value={preferences.backend} options={[{ value: 'cpu', label: 'CPU' }, ...(isMac ? [{ value: 'metal', label: 'Apple GPU · Metal' }] : [...(isLinux ? [] : [{ value: 'cuda', label: 'NVIDIA GPU · CUDA 12.4' }, { value: 'cuda13', label: 'NVIDIA GPU · CUDA 13.3' }]), { value: 'vulkan', label: t('@yovoice.settings.backend.vulkan') }])]} onChange={backend => run(() => call('preferences.save', { ...preferences, backend }))} width="calc(var(--spacing-10) * 6)" className="compute-device" />
            </SettingsRow>
            {preferences.backend === 'cuda' || preferences.backend === 'cuda13' ? <SettingsRow className="engine-setting-row" label={t('@yovoice.settings.performanceFirst')} hint={t('@yovoice.settings.performanceFirstHint')}>
              <Switch size="sm" label={t('@yovoice.settings.performanceFirst')} isLabelHidden htmlName="performanceFirst" value={preferences.performanceFirst ?? false} onChange={performanceFirst => run(() => call('preferences.save', { ...preferences, performanceFirst }))} />
            </SettingsRow> : null}
            <SettingsRow className="engine-setting-row" label={t('@yovoice.settings.runtime')} hint={runtime === 'ready' ? t('@yovoice.settings.runtimeReady') : runtime === 'upgradable' ? t('@yovoice.settings.runtimeUpgradable', { version: engine.version }) : runtime === 'outdated' ? t('@yovoice.settings.runtimeOutdated', { version: engine.minimum }) : t('@yovoice.settings.runtimeMissing')}>
              <Button size="sm" label={runtime === 'ready' ? t('@yovoice.settings.reinstallRuntime') : runtime === 'missing' ? t('@yovoice.settings.installRuntime') : t('@yovoice.settings.updateRuntime', { version: engine.version })} isDisabled={busy} onClick={() => run(() => call('runtime.install'))} />
            </SettingsRow>
          </SettingsGroup>
          {runtime !== 'missing' ? <EngineRuntimeSettings state={state} catalog={catalog} run={run} /> : null}
        </Panel> : current.id === 'transcribe' ? <Panel id="transcribe" label={current.label}><TranscribeSettings state={state} run={run} /></Panel>
          : current.id === 'ai' ? <AISettings state={state} run={run} focus={focus} active={active} />
          : current.id === 'assistant' ? <AssistantSettings state={state} run={run} />
          : current.id === 'community' ? <CommunitySettings state={state} run={run} />
          : current.id === 'local-api' ? <Panel id="local-api" label={current.label}><LocalAPISettings run={run} /></Panel>
          : current.id === 'storage' ? <Panel id="storage" label={current.label}><StorageSettings state={state} run={run} busy={busy || modelBusy} /></Panel>
          : current.id === 'assets' ? <Suspense fallback={<p role="status">{t('@yovoice.app.loading')}</p>}><AssetsPage state={state} active={active} run={run} onError={onError} openProject={openProject} /></Suspense>
          : current.id === 'logs' ? <LogViewer run={run} /> : <Panel id="about" label={current.label}><AboutSettings /></Panel>}
      </VStack>
    </HStack>

    {license ? <AppDialog title={t('@yovoice.settings.licenseTitle')} width={680} onClose={() => setLicense(null)} actions={<Button label={t('@yovoice.settings.closeLicense')} onClick={() => setLicense(null)} />}><pre className="license-text">{license}</pre></AppDialog> : null}
  </VStack>;
}
