import { Fragment, useEffect, useRef, type KeyboardEvent } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { VStack } from '@astryxdesign/core/Layout';
import type { LucideIcon } from 'lucide-react';

export interface SettingsSection { id: string; label: string; icon: LucideIcon }
export interface SettingsSectionGroup { id: string; title?: string; sections: SettingsSection[] }

// 设置页左侧的分组导航：竖排的标签页，上下方向键切换，Home / End 到两端。窄窗口里排成一条横向滚动的标签（样式见 settings.css）。
export function SettingsNav({ label, groups, value, onChange }: { label: string; groups: SettingsSectionGroup[]; value: string; onChange: (id: string) => void }) {
  const ids = groups.flatMap(group => group.sections.map(section => section.id));
  const list = useRef<HTMLDivElement>(null);
  // 从别处跳到某一页、或窗口大小变化后，窄窗口的横向标签和矮窗口的导航要滚到它。
  useEffect(() => {
    const element = list.current;
    if (!element) return;
    const observer = new ResizeObserver(() => element.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' }));
    observer.observe(element);
    return () => observer.disconnect();
  }, [value]);
  const move = (event: KeyboardEvent<HTMLElement>) => {
    const at = ids.indexOf(value);
    const next = event.key === 'ArrowDown' || event.key === 'ArrowRight' ? (at + 1) % ids.length
      : event.key === 'ArrowUp' || event.key === 'ArrowLeft' ? (at - 1 + ids.length) % ids.length
        : event.key === 'Home' ? 0 : event.key === 'End' ? ids.length - 1 : -1;
    if (next < 0) return;
    event.preventDefault();
    onChange(ids[next]);
    event.currentTarget.querySelector<HTMLElement>(`[aria-controls="${ids[next]}-panel"]`)?.focus();
  };
  return <VStack ref={list} className="settings-nav" gap={0} role="tablist" aria-label={label} aria-orientation="vertical" onKeyDown={move}>
    {groups.map(group => <Fragment key={group.id}>
      {group.title ? <small className="settings-nav-title" aria-hidden>{group.title}</small> : <small className="settings-nav-gap" aria-hidden />}
      {group.sections.map(({ id, label, icon: Icon }) => <Button key={id} role="tab" size="sm" variant="ghost" className="settings-nav-item" label={label} icon={<Icon />}
        aria-selected={id === value} aria-controls={`${id}-panel`} tabIndex={id === value ? 0 : -1} onClick={() => onChange(id)} />)}
    </Fragment>)}
  </VStack>;
}
