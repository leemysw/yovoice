import { test, expect } from '@playwright/test';
import { seedState } from './seed';
import { emptyState } from '../src/shared/workbench';
import { createMusicDraft } from '../src/features/music/music-draft';
import { lyricRows } from '../src/features/music/lyric-timing';

test('分享歌曲到社区：先登录，填写后上传，设置里能看到并删除', async ({ page }, testInfo) => {
  const draft = { ...createMusicDraft('zh-CN'), id: 'e'.repeat(32), title: '夜航', text: 'Mandarin, folk, mandarin, dreamy bamboo flute countermelody over soft rain' };
  const state = emptyState();
  state.drafts = [draft];
  state.history = [{ id: 'song', title: draft.title, fileName: 'song.wav', createdAt: '2026-09-15T12:00:00Z', duration: 4, settings: draft }];
  // 登录会打开浏览器确认页，测试里不真的打开。
  await page.addInitScript(() => { window.open = () => null; });
  await page.goto('/');
  await seedState(page, state); await page.reload();

  // 分享是歌曲版本的主操作，直接放在播放栏上。
  await page.locator('.player .transport').getByRole('button', { name: '分享到社区', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: '分享到社区' });
  // 未登录时只有登录入口；开始后显示要核对的确认码，确认后进入表单。
  await dialog.getByRole('button', { name: '登录' }).click();
  await expect(dialog.getByText(/确认码 ABCD-EFGH/)).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath('login.png') });
  await expect(dialog.getByRole('textbox', { name: '标题' })).toHaveValue('夜航');
  // 这一版的歌词还没对齐：提醒社区页不会显示歌词。
  await expect(dialog.getByRole('note')).toContainText('歌词还没对齐');
  // 不想对齐可以直接跳过：勾上“不带歌词分享”，提醒随之消失；取消勾选又回来。
  const skipLyrics = dialog.getByRole('checkbox', { name: '不带歌词分享' });
  await skipLyrics.check();
  await expect(dialog.getByRole('note')).toHaveCount(0);
  await skipLyrics.uncheck();
  await expect(dialog.getByRole('note')).toContainText('歌词还没对齐');

  // 没同意条款不能分享；默认许可是非商用。
  const submit = dialog.getByRole('button', { name: '分享', exact: true });
  await expect(submit).toBeDisabled();
  await expect(dialog.getByRole('combobox', { name: '使用许可' })).toContainText('仅限非商用');
  // 标签默认带上生成时的短风格标签，重复和太长的不带；用户可以改。
  const tags = dialog.getByRole('textbox', { name: '标签' });
  await expect(tags).toHaveValue('Mandarin, folk');
  await tags.fill('民谣，夜晚');
  // 说明里的“社区条款”就是链接；点链接以外的说明文字即可勾选。
  await expect(dialog.getByRole('link', { name: /社区条款/ })).toHaveAttribute('href', /community\/terms/);
  await dialog.locator('.astryx-text', { hasText: '我有权分享这首歌' }).click({ position: { x: 4, y: 4 } });
  await expect(dialog.getByRole('checkbox', { name: /同意社区条款/ })).toBeChecked();
  await page.screenshot({ path: testInfo.outputPath('form.png') });
  await submit.click();
  await expect(dialog.getByRole('progressbar')).toBeVisible();
  await expect(dialog.getByText(/已提交审核/)).toBeVisible();
  await dialog.getByRole('button', { name: '关闭' }).last().click();
  await expect(dialog).toHaveCount(0);

  // 设置里列出刚分享的作品和审核状态，可以删除，也可以退出登录。
  await page.getByTestId('nav-settings').click();
  await page.getByRole('tab', { name: '社区' }).click();
  const row = page.locator('.settings-row', { hasText: '夜航' });
  await expect(row).toContainText('待审核');
  await page.screenshot({ path: testInfo.outputPath('settings.png') });
  await row.getByRole('button', { name: '删除' }).click();
  await page.getByRole('dialog', { name: '从社区删除' }).getByRole('button', { name: '删除' }).click();
  await expect(page.locator('.settings-row', { hasText: '还没有分享过作品' })).toBeVisible();
  await page.getByRole('button', { name: '退出登录' }).click();
  // 退出后回到空态：一张空唱片、一句说明和登录入口。
  await expect(page.getByRole('heading', { name: '把你的歌放上社区的唱片架' })).toBeVisible();
  await expect(page.getByRole('button', { name: '登录', exact: true })).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath('empty.png') });
});

test('分享对齐过的歌曲时不再提醒对齐歌词', async ({ page }) => {
  const draft = { ...createMusicDraft('zh-CN'), id: 'f'.repeat(32), title: '晚风', lyrics: '[verse]\n晚风吹过街角\n灯一盏盏亮起' };
  const state = emptyState();
  state.drafts = [draft];
  const rows = lyricRows(draft.lyrics);
  state.history = [{ id: 'song', title: '未命名作品', fileName: 'song.wav', createdAt: '2026-09-15T12:00:00Z', duration: 8, settings: { ...draft, title: '未命名作品' }, lyricTimes: rows.map((_, i) => 1 + i * 3) }];
  await page.setViewportSize({ width: 1024, height: 680 });
  await page.addInitScript(() => { window.open = () => null; });
  await page.goto('/');
  await seedState(page, state); await page.reload();

  // 分享是歌曲版本的主操作，直接放在播放栏上。
  await page.locator('.player .transport').getByRole('button', { name: '分享到社区', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: '分享到社区' });
  await dialog.getByRole('button', { name: '登录' }).click();
  // 作品改名后，默认标题取作品当前名称，不再沿用生成时的旧快照标题。
  await expect(dialog.getByRole('textbox', { name: '标题' })).toHaveValue('晚风');
  await expect(dialog.getByRole('note')).toHaveCount(0);
  // 对齐过的歌词默认随歌曲分享，也可以选择不带。
  await expect(dialog.getByRole('checkbox', { name: '不带歌词分享' })).not.toBeChecked();
  // 矮窗口下，条款勾选固定在底栏，与分享按钮始终同时落在弹窗可视区域内。
  await expect(dialog.getByRole('checkbox', { name: /同意社区条款/ })).toBeInViewport();
  await expect(dialog.getByRole('button', { name: '分享', exact: true })).toBeInViewport();
});
