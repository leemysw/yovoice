import { Link } from '@astryxdesign/core/Link';

// ACE Music 社区许可要求在创作界面和关于页显示这个链接：文字固定为“ACE Music”，不翻译。
// 创作界面放在编辑区底栏而不是检查器里：检查器收起时也要看得见。
export function AceMusicCredit() {
  return <Link href="https://acemusic.ai" type="supporting" color="secondary" isExternalLink>ACE Music</Link>;
}
