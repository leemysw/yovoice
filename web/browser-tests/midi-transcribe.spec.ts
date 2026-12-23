import { test, expect } from '@playwright/test';
import { seedState } from './seed';
import { emptyState } from '../src/shared/workbench';
import { createMusicDraft } from '../src/features/music/music-draft';

// 转为 MIDI：先选模型、乐器和对齐方式（记在本机），结果作为编曲作品打开，可在“节拍与小节”面板纠正节拍。
test('转为 MIDI 先选选项并记住；编曲页的节拍面板可改速度、拍号并撤销', async ({ page }, testInfo) => {
  const draft = { ...createMusicDraft('zh-CN'), id: 'a'.repeat(32) };
  const state = emptyState();
  state.drafts = [draft];
  state.history = [{ id: 'v1', title: draft.title, fileName: 'v1.wav', createdAt: '2026-09-15T10:00:00Z', duration: 30, settings: { ...draft } }];
  state.models = [{ id: 'muscriptor-small-f32', path: 'MuScriptor-Small-GGUF', managed: true }, { id: 'muscriptor-medium-f32', path: 'MuScriptor-Small-GGUF', managed: true }];
  await seedState(page, state);
  await page.goto('/');

  const openDialog = async () => {
    await page.locator('.player .transport').getByRole('button', { name: '音频操作', exact: true }).click();
    await page.getByRole('menuitem', { name: /^转为 MIDI/ }).click();
    const dialog = page.getByRole('dialog', { name: /转为 MIDI/ });
    await expect(dialog).toBeVisible();
    return dialog;
  };
  let dialog = await openDialog();
  // 装了两个模型时默认用大的；只转选中的乐器组时，一组都没选不能开始。
  await expect(dialog.getByRole('combobox', { name: '模型' })).toContainText('MuScriptor Medium');
  await dialog.getByRole('radio', { name: '只转这些' }).click();
  await expect(dialog.getByRole('button', { name: '开始转换' })).toBeDisabled();
  await dialog.getByRole('button', { name: '键盘' }).click();
  await dialog.getByRole('button', { name: '贝斯' }).click();
  // 对齐默认自动，按演奏挑网格。
  await expect(dialog.getByRole('combobox', { name: '对齐节拍' })).toContainText('自动');
  await dialog.getByRole('combobox', { name: '对齐节拍' }).click();
  await page.getByRole('option', { name: '十六分音符' }).click();
  await dialog.getByRole('button', { name: '取消' }).click();
  await expect(dialog).toHaveCount(0);

  // 取消不记；重新打开后再开始，选择会记住。
  dialog = await openDialog();
  await expect(dialog.getByRole('button', { name: '键盘' })).toHaveCount(0);
  await dialog.getByRole('radio', { name: '只转这些' }).click();
  await dialog.getByRole('button', { name: '键盘' }).click();
  await dialog.getByRole('combobox', { name: '对齐节拍' }).click();
  await page.getByRole('option', { name: '十六分音符' }).click();
  await dialog.screenshot({ path: testInfo.outputPath('midi-dialog.png') });
  await dialog.getByRole('button', { name: '开始转换' }).click();

  // 结果一并打开分轨工作台；关掉后在编曲页看到节拍面板。
  const studio = page.getByRole('dialog', { name: `分轨 · ${draft.title} MIDI` });
  await expect(studio).toBeVisible();
  await studio.getByRole('button', { name: '关闭', exact: true }).click();
  const panel = page.getByRole('group', { name: '节拍与小节' });
  await expect(panel).toContainText('♩=100 · 4/4 · 速度跟随录音');
  // 平时只有一行检测结果，点“调整”才展开设置。
  await expect(panel.getByRole('combobox')).toHaveCount(0);
  await panel.getByRole('button', { name: '调整', exact: true }).click();
  await expect(panel.getByRole('combobox', { name: '对齐节拍' })).toContainText('十六分音符');
  await expect(panel.getByRole('combobox', { name: '对齐力度' })).toContainText('100%');

  // 演奏忽快忽慢时可以改成整首一个速度，再切回来。
  await panel.getByRole('combobox', { name: '速度变化' }).click();
  await page.getByRole('option', { name: '一个速度' }).click();
  await expect(panel).toContainText('♩=100 · 4/4 · 按一个速度排');
  await panel.getByRole('combobox', { name: '速度变化' }).click();
  await page.getByRole('option', { name: '跟着演奏' }).click();
  await expect(panel).toContainText('♩=100 · 4/4 · 速度跟随录音');

  await page.screenshot({ path: testInfo.outputPath('score-timing.png') });
  await panel.getByRole('button', { name: '速度加倍' }).click();
  await expect(panel).toContainText('♩=200 · 4/4');
  await panel.getByRole('combobox', { name: '拍号' }).click();
  await page.getByRole('option', { name: '3/4' }).click();
  await expect(panel).toContainText('♩=200 · 3/4');
  await panel.getByRole('button', { name: '撤销' }).click();
  await expect(panel).toContainText('♩=200 · 4/4');
  await panel.getByRole('button', { name: '恢复检测结果' }).click();
  await expect(panel).toContainText('♩=100 · 4/4');

  // 整理音符：自动对齐显示挑中的网格；去掉开头空小节后提示乐谱从原曲哪里开始。
  await panel.getByRole('combobox', { name: '对齐节拍' }).click();
  await page.getByRole('option', { name: '自动' }).click();
  await expect(panel.getByRole('combobox', { name: '对齐节拍' })).toContainText('自动（十六分音符）');
  await panel.getByRole('combobox', { name: '补齐短休止' }).click();
  await page.getByRole('option', { name: '八分以内' }).click();
  await expect(panel.getByRole('combobox', { name: '补齐短休止' })).toContainText('八分以内');
  await panel.getByRole('switch', { name: '去掉开头空小节' }).click();
  await expect(panel.getByRole('note')).toContainText('乐谱从原曲 2.0 秒处开始');

  // 开始时的选择记在本机，下次打开对话框沿用。
  expect(await page.evaluate(() => JSON.parse(localStorage.getItem('yovoice.midi.options') ?? '{}'))).toMatchObject({ model: 'muscriptor-medium-f32', pick: true, groups: ['keys'], quantize: 4 });
});
