import { test, expect } from '@playwright/test';

// 社区音乐页：侧栏进入，唱片架列出社区里的歌，点封套在唱机上放，歌词跟着走；可以喜欢、排序、按标签和歌名筛选，登录后只看自己的分享。

test('社区音乐：浏览、试听、歌词、喜欢与筛选', async ({ page }, testInfo) => {
  // 唱机用 WebGL 画，CI 上是软件渲染，整条流程（含等社区登录）比别的用例慢。
  test.setTimeout(60_000);
  await page.goto('/');
  await page.getByTestId('nav-community-music').click();
  const view = page.getByTestId('community-music');
  await expect(view).toBeVisible();

  // 唱片架按新到排列；第一首先放到唱机上，但不自动播放。
  const sleeves = view.locator('.community-music-sleeve');
  await expect(sleeves).toHaveCount(24);
  await expect(sleeves.first()).toHaveAttribute('aria-current', 'true');
  const liner = view.locator('.community-music-liner');
  await expect(liner.getByRole('heading', { level: 2 })).toHaveText('晚风停在窗台');
  await expect(liner.getByRole('button', { name: '播放', exact: true })).toBeVisible();

  // 对齐过的歌词逐行列出。
  const lyrics = liner.getByRole('list', { name: '歌词' });
  await expect(lyrics.getByRole('listitem')).toHaveCount(4);

  // 点正在唱机上的封套就开始放：进度往前走，当前句高亮。
  await sleeves.first().click();
  await expect(liner.getByRole('button', { name: '暂停', exact: true })).toBeVisible();
  await expect(liner.locator('.community-music-time')).not.toHaveText(/^00:00 \//);
  await expect(lyrics.locator('li[data-current]')).toHaveCount(1);
  // 唱机下面的读数：唱片编号，时间跟着播放走。
  const readout = view.getByRole('group', { name: '唱针读数' });
  await expect(readout).toContainText('YV-00001');
  await expect(readout).not.toContainText('00:00 /');
  // 唱针那道纹路随声音起伏，圆点始终落在它上面；身后是放过的几圈。
  const grooves = readout.locator('svg path');
  await expect(grooves).toHaveCount(7);
  await expect(grooves.last()).toHaveAttribute('data-now');
  await expect.poll(async () => (await grooves.last().getAttribute('d'))!.split('L').length).toBeGreaterThan(100);
  await page.screenshot({ path: testInfo.outputPath('playing.png') });

  // 点歌词里的一句，从那句开始放。
  await lyrics.getByRole('listitem').nth(2).click();
  await expect(lyrics.getByRole('listitem').nth(2)).toHaveAttribute('data-current');
  // 先停下：试听只有 12 秒，放完会自动接下一首。
  await liner.getByRole('button', { name: '暂停', exact: true }).click();
  await expect(liner.getByRole('button', { name: '播放', exact: true })).toBeVisible();

  // 喜欢：数字加一，再点取消。
  const like = liner.getByRole('button', { name: '喜欢' });
  await expect(like).toHaveText('12');
  await like.click();
  await expect(like).toHaveAttribute('aria-pressed', 'true');
  await expect(like).toHaveText('13');
  await like.click();
  await expect(like).toHaveAttribute('aria-pressed', 'false');
  await expect(like).toHaveText('12');

  // 换一首：封套成为当前，说明换成这首；没有歌词时直说。
  await sleeves.filter({ hasText: 'Neon Rain' }).click();
  await expect(sleeves.filter({ hasText: 'Neon Rain' })).toHaveAttribute('aria-current', 'true');
  await expect(liner.getByRole('heading', { level: 2 })).toHaveText('Neon Rain');
  await expect(liner.getByText('暂无歌词')).toBeVisible();

  // 热门按播放次数排；标签和歌名都能筛。
  await view.getByRole('radio', { name: '热门' }).click();
  await expect(sleeves.first()).toContainText('Neon Rain');
  await view.getByRole('textbox', { name: '搜索歌名' }).fill('山那边');
  await expect(sleeves).toHaveCount(1);
  await expect(sleeves.first()).toContainText('山那边的歌');
  await view.getByRole('textbox', { name: '搜索歌名' }).fill('不存在的歌');
  await expect(view.getByText('没有找到这样的唱片')).toBeVisible();
  await view.getByRole('textbox', { name: '搜索歌名' }).fill('');
  await view.getByRole('combobox', { name: '按标签筛选' }).click();
  await page.getByRole('option', { name: 'piano' }).click();
  await expect(sleeves).toHaveCount(2);

  // 没登录时「我的分享」说明要先登录。
  const mine = view.getByRole('button', { name: '我的分享' });
  await mine.click();
  await expect(view.getByRole('status').filter({ hasText: '登录社区后' })).toBeVisible();

  // 在设置里登录后回来，只看自己的分享。
  await page.evaluate(() => { window.open = () => null; });
  await page.getByTestId('nav-settings').click();
  await page.getByRole('tab', { name: '社区' }).click();
  await page.getByRole('button', { name: '登录' }).click();
  await expect(page.getByRole('button', { name: '退出登录' })).toBeVisible({ timeout: 10_000 });
  await page.getByTestId('settings-back').click();
  await page.getByTestId('nav-community-music').click();
  await mine.click();
  await expect(mine).toHaveAttribute('aria-pressed', 'true');
  await expect(sleeves).toHaveCount(1);
  await expect(sleeves.first()).toContainText('Lo-fi Morning');
});

test('社区音乐：切回这一页时和服务端同步', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('nav-community-music').click();
  const view = page.getByTestId('community-music');
  const like = view.locator('.community-music-liner').getByRole('button', { name: '喜欢' });
  await expect(like).toHaveText('12');

  // 别处点了喜欢（直接改预览后端），离开再回来，计数和喜欢状态跟着变。
  await page.evaluate(async () => {
    const path = '/src/shared/lib/preview/community.ts';
    const backend = await import(/* @vite-ignore */ path) as { previewCommunityLike: (id: string, on: boolean) => number };
    backend.previewCommunityLike('0190a000-0000-7000-8000-000000000001', true);
  });
  await expect(like).toHaveText('12');
  await page.getByTestId('nav-settings').click();
  await page.getByTestId('settings-back').click();
  await page.getByTestId('nav-community-music').click();
  await expect(like).toHaveText('13');
  await expect(like).toHaveAttribute('aria-pressed', 'true');
});
