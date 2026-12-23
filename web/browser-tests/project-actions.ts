import type { Locator, Page } from '@playwright/test';

// 语音生成的“历史生成”在播放器工具栏右侧。
export async function openProjectHistory(page: Page) {
  await page.locator('.player .transport').getByRole('button', { name: '历史生成', exact: true }).click();
}
// “保存为角色”在右侧面板的角色选择里，保存的是面板当前的声音设置。
export async function saveAsCharacter(page: Page) {
  await page.getByRole('combobox', { name: '选择角色', exact: true }).click();
  await page.getByRole('option', { name: '保存为角色', exact: true }).click();
}

/** 历史页一行里的“音频操作”菜单：删除音频，弹出确认框。 */
export async function deleteFromHistory(page: Page, row: Locator) {
  await row.getByRole('button', { name: '音频操作', exact: true }).click();
  await page.getByRole('menuitem', { name: '删除音频', exact: true }).click();
}
