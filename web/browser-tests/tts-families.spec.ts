import { test, expect } from '@playwright/test';
import { seedState } from './seed';
import { emptyState } from '../src/shared/workbench';

async function openModel(page: Parameters<typeof seedState>[0], modelId: string, patch: Partial<ReturnType<typeof emptyState>['drafts'][number]> = {}, install: Partial<ReturnType<typeof emptyState>> = {}) {
  const state = Object.assign(emptyState(), install);
  Object.assign(state.drafts[0], { modelId, text: '测试正文。' }, patch);
  await seedState(page, state);
  await page.goto('/');
}

// 模型和推理引擎都已就绪。
const engineReady = { runtimePath: 'runtime', runtimeBackend: 'cpu', runtimeVersion: 'v9.0.0' };
const ready = (modelId: string) => ({ ...engineReady, models: [{ id: modelId, path: modelId, managed: true }] });

test('生成前先补模型、再装引擎，最后才要参考音频，按钮下方写明缺什么', async ({ page }) => {
  const gap = page.locator('.generation-gap'), generate = page.getByRole('button', { name: '生成语音', exact: true });
  await openModel(page, 'xtts-v2-q8');
  await expect(gap).toContainText('先下载模型，才能生成');
  await expect(gap).toContainText('XTTS');
  await generate.click();
  await expect(page.getByRole('tab', { name: '语音模型', exact: true, selected: true })).toBeVisible();
  await openModel(page, 'xtts-v2-q8', {}, { models: ready('xtts-v2-q8').models });
  await expect(gap).toContainText('先安装推理引擎，才能生成');
  await gap.getByRole('button', { name: '安装', exact: true }).click();
  await expect(page.getByRole('tab', { name: '推理引擎', exact: true, selected: true })).toBeVisible();
  await openModel(page, 'xtts-v2-q8', {}, ready('xtts-v2-q8'));
  await expect(gap).toHaveCount(0);
  await generate.click();
  await expect(page.getByRole('dialog').getByRole('heading', { name: '选择参考音频', exact: true })).toBeVisible();
});

test('Voxtral 按语言分组选择内置音色', async ({ page }) => {
  await openModel(page, 'voxtral-tts-4b-q8');
  const speaker = page.getByRole('combobox', { name: '内置音色', exact: true });
  await expect(speaker).toContainText('casual_male');
  await speaker.click();
  await expect(page.getByRole('option', { name: 'fr_female', exact: true })).toBeVisible();
  await expect(page.getByRole('option', { name: 'hi_female', exact: true })).toBeVisible();
  await page.getByRole('option', { name: 'fr_female', exact: true }).click();
  await expect(speaker).toContainText('fr_female');
  await expect.poll(() => page.evaluate(() => JSON.parse(localStorage.getItem('voice-workbench-v1') ?? '{}').drafts?.[0]?.speaker)).toBe('fr_female');
});

test('Plapre 在内置音色和克隆之间切换', async ({ page }) => {
  await openModel(page, 'plapre-3-bf16');
  const speaker = page.getByRole('combobox', { name: '内置音色', exact: true });
  await expect(speaker).toContainText('tor');
  await speaker.click();
  await page.getByRole('option', { name: 'ida', exact: true }).click();
  await expect(speaker).toContainText('ida');
  await page.getByRole('radio', { name: '音色克隆', exact: true }).click();
  await expect(page.getByRole('button', { name: '添加参考音频', exact: true })).toBeVisible();
  await expect(page.getByRole('textbox', { name: '参考音频原文（可选）', exact: true })).toBeVisible();
  await expect(speaker).toHaveCount(0);
  await page.getByRole('radio', { name: '内置音色', exact: true }).click();
  await expect(speaker).toContainText('ida');
});

test('XTTS 提供 15 种语言（不含日语、韩语）且缺少参考音频时先打开选择器', async ({ page }) => {
  // 从其他模型切换过来时语言为 auto，XTTS 按简体中文显示。
  await openModel(page, 'xtts-v2-q8', { synthesisLanguage: 'auto' }, ready('xtts-v2-q8'));
  const language = page.getByRole('combobox', { name: '语言', exact: true });
  await expect(language).toContainText('简体中文');
  await language.click();
  await expect(page.getByRole('option')).toHaveCount(15);
  await expect(page.getByRole('option', { name: '日语', exact: true })).toHaveCount(0);
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: '生成语音', exact: true }).click();
  await expect(page.getByRole('dialog').getByRole('heading', { name: '选择参考音频', exact: true })).toBeVisible();
});

test('Drama 3 克隆原文必填', async ({ page }) => {
  await openModel(page, 'fish-drama3-small-iq3');
  await page.getByRole('radio', { name: '音色克隆', exact: true }).click();
  const transcript = page.getByRole('textbox', { name: '参考音频原文 必填', exact: true });
  await expect(transcript).toHaveAttribute('aria-required', 'true');
  await expect(transcript).toHaveValue('');
  await transcript.fill('逐字参考原文。');
  await expect.poll(() => page.evaluate(() => JSON.parse(localStorage.getItem('voice-workbench-v1') ?? '{}').drafts?.[0]?.referenceText)).toBe('逐字参考原文。');
});

test('Audio8 TTS 默认音色不带声音描述，克隆原文必填', async ({ page }) => {
  await openModel(page, 'audio8-tts-0.6b-q8');
  await expect(page.getByRole('radio', { name: '默认音色', exact: true })).toBeChecked();
  await expect(page.getByRole('textbox', { name: '声音描述', exact: true })).toHaveCount(0);
  await page.getByRole('radio', { name: '音色克隆', exact: true }).click();
  const transcript = page.getByRole('textbox', { name: '参考音频原文 必填', exact: true });
  await expect(transcript).toHaveAttribute('aria-required', 'true');
  await transcript.fill('逐字参考原文。');
  await expect.poll(() => page.evaluate(() => JSON.parse(localStorage.getItem('voice-workbench-v1') ?? '{}').drafts?.[0]?.referenceText)).toBe('逐字参考原文。');
});

test('Fish Audio S2 Pro 提示方括号语气指令，高级设置用自己的参数，克隆原文必填', async ({ page }) => {
  await openModel(page, 'fish-s2-pro-q8');
  await expect(page.getByRole('radio', { name: '默认音色', exact: true })).toBeChecked();
  await expect(page.getByText('正文里可以用方括号写语气')).toBeVisible();
  await page.locator('summary').filter({ hasText: '高级设置' }).click();
  await expect(page.getByRole('spinbutton', { name: '长文分段字数（0 为模型默认）', exact: true })).toHaveValue('120');
  await page.getByRole('radio', { name: '音色克隆', exact: true }).click();
  await expect(page.getByRole('textbox', { name: '参考音频原文 必填', exact: true })).toHaveAttribute('aria-required', 'true');
});

test('CosyVoice 3 填写演绎指令后停用参考原文', async ({ page }) => {
  await openModel(page, 'cosyvoice3-0.5b-q8');
  const transcript = page.getByRole('textbox', { name: '参考音频原文（可选）', exact: true });
  await transcript.fill('逐字参考原文。');
  await page.getByRole('textbox', { name: '演绎指令（可选）', exact: true }).fill('请用广东话表达。');
  await expect(transcript).toBeDisabled();
  await expect.poll(() => page.evaluate(() => JSON.parse(localStorage.getItem('voice-workbench-v1') ?? '{}').drafts?.[0]?.voiceDescription)).toBe('请用广东话表达。');
});
