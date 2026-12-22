import { test, expect } from '@playwright/test';
import { seedState } from './seed';
import { createDraft, emptyState } from '../src/shared/workbench';
import { createMusicDraft } from '../src/features/music/music-draft';

const voices = [{ id: 'c'.repeat(32), name: '甲', fileName: 'a.wav', duration: 5 }, { id: 'd'.repeat(32), name: '乙', fileName: 'b.wav', duration: 5, referenceText: '乙的原文' }];

// 改词换唱：缺模型时带去下载；换音色时参考原文跟着换；结果是同一作品的新版本。
test('改词换唱先补齐模型、歌词与原文，再存成新版本', async ({ page }, testInfo) => {
  const draft = { ...createMusicDraft('zh-CN'), id: 'a'.repeat(32), title: '夏夜', lyrics: '[Verse]\n原来的词' };
  const state = emptyState();
  state.drafts = [draft];
  state.voices = voices;
  state.history = [{ id: 'v1', title: draft.title, fileName: 'v1.wav', createdAt: '2026-09-15T10:00:00Z', duration: 30, settings: { ...draft } }];
  state.models = [{ id: 'yingmusic-singer-plus-q8', path: 'YingMusic', managed: true }];
  await seedState(page, state);
  await page.goto('/');
  await page.locator('.player .transport').getByRole('button', { name: '音频操作', exact: true }).click();
  await page.getByRole('menuitem', { name: '改词换唱…' }).click();
  const dialog = page.getByRole('dialog', { name: /改词换唱/ });
  const start = dialog.getByRole('button', { name: '开始演唱' });
  // 没装人声分离模型：提示下载；录音只有人声时不需要它。
  await expect(dialog.getByRole('note')).toContainText('BS-RoFormer');
  await expect(start).toBeDisabled();
  await dialog.getByRole('checkbox', { name: '录音里只有人声，没有伴奏' }).click();
  await expect(dialog.getByRole('note')).toHaveCount(0);
  // 第一个音色没有原文，换成有原文的才能开始。
  await expect(start).toBeDisabled();
  await dialog.getByRole('combobox', { name: '音色' }).click();
  await page.getByRole('option', { name: '乙' }).click();
  await expect(dialog.getByRole('textbox', { name: /参考音频原文/ })).toHaveValue('乙的原文');
  await dialog.getByRole('textbox', { name: /新歌词/ }).fill('春风吹过');
  await dialog.screenshot({ path: testInfo.outputPath('relyric-dialog.png') });
  await start.click();
  await expect(dialog).toHaveCount(0);
  // 改词换唱的版本暂不能分享到社区：播放栏和版本菜单都没有入口，原版本照常可以分享。
  await expect(page.locator('.player .player-share')).toHaveCount(0);
  await page.getByRole('button', { name: '历史版本' }).click();
  await expect(page.locator('.history-item')).toHaveCount(2);
  await expect(page.locator('.history-item').first()).toContainText('改词换唱');
  await expect(page.locator('.history-item').first()).toContainText('春风吹过');
  await expect(page.locator('.history-item').first()).toContainText('YingMusic');
  const share = page.getByRole('menuitem', { name: '分享到社区' });
  await page.locator('.history-item').first().getByRole('button', { name: '音频操作' }).click();
  await expect(page.getByRole('menuitem', { name: '改词换唱…' })).toBeVisible();
  await expect(share).toHaveCount(0);
  await page.keyboard.press('Escape');
  await page.locator('.history-item').last().getByRole('button', { name: '音频操作' }).click();
  await expect(share).toBeVisible();
});

// 换音色：历史页可以直接选一段录音，不需要先有版本，也不需要原文。
test('历史页上传录音换音色', async ({ page }, testInfo) => {
  const draft = { ...createDraft(false, 'zh-CN'), id: 'a'.repeat(32), title: '问候', text: '你好' };
  const state = emptyState();
  state.drafts = [draft];
  state.voices = voices;
  state.models = [{ id: 'cosyvoice3-0.5b-q8', path: 'CosyVoice3', managed: true }];
  await seedState(page, state);
  await page.goto('/');
  await page.getByRole('button', { name: '历史生成' }).click();
  await page.getByRole('button', { name: '给录音换音色' }).click();
  const dialog = page.getByRole('dialog', { name: /换音色/ });
  const start = dialog.getByRole('button', { name: '开始转换' });
  await expect(start).toBeDisabled();
  await dialog.locator('input[type=file]').setInputFiles({ name: '采访.wav', mimeType: 'audio/wav', buffer: Buffer.from('RIFF') });
  await dialog.screenshot({ path: testInfo.outputPath('convert-dialog.png') });
  await start.click();
  await expect(dialog).toHaveCount(0);
  await expect(page.locator('.history-item')).toHaveCount(1);
  await expect(page.locator('.history-item')).toContainText('采访');
  // 历史里能看出这条换过音色，标的是实际用的模型。
  await expect(page.locator('.history-item')).toContainText('换音色');
  await expect(page.locator('.history-item')).toContainText('CosyVoice');
});
