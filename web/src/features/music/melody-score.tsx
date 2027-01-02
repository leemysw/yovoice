import { useEffect, useEffectEvent, useLayoutEffect, useRef, useState } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { DropdownMenu } from '@astryxdesign/core/DropdownMenu';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { SegmentedControl, SegmentedControlItem } from '@astryxdesign/core/SegmentedControl';
import { TextArea } from '@astryxdesign/core/TextArea';
import { useTranslator } from '@astryxdesign/core/i18n';
import { CircleAlert, FileMusic, ListMusic, LoaderCircle, Maximize2, Mic2, MoreHorizontal, Pause, PenLine, Play, Square, Undo2, X } from 'lucide-react';
import { AppDialog } from '../../shared/ui/app-dialog';
import { MorphFrame } from '../../shared/ui/morph-frame';
import { call, CallError, coverMelodyFile, saveText } from '../../shared/lib/client';
import { formatActivity, formatCallError, formatMelodyIssue } from '../../shared/i18n/format';
import { formatTime, type Draft, type MelodyInspection, type MelodyResult, type State } from '../../shared/workbench';
import { ScoreArrangement } from '../score/score-arrangement';
import { InstrumentIcon } from '../score/instrument-icon';
import { readLocal, writeLocal } from '../../shared/lib/local-store';
import { MelodyLine, type BarRange } from './melody-line';
import { MelodyStaff } from './melody-staff';
import { Selector } from '../../shared/selector';
import { useMelodyPreview } from './melody-preview';
import { useHumRecorder } from './use-hum-recorder';
import { overflowTitle } from '../../shared/ui/overflow-title';
import { activeBinding, composing, useHotkey, useHotkeyAria, useHotkeyText, withHotkey } from '../../shared/hotkeys/hotkeys';
import { HotkeyKeys } from '../../shared/hotkeys/hotkey-keys';

const maxLength = 64 << 10;
// 手写旋律谱时的提示：ABC 谱头（标题、拍号、单位时值、速度、调号）加一小节示例。
const sourcePlaceholder = 'X:1\nT:Melody\nM:4/4\nL:1/8\nQ:1/4=96\nK:C\nC2 E2 G2 E2 | F2 A2 G4 |';

// 试听旋律可选的音色，第一项是默认；program 是 General MIDI 编号。
const timbres = [
  { id: 'guitar', program: 24, name: '@yovoice.midi.group.guitar' },
  { id: 'voice', program: 53, name: '@yovoice.midi.group.voice' },
  { id: 'piano', program: 0, name: '@yovoice.score.role.piano' },
  { id: 'strings', program: 40, name: '@yovoice.midi.group.strings' },
  { id: 'winds', program: 73, name: '@yovoice.midi.group.winds' },
];

type Notice = { kind: 'truncated' | 'cover' };
type View = 'staff' | 'tracks' | 'source';

// 谱面校验与换算只在 Go 里做一份：编辑稍停后请后端检查，返回概要、问题位置和换算出的轨道。
// 校验本身失败（服务不可用等）与谱面有问题不同：error 带回原因，界面说明无法校验，而不是悄悄当作没有谱。
function useInspection(abc: string) {
  const [inspection, setInspection] = useState<MelodyInspection | null>(null);
  const [error, setError] = useState<unknown>(null);
  useEffect(() => {
    if (!abc.trim()) { setInspection(null); setError(null); return; }
    let live = true;
    const timer = setTimeout(() => {
      call<MelodyInspection>('melody.inspect', { abc }).then(value => { if (live) { setInspection(value); setError(null); } }, (e: unknown) => { if (live) { setInspection(null); setError(e); } });
    }, 250);
    return () => { live = false; clearTimeout(timer); };
  }, [abc]);
  return { inspection, error };
}

// 旋律谱：YuE2 先按歌词写出旋律与和弦（或从一首歌提取旋律做翻唱），在这里看轨道、改谱面或让创作助手改，
// 然后按谱生成整首歌。参照 YuE 官方的 ABC 方言：人声行带和弦、伴奏行写配器动机，两行成组。
// active 表示所在的编辑页正显示着，“哼一段”的快捷键只在这时生效。
export function MelodyScore({ draft, state, change, onError, active }: {
  draft: Draft; state: State; change: (patch: Partial<Draft>) => void; onError: (message: string) => void; active: boolean;
}) {
  const t = useTranslator();
  const abc = draft.abc ?? '';
  const { inspection, error: inspectError } = useInspection(abc);
  const [view, setView] = useState<View>('staff');
  // 与歌词一样可放大到对话框里编辑 ABC 谱面；没有谱时也能从这里手写。
  const [editing, setEditing] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const anchor = useRef<{ element: HTMLElement; top: number } | null>(null);
  // WebKit 在替换视图内容时会把外层滚动区顶回上方（跳到歌词）；切换前记住滚动位置，换完后放回去。
  const switchView = (next: View) => {
    let element = root.current?.parentElement ?? null;
    while (element && !(element.scrollHeight > element.clientHeight && /auto|scroll/.test(getComputedStyle(element).overflowY))) element = element.parentElement;
    anchor.current = element ? { element, top: element.scrollTop } : null;
    setView(next);
  };
  useLayoutEffect(() => {
    const saved = anchor.current;
    if (!saved) return;
    const restore = () => { if (saved.element.scrollTop !== saved.top) saved.element.scrollTop = saved.top; };
    restore();
    const frame = requestAnimationFrame(restore);
    const timer = setTimeout(() => { restore(); anchor.current = null; }, 300);
    return () => { cancelAnimationFrame(frame); clearTimeout(timer); };
  }, [view]);
  const [notice, setNotice] = useState<Notice | null>(null);
  const [tempo, setTempo] = useState('');
  const [selected, setSelected] = useState<string>();
  const audio = useRef<HTMLInputElement>(null);
  const file = useRef<HTMLInputElement>(null);
  const activity = state.activity;
  const busy = activity?.status === 'running';
  // 出谱与扒谱占用生成通道，进度在这里显示；失败由全局通知说明。
  const working = busy && activity?.projectId === draft.id && activity.task === 'melody' ? activity : null;
  const pending = state.melody?.projectId === draft.id ? state.melody : undefined;
  useEffect(() => { setTempo(inspection?.tempo ? String(inspection.tempo) : ''); }, [inspection?.tempo]);

  // 操作失败走全局的错误提示，不在谱面区域插入提示条。
  const fail = (e: unknown) => onError(formatCallError(t, e));
  const attempt = async (job: () => Promise<unknown>) => { try { await job(); } catch (e) { fail(e); } };
  // 谱面改动的撤回记录：记下改之前的谱和改之后的谱；谱被别处改过（手改源码、Ocho 改谱）就作废，避免撤回覆盖新内容。
  const [undo, setUndo] = useState<{ before: string; after: string; action: string }[]>([]);
  useEffect(() => { setUndo(stack => stack.length && stack[stack.length - 1].after !== abc ? [] : stack); }, [abc]);
  const replace = (next: string, action: string) => {
    if (next === abc) return;
    setUndo(stack => [...stack.slice(-19), { before: abc, after: next, action }]);
    change({ abc: next });
  };
  const revert = () => {
    const last = undo[undo.length - 1];
    if (!last) return;
    setUndo(stack => stack.slice(0, -1));
    change({ abc: last.before }); setNotice(null);
  };
  const lastAction = undo.length ? undo[undo.length - 1].action : '';
  const undoButton = lastAction ? <Button size="sm" variant="ghost" isIconOnly icon={<Undo2 />} label={t('@yovoice.melody.undo', { action: lastAction })} tooltip={t('@yovoice.melody.undo', { action: lastAction })} onClick={revert} /> : null;
  // 重写一段：在旋律线上选几小节，让 YuE2 接着前面的谱重写，写几版都留着来回比较，直到取消选择。
  // takes 第一份是重写前的谱，后面是各版；当前的谱不在其中，说明别处又改过，这些版本就不再用。
  const [range, setRange] = useState<BarRange | null>(null);
  const [takes, setTakes] = useState<string[]>([]);
  const [asked, setAsked] = useState<{ abc: string; range: BarRange } | null>(null);
  const versions = takes.includes(abc) ? takes : [];
  const pick = (next: BarRange | null) => { setRange(next); setTakes([]); };
  const rangeLabel = (bars: BarRange) => bars.from === bars.to ? t('@yovoice.melody.where.bar', { bar: bars.from }) : t('@yovoice.melody.passage.bars', { from: bars.from, to: bars.to });
  // 在各版之间换来换去只算一步撤回，撤回就回到重写前。
  const choose = (next: string, all: string[]) => {
    if (!range || next === abc) return;
    const action = t('@yovoice.melody.passage.action', { bars: rangeLabel(range) });
    setUndo(stack => {
      const top = stack[stack.length - 1], rest = top && top.before === all[0] && all.includes(top.after) ? stack.slice(0, -1) : stack;
      return next === all[0] ? rest : [...rest.slice(-19), { before: all[0], after: next, action }];
    });
    // 正在听这一段时，换了版本接着从这一段开头听。
    resume.current = preview.passage && preview.status === 'playing';
    change({ abc: next });
  };
  const rewritePassage = (bars: BarRange) => attempt(async () => {
    await call('melody.rewrite', { draft, from: bars.from, to: bars.to });
    setAsked({ abc, range: bars });
  });
  // 写好的这一版正是当前这份谱、当前选区要的，就直接换上；谱或选区已经变了，改为提示是否替换。
  const fresh = pending?.source === 'passage' && asked?.abc === abc && range && asked.range.from === range.from && asked.range.to === range.to ? pending : undefined;
  const receive = useEffectEvent(() => {
    if (!fresh) return;
    const all = [...(versions.length ? versions : [abc]), fresh.abc];
    setTakes(all); setAsked(null); choose(fresh.abc, all);
    void call('melody.dismiss', { id: fresh.id }).catch(fail);
  });
  useEffect(() => receive(), [fresh?.id]);
  const apply = (melody: MelodyResult) => {
    if (abc.trim()) replace(melody.abc, t('@yovoice.melody.replace')); else change({ abc: melody.abc });
    setNotice(melody.truncated ? { kind: 'truncated' } : melody.source === 'cover' ? { kind: 'cover' } : null);
    if (melody.source !== 'passage') switchView('tracks');
    void call('melody.dismiss', { id: melody.id }).catch(fail);
  };
  // 作品里还没有谱时，写好的谱直接填入；已有谱时等用户决定是否替换。
  const settle = useEffectEvent(() => { if (pending && !abc.trim()) apply(pending); });
  useEffect(() => settle(), [pending?.id]);

  const transformLabel = { stripChords: '@yovoice.melody.stripChords', tempo: '@yovoice.melody.tempo', instrumental: '@yovoice.melody.toInstrumental' } as const;
  const rewrite = (op: string, params: { tempo?: number; shift?: number }, label: string) => attempt(async () => replace(await call<string>('melody.transform', { abc, op, ...params }), label));
  const transform = (op: keyof typeof transformLabel, value = 0) => rewrite(op, { tempo: value }, t(transformLabel[op]));
  // 嗓音跟着人声音区走：换男女声要移人声八度；整首移调连和弦与调一起移（改 K: 不会移调）。
  const octave = (shift: 1 | -1) => rewrite('octave', { shift }, t(shift > 0 ? '@yovoice.melody.octaveUp' : '@yovoice.melody.octaveDown'));
  // 换调：Go 列出同调式的其他调和要移的半音数（方向已按人声音区选好），这里只照着移。
  const transpose = (shift: number) => rewrite('transpose', { shift }, t('@yovoice.melody.key'));
  // 重复的同名段落（如几段副歌）以第一次出现为准统一和弦，旋律不变。
  const syncChords = () => rewrite('syncChords', { shift: 0 }, t('@yovoice.melody.syncChords'));
  // 速度框只认普通回车提交；⌘↩ / Ctrl+Enter 留给生成快捷键。
  const commitTempo = () => { const value = Number(tempo); if (inspection?.tempo && value && value !== inspection.tempo) void transform('tempo', value); else setTempo(inspection?.tempo ? String(inspection.tempo) : ''); };
  const plan = () => attempt(() => call('melody.plan', draft));
  // 哼一段：录下的哼唱或清唱和“从歌曲提取”走同一条扒谱流程，只留旋律，伴奏由 YuE2 按风格编配。
  const hum = useHumRecorder(picked => void attempt(() => coverMelodyFile(draft.id, picked)), fail);
  const humLabel = t(hum.recording ? '@yovoice.melody.humStop' : '@yovoice.melody.hum');
  // 快捷键开始或停止哼唱；出谱、扒谱等任务进行中只能停止。
  useHotkey('music.hum', () => void hum.toggle(), { enabled: active && (!busy || hum.recording) });
  const humKeys = useHotkeyText('music.hum'), humAria = useHotkeyAria('music.hum');
  const humBinding = humKeys ? activeBinding('music.hum') : '';
  // 试听：用已装的音色库把谱渲染成音频，在谱面里播放并显示进度，底部播放器留给歌曲。
  // 旋律的试听音色记在本机，所有作品共用。选人声时不指定编号：人声旋律用哼唱，器乐旋律用钢琴。
  const [timbre, setTimbre] = useState(() => timbres.find(item => item.id === readLocal('yovoice.melody.timbre')) ?? timbres[0]);
  const preview = useMelodyPreview(abc, timbre.id === 'voice' ? undefined : timbre.program, fail);
  const playing = preview.status === 'playing';
  const starts = inspection?.barStarts, span: [number, number] | undefined = range && starts && range.to <= starts.length ? [starts[range.from - 1], starts[range.to] ?? inspection.seconds ?? 0] : undefined;
  const resume = useRef(false);
  const replay = useEffectEvent(() => { if (resume.current && span) void preview.playPassage(...span); resume.current = false; });
  useEffect(() => replay(), [abc]);
  // 谱变短到选区之外（换了谱、删了小节）时取消选择。
  const trim = useEffectEvent(() => { if (range && starts && range.to > starts.length) pick(null); });
  useEffect(() => trim(), [starts]);
  const canPlan = !busy && !!draft.text.trim() && (draft.instrumental || !!draft.lyrics?.trim());
  // 谱里还有人声旋律时，菜单里可以把它转给乐器。
  const sung = !!inspection?.score?.tracks.some(track => track.id === 'vocal');
  const register = inspection && !inspection.issue ? inspection.register : undefined;
  const summary = inspection && !inspection.issue ? [inspection.keys?.length ? '' : inspection.key, inspection.meter?.join('/'), t('@yovoice.score.barCount', { count: inspection.bars ?? 0 }), formatTime(inspection.seconds ?? 0), t(inspection.chords ? '@yovoice.melody.withChords' : '@yovoice.melody.melodyOnly')].filter(Boolean).join(' · ') : '';
  const score = inspection?.score ? { ...inspection.score, tracks: inspection.score.tracks.map(track => ({ ...track, name: t(`@yovoice.melody.track.${track.id}`) })) } : undefined;

  const pickers = <>
    <input ref={audio} hidden type="file" accept="audio/*,.mp3,.wav,.flac,.m4a,.aac,.ogg,.opus" aria-label={t('@yovoice.melody.coverFile')} onChange={event => {
      const picked = event.target.files?.[0]; event.target.value = '';
      if (picked) void attempt(() => coverMelodyFile(draft.id, picked));
    }} />
    <input ref={file} hidden type="file" accept=".abc,.txt,text/plain" aria-label={t('@yovoice.melody.abcFile')} onChange={event => {
      const picked = event.target.files?.[0]; event.target.value = '';
      if (!picked) return;
      if (picked.size > maxLength) { fail(new CallError('@yovoice.error.melodyInvalid', { code: 'length' })); return; }
      void attempt(async () => { replace((await picked.text()).replace(/\r\n?/g, '\n'), t('@yovoice.melody.import')); setNotice(null); });
    }} />
  </>;
  // 从音频得到旋律谱的两种方式：选一首歌，或现场哼一段；说明放在菜单项里，不另占位置。
  const sourceItems = [
    { id: 'cover', label: t('@yovoice.melody.cover'), description: t('@yovoice.melody.coverHint'), isDisabled: busy, onClick: () => audio.current?.click() },
    { id: 'hum', label: humLabel, description: t('@yovoice.melody.humHint'), isDisabled: busy && !hum.recording, endContent: humBinding ? <HotkeyKeys binding={humBinding} /> : undefined, onClick: () => void hum.toggle() },
  ];
  const progress = working ? <HStack className="melody-progress" gap={2} vAlign="center" role="status">
    <LoaderCircle size={14} className="generation-spinner" aria-hidden="true" />
    <small className="grow">{formatActivity(t, working)}</small>
    <Button size="sm" label={t('@yovoice.action.cancel')} onClick={() => void attempt(() => call('operation.cancel'))} />
  </HStack> : null;

  // 选中几小节后出现的一行：听这一段、在原来和各版之间切换、重写。写的时候这一行换成进度。
  const rewriting = working && activity?.code === '@yovoice.activity.rewriteMelody';
  const passageBar = range && span ? <HStack className="melody-passage" gap={2} vAlign="center" role="group" aria-label={rangeLabel(range)}>
    {rewriting ? <LoaderCircle size={14} className="generation-spinner" aria-hidden="true" />
      : <Button size="sm" variant="ghost" isIconOnly icon={preview.status === 'rendering' && preview.passage ? <LoaderCircle className="generation-spinner" /> : playing && preview.passage ? <Pause /> : <Play />}
        label={t(playing && preview.passage ? '@yovoice.melody.pause' : '@yovoice.melody.passage.listen')} tooltip={t(playing && preview.passage ? '@yovoice.melody.pause' : '@yovoice.melody.passage.listen')}
        isDisabled={preview.status === 'rendering'} onClick={() => void preview.playPassage(...span)} />}
    <small className="melody-passage-bars">{rewriting ? formatActivity(t, working) : rangeLabel(range)}</small>
    <HStack className="grow" gap={0} hAlign="end">
      {versions.length > 1 && !rewriting ? <SegmentedControl label={t('@yovoice.melody.passage.takes')} size="sm" value={String(versions.indexOf(abc))} onChange={value => choose(versions[Number(value)], versions)}>
        {versions.map((_, i) => <SegmentedControlItem key={i} value={String(i)} label={i ? String(i) : t('@yovoice.melody.passage.original')} />)}
      </SegmentedControl> : null}
    </HStack>
    {rewriting ? <Button size="sm" label={t('@yovoice.action.cancel')} onClick={() => void attempt(() => call('operation.cancel'))} />
      : <>
        <Button size="sm" variant="secondary" icon={<PenLine />} label={t(versions.length > 1 ? '@yovoice.melody.passage.again' : '@yovoice.melody.passage.rewrite')} isDisabled={!canPlan} tooltip={canPlan || busy ? undefined : t('@yovoice.melody.planNeeds')} onClick={() => void rewritePassage(range)} />
        <Button size="sm" variant="ghost" isIconOnly icon={<X />} label={t('@yovoice.melody.passage.clear')} tooltip={t('@yovoice.melody.passage.clear')} onClick={() => pick(null)} />
      </>}
  </HStack> : null;

  // 外框随内容高度平滑变化：没有谱时只有几颗按钮，出谱后展开成谱面；切换视图时也一样。
  return <MorphFrame><VStack ref={root} className="music-block melody-score" gap={3}>
    {pickers}
    {/* 标题行与歌词区一致：左侧标题，右侧视图切换和「⋯」谱面操作。 */}
    <HStack vAlign="center" gap={2}>
      <h2 className="grow">{t('@yovoice.melody.title')}</h2>
      <Button size="sm" variant="ghost" isIconOnly icon={<Maximize2 />} label={t('@yovoice.melody.expandSource')} tooltip={t('@yovoice.melody.expandSource')} isDisabled={!!working} onClick={() => setEditing(true)} />
      {abc.trim() ? <>
        {/* 视图切换和「⋯」谱面操作并成一个控件：共用底色和边框，中间一条细分隔。 */}
        <HStack className="melody-view-bar" gap={0} vAlign="center">
          <SegmentedControl label={t('@yovoice.melody.view')} size="sm" value={view} onChange={value => switchView(value as View)}>
            <SegmentedControlItem onPointerEnter={overflowTitle} value="staff" label={t('@yovoice.melody.viewStaff')} />
            <SegmentedControlItem onPointerEnter={overflowTitle} value="tracks" label={t('@yovoice.melody.viewTracks')} />
            <SegmentedControlItem onPointerEnter={overflowTitle} value="source" label={t('@yovoice.melody.viewSource')} />
          </SegmentedControl>
          <DropdownMenu hasChevron={false} alignment="end" button={{ size: 'sm', variant: 'ghost', isIconOnly: true, icon: <MoreHorizontal />, label: t('@yovoice.melody.more'), tooltip: t('@yovoice.melody.more') }} items={[
            // 按用途分组：重新得到谱、改写当前谱、文件进出、清空。
            { id: 'plan', label: t('@yovoice.melody.replan'), isDisabled: !canPlan, onClick: () => void plan() },
            ...sourceItems,
            { type: 'divider' as const },
            { id: 'strip', label: t('@yovoice.melody.stripChords'), isDisabled: !inspection?.chords, onClick: () => void transform('stripChords') },
            { id: 'instrumental', label: t('@yovoice.melody.toInstrumental'), isDisabled: !sung, onClick: () => void transform('instrumental') },
            { id: 'syncChords', label: t('@yovoice.melody.syncChords'), description: t('@yovoice.melody.syncChordsHint'), isDisabled: !inspection?.repeats || !inspection.chords, onClick: () => void syncChords() },
            { type: 'divider' as const },
            { id: 'octaveDown', label: t('@yovoice.melody.octaveDown'), description: t('@yovoice.melody.octaveDownHint'), isDisabled: !sung, onClick: () => void octave(-1) },
            { id: 'octaveUp', label: t('@yovoice.melody.octaveUp'), description: t('@yovoice.melody.octaveUpHint'), isDisabled: !sung, onClick: () => void octave(1) },
            { type: 'divider' as const },
            { id: 'import', label: t('@yovoice.melody.import'), onClick: () => file.current?.click() },
            { id: 'export', label: t('@yovoice.melody.export'), onClick: () => void attempt(() => saveText(abc, draft.title || 'melody', 'abc')) },
            { type: 'divider' as const },
            { id: 'clear', label: t('@yovoice.melody.clear'), variant: 'destructive' as const, onClick: () => { replace('', t('@yovoice.melody.clear')); setNotice(null); } },
          ]} />
        </HStack>
      </> : null}
    </HStack>
    {/* 谱面信息行：试听、调号拍号等概要，右侧可直接改速度。 */}
    {abc.trim() ? <HStack className="melody-meta" vAlign="center" gap={2}>
      <Button size="sm" variant="secondary" isIconOnly className="melody-listen"
        icon={preview.status === 'rendering' ? <LoaderCircle className="generation-spinner" /> : playing ? <Pause /> : <Play />}
        label={t(preview.status === 'rendering' ? '@yovoice.melody.listening' : playing ? '@yovoice.melody.pause' : '@yovoice.melody.listen')}
        tooltip={t(preview.status === 'rendering' ? '@yovoice.melody.listening' : playing ? '@yovoice.melody.pause' : '@yovoice.melody.listen')}
        isDisabled={preview.status === 'rendering' || !!inspection?.issue} onClick={() => void preview.toggle()} />
      <Selector size="sm" variant="ghost" className="melody-timbre" label={t('@yovoice.melody.timbre')} isLabelHidden value={timbre.id} isDisabled={!!inspection?.issue}
        options={timbres.map(item => ({ value: item.id, label: t(item.name) }))} renderValue={option => <HStack gap={1} vAlign="center"><InstrumentIcon program={timbre.program} name={option.label ?? ''} />{option.label}</HStack>}
        onChange={value => { writeLocal('yovoice.melody.timbre', value); setTimbre(timbres.find(item => item.id === value) ?? timbres[0]); }} />
      <small className="score-summary grow" title={summary}>{summary || ' '}</small>
      {undoButton}
      {inspection?.keys?.length && !inspection.issue ? <Selector size="sm" className="melody-key" label={t('@yovoice.melody.key')} isLabelHidden width="calc(var(--spacing-10) * 3.5)" value="0" isDisabled={busy}
        options={[{ name: inspection.key ?? '', shift: 0 }, ...inspection.keys].sort((a, b) => a.shift - b.shift).map(option => ({ value: String(option.shift), label: option.shift ? `${option.name} (${option.shift > 0 ? '+' : ''}${option.shift})` : option.name }))}
        onChange={value => { if (Number(value)) void transpose(Number(value)); }} /> : null}
      <label className="number-field compact melody-tempo" title={t('@yovoice.melody.tempo')}><input type="number" aria-label={t('@yovoice.melody.tempo')} min={30} max={300} step={1} value={tempo} disabled={!inspection?.tempo}
        onChange={event => setTempo(event.target.value)} onBlur={commitTempo} onKeyDown={event => { if (event.key === 'Enter' && !event.metaKey && !event.ctrlKey && !event.altKey && !composing(event.nativeEvent)) commitTempo(); }} /><small aria-hidden="true">BPM</small></label>
    </HStack> : null}

    {view !== 'source' && inspection?.barStarts && !inspection.issue ? <MelodyLine inspection={inspection} range={range} pick={pick} writing={!!rewriting} playhead={preview.status === 'idle' ? undefined : preview.time} /> : null}
    {view !== 'source' ? passageBar : null}

    {pending && !fresh && abc.trim() ? <HStack className="melody-notice" data-tone="info" gap={3} vAlign="center" wrap="wrap" role="status">
      <VStack className="grow" gap={0}><b>{t(pending.source === 'cover' ? '@yovoice.melody.readyCover' : pending.source === 'passage' ? '@yovoice.melody.passage.ready' : '@yovoice.melody.readyPlan')}</b><small>{t('@yovoice.melody.readyReplace')}</small></VStack>
      <Button size="sm" variant="ghost" label={t('@yovoice.ai.discard')} onClick={() => void call('melody.dismiss', { id: pending.id }).catch(fail)} />
      <Button size="sm" variant="primary" label={t('@yovoice.melody.replace')} onClick={() => apply(pending)} />
    </HStack> : null}

    {rewriting && passageBar && view !== 'source' ? null : progress}

    {/* 还没有谱时只留三个来源：写谱、从音频提取（歌曲或哼唱）、导入谱文件；哼唱中换成停止按钮。 */}
    {!abc.trim() ? working ? null : <HStack className="melody-empty" gap={2} wrap="wrap" vAlign="center">
      <Button variant="primary" icon={<ListMusic />} label={t('@yovoice.melody.plan')} isDisabled={!canPlan} tooltip={canPlan ? undefined : t('@yovoice.melody.planNeeds')} onClick={() => void plan()} />
      {hum.recording ? <Button variant="primary" icon={<Square />} label={humLabel} tooltip={withHotkey(humLabel, humKeys)} aria-keyshortcuts={humAria} onClick={() => void hum.toggle()} />
        : <DropdownMenu hasChevron button={{ variant: 'secondary', icon: <Mic2 />, label: t('@yovoice.melody.fromAudio'), isDisabled: busy }} items={sourceItems} />}
      <Button variant="ghost" icon={<FileMusic />} label={t('@yovoice.melody.import')} onClick={() => file.current?.click()} />
      {undoButton}
    </HStack> : <>
      {notice ? <HStack className="melody-notice" data-tone={notice.kind === 'truncated' ? 'warning' : 'info'} gap={2} vAlign="start" role="status">
        <VStack className="grow" gap={0}>
          <small>{t(`@yovoice.melody.notice.${notice.kind}`)}</small>
        </VStack>
        <Button size="sm" variant="ghost" label={t('@yovoice.action.closeNotice')} onClick={() => setNotice(null)} />
      </HStack> : null}
      {inspection?.issue ? <HStack className="melody-notice" data-tone="danger" gap={2} vAlign="start" role="alert">
        <CircleAlert size={16} aria-hidden="true" />
        <VStack className="grow" gap={0}><b>{t('@yovoice.melody.invalid')}</b><small>{formatMelodyIssue(t, inspection.issue)}</small></VStack>
      </HStack> : inspectError ? <HStack className="melody-notice" data-tone="warning" gap={2} vAlign="start" role="alert">
        <CircleAlert size={16} aria-hidden="true" />
        <VStack className="grow" gap={0}><b>{t('@yovoice.melody.inspectFailed')}</b><small>{formatCallError(t, inspectError)}</small></VStack>
      </HStack> : register ? <HStack className="melody-notice" data-tone="warning" gap={2} vAlign="center" role="status">
        {/* 人声中位音超出 YuE2 自己写谱的音区（C4–A#5）时提示，并给出移回去的一步。 */}
        <CircleAlert size={16} aria-hidden="true" />
        <small className="grow">{t(`@yovoice.melody.register.${register}`, { note: inspection?.vocalMiddle ?? '' })}</small>
        <Button size="sm" variant="secondary" label={t(register === 'low' ? '@yovoice.melody.octaveUp' : '@yovoice.melody.octaveDown')} isDisabled={busy} onClick={() => void octave(register === 'low' ? 1 : -1)} />
      </HStack> : null}
      {view === 'staff' && !inspection?.issue ? <MelodyStaff abc={abc} label={t('@yovoice.melody.viewStaff')} time={preview.time} active={preview.status !== 'idle'} picked={span} seek={preview.seek} />
        : view === 'tracks' && score ? <ScoreArrangement readOnly score={score} selected={selected} select={setSelected} updateTrack={() => {}}
          playhead={preview.status !== 'idle' ? { time: preview.time, playing } : undefined} seek={preview.seek}
          label={t('@yovoice.melody.tracksLabel', { bars: inspection?.bars ?? 0 })} />
        : <TextArea className="melody-source" label={t('@yovoice.melody.source')} isLabelHidden value={abc} rows={16} maxLength={maxLength} hasSpellCheck={false}
          onChange={value => change({ abc: value.slice(0, maxLength) })} />}
    </>}
    {editing ? <AppDialog title={t('@yovoice.melody.title')} width={760} closeLabel={t('@yovoice.action.close')} onClose={() => setEditing(false)}>
      <TextArea className="melody-source melody-source-expanded" label={t('@yovoice.melody.source')} isLabelHidden value={abc} rows={20} maxLength={maxLength} hasSpellCheck={false}
        placeholder={sourcePlaceholder} onChange={value => change({ abc: value.slice(0, maxLength) })} />
      {/* 对话框盖住了下方的校验提示，边写边在这里显示谱面是否可用。 */}
      {abc.trim() && inspection?.issue ? <small className="melody-source-issue" role="alert">{formatMelodyIssue(t, inspection.issue)}</small> : null}
    </AppDialog> : null}
  </VStack></MorphFrame>;
}
