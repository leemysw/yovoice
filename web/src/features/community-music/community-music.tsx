import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type CSSProperties } from 'react';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { SegmentedControl, SegmentedControlItem } from '@astryxdesign/core/SegmentedControl';
import { TextInput } from '@astryxdesign/core/TextInput';
import { useTranslator } from '@astryxdesign/core/i18n';
import { Heart, ListOrdered, LoaderCircle, Pause, Play, Repeat1, RotateCcw, Search, Shuffle, UserRound } from 'lucide-react';
import { call } from '../../shared/lib/client';
import { readLocal, writeLocal } from '../../shared/lib/local-store';
import { Selector } from '../../shared/selector';
import { formatTime, type CommunitySong, type CommunitySongPage, type State } from '../../shared/workbench';
import { coverArt } from '../music/cover-art';
import { CoverCanvas } from '../music/song-cover';
import { createDeck, type Deck, type DeckFrame } from './deck';
import { Readout, type ReadoutUpdate } from './readout';
import { createScratch, type Sound } from './scratch';
import { reducedMotion } from '../../shared/lib/motion';

// 社区音乐：上面是唱机和这首歌的说明（封套、作者、喜欢、歌词），下面是唱片架。
// 歌从社区接口来，试听经本机服务代理（地址在 song.audio），听过的歌存在本机缓存；喜欢和播放计数用本机的访客标识，不需要登录。
// 「我的分享」只看自己公开的歌，要先在设置里登录社区。

type Sort = 'new' | 'hot';
type Mode = 'order' | 'shuffle' | 'repeat';
type Line = NonNullable<CommunitySong['lyrics']>[number];

const modeKey = 'yovoice-community-mode';
const modes: Mode[] = ['order', 'shuffle', 'repeat'];

// 封面：桌面应用分享的歌带着版本编号，和应用里那首歌同一张；没有时按作品 id 和第一个标签画，和落地页一致。
const coverSeed = (song: CommunitySong) => song.cover_seed || song.id;
const coverMood = (song: CommunitySong) => song.cover_seed ? undefined : song.tags?.[0];
const artOf = (song: CommunitySong) => coverArt(coverSeed(song), song.duration, song.gene || undefined, coverMood(song));
// 标签是分享时填的原文，显示时去掉末尾的标点；三个词以上连写的（folk-rock-anthem）拆开，lo-fi 这类固定写法不动。
const tagText = (tag: string) => { const text = tag.replace(/[\s.,;:!。，；：！]+$/, ''); return text.split('-').length > 2 ? text.replaceAll('-', ' ') : text; };

function SongArt({ song, size }: { song: CommunitySong; size: number }) {
  return <CoverCanvas seed={coverSeed(song)} duration={song.duration} gene={song.gene || undefined} mood={coverMood(song)} size={size} />;
}

// 两句之间隔得久（间奏）时不点亮任何一行。
function lineAt(lines: Line[], time: number) {
  let index = -1;
  for (let i = 0; i < lines.length && lines[i].start <= time; i++) index = i;
  const line = lines[index], next = lines[index + 1];
  return line && time > line.end + 1.5 && (!next || next.start - line.end > 4) ? -1 : index;
}

// 一行歌词：有逐字时间时每个字单独一段，唱到哪亮到哪（--community-music-fill 由播放进度逐帧写入）。
function LyricRow({ line }: { line: Line }) {
  const parts: { text: string; word?: number }[] = [];
  let at = 0;
  for (const [index, word] of (line.words ?? []).entries()) {
    const found = line.text.indexOf(word.text, at);
    if (found < 0) return <>{line.text}</>;
    if (found > at) parts.push({ text: line.text.slice(at, found) });
    parts.push({ text: word.text, word: index });
    at = found + word.text.length;
  }
  if (!parts.length) return <>{line.text}</>;
  if (at < line.text.length) parts.push({ text: line.text.slice(at) });
  return <>{parts.map((part, index) => part.word === undefined ? part.text
    : <span key={index} className="community-music-word" data-word={part.word} style={{ '--community-music-fill': 0 } as CSSProperties}>{part.text}</span>)}</>;
}

export function CommunityMusic({ state, active }: { state: State; active: boolean }) {
  const t = useTranslator();
  const account = !!state.community?.account;
  const [sort, setSort] = useState<Sort>('new');
  const [tag, setTag] = useState('');
  const [query, setQuery] = useState('');
  const [search, setSearch] = useState('');
  const [mine, setMine] = useState(false);
  const [loginHint, setLoginHint] = useState(false);
  if (mine && !account) setMine(false);
  const [list, setList] = useState<{ items: CommunitySong[]; total: number; page: number }>({ items: [], total: 0, page: 0 });
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(false);
  // 筛选用的标签：从翻到过的歌里收集，换筛选条件时不清空，免得选中一个标签后其他标签都不见了。
  const [tagCounts, setTagCounts] = useState<Map<string, number>>(new Map());
  const [liked, setLiked] = useState<Set<string>>(new Set());
  const [current, setCurrent] = useState<CommunitySong | null>(null);
  // null 表示还在取歌词，这时不说“暂无歌词”。
  const [lyrics, setLyrics] = useState<Line[] | null>([]);
  const [lyricIndex, setLyricIndex] = useState(-1);
  const [playing, setPlaying] = useState(false);
  const [buffering, setBuffering] = useState(false);
  const [time, setTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [ended, setEnded] = useState(false);
  const [audioFailed, setAudioFailed] = useState(false);
  const [mode, setMode] = useState<Mode>(() => modes.find(value => value === readLocal(modeKey)) ?? 'order');
  const [orbited, setOrbited] = useState(false);
  const [noDeck, setNoDeck] = useState(false);
  const audio = useRef<HTMLAudioElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const lyricBox = useRef<HTMLOListElement>(null);
  const deck = useRef<Deck | null>(null);
  const readout = useRef<ReadoutUpdate | null>(null);
  const scratch = useMemo(createScratch, []);
  const sound = useRef<Sound | null>(null);
  const counted = useRef(new Set<string>());
  const request = useRef(0);

  // 搜索框停手一会儿再查，不是每敲一个字查一次。
  useEffect(() => {
    const timer = setTimeout(() => setSearch(query.trim()), 350);
    return () => clearTimeout(timer);
  }, [query]);

  // 后发的请求为准：筛选条件变了，先前还没回来的结果丢掉。
  const load = useCallback(async (page: number) => {
    const id = ++request.current;
    setLoading(true); setFailed(false);
    try {
      const result = await call<CommunitySongPage>('community.songs', { sort, tag, search, page, mine });
      if (id !== request.current) return;
      setList(previous => {
        const items = page === 1 ? result.items : [...previous.items, ...result.items.filter(item => !previous.items.some(known => known.id === item.id))];
        return { items, total: result.total, page };
      });
      setTagCounts(previous => {
        const next = new Map(previous);
        for (const item of result.items) for (const name of item.tags ?? []) if (name.trim()) next.set(name, (next.get(name) ?? 0) + 1);
        return next;
      });
    } catch {
      if (id === request.current) setFailed(true);
    } finally {
      if (id === request.current) setLoading(false);
    }
  }, [sort, tag, search, mine]);
  useEffect(() => { void load(1); }, [load]);
  const loadLikes = useCallback(() => call<string[]>('community.likes').then(ids => setLiked(new Set(ids))).catch(() => undefined), []);
  useEffect(() => { void loadLikes(); }, [loadLikes]);
  const tags = useMemo(() => [...tagCounts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).slice(0, 24).map(([name]) => name), [tagCounts]);

  // 改一首歌的计数：列表和正在放的那首都要跟着变。
  const patch = useCallback((id: string, change: (song: CommunitySong) => CommunitySong) => {
    setList(previous => ({ ...previous, items: previous.items.map(item => item.id === id ? change(item) : item) }));
    setCurrent(song => song?.id === id ? change(song) : song);
  }, []);

  // 悄悄和服务端对一次：重取第一页，新到的歌排到前面，已翻出来的歌换成最新计数，不转圈、失败也不提示。
  // 期间筛选条件变了就丢掉结果；正在放的那首只换计数，不打断播放和歌词。
  const refreshed = useRef(0);
  const refresh = useCallback(async () => {
    refreshed.current = Date.now();
    const id = request.current;
    void loadLikes();
    try {
      const result = await call<CommunitySongPage>('community.songs', { sort, tag, search, page: 1, mine });
      if (id !== request.current) return;
      setList(previous => {
        if (previous.page <= 1) return { items: result.items, total: result.total, page: 1 };
        const fresh = new Map(result.items.map(item => [item.id, item]));
        return { items: [...result.items, ...previous.items.filter(item => !fresh.has(item.id))], total: result.total, page: previous.page };
      });
      setTagCounts(previous => {
        const next = new Map(previous);
        for (const item of result.items) for (const name of item.tags ?? []) if (name.trim() && !next.has(name)) next.set(name, 1);
        return next;
      });
      setCurrent(song => {
        const fresh = song && result.items.find(item => item.id === song.id);
        return fresh ? { ...song, like_count: fresh.like_count, play_count: fresh.play_count, use_count: fresh.use_count } : song;
      });
      setFailed(false);
    } catch { /* 后台刷新失败不打扰，下次再试。 */ }
  }, [sort, tag, search, mine, loadLikes]);
  // 切回这一页时刷新（第一次打开已经在取了）；停在这一页时窗口回到前台也刷新，几秒内不重复取。
  const shown = useRef(active);
  useEffect(() => {
    if (active && !shown.current) void refresh();
    shown.current = active;
  }, [active, refresh]);
  useEffect(() => {
    if (!active) return;
    const wake = () => { if (document.visibilityState === 'visible' && Date.now() - refreshed.current > 5000) void refresh(); };
    window.addEventListener('focus', wake);
    document.addEventListener('visibilitychange', wake);
    return () => { window.removeEventListener('focus', wake); document.removeEventListener('visibilitychange', wake); };
  }, [active, refresh]);

  // 声音解码出来以后唱片按真实的响度刻纹，搓碟也要用；只在开始放的时候取，光放上唱机不下载整首。
  // 这次整首请求同时让本机服务把歌存进缓存，下次再放、拖动都读本机文件；没有唱机或歌太长时只存不解码。
  const decoding = useRef('');
  const decodeSound = useCallback((song: CommunitySong) => {
    if (decoding.current === song.id || sound.current?.id === song.id) return;
    decoding.current = song.id;
    void (async () => {
      const response = await fetch(song.audio);
      if (!response.ok) return;
      if (noDeck || song.duration > 900) { await response.body?.cancel(); return; }
      const decoded = await new OfflineAudioContext(1, 1, 22050).decodeAudioData(await response.arrayBuffer());
      const samples = decoded.getChannelData(0);
      sound.current = { id: song.id, samples, rate: decoded.sampleRate };
      deck.current?.setSound(song.id, samples);
    })().catch(() => undefined).finally(() => { if (decoding.current === song.id) decoding.current = ''; });
  }, [noDeck]);

  const play = useCallback(async () => {
    const element = audio.current;
    if (!element?.getAttribute('src')) return;
    setAudioFailed(false);
    try {
      await element.play();
    } catch (error) {
      if ((error as Error).name !== 'AbortError') setAudioFailed(true);
    }
  }, []);

  // 换唱片：唱片从前方送过来落到唱盘上；autoplay 为假时只放上唱机不出声。
  const select = useCallback((song: CommunitySong, autoplay = true) => {
    const element = audio.current;
    if (!element) return;
    setCurrent(song);
    setLyrics(song.lyric_lines > 0 ? null : []);
    setLyricIndex(-1);
    setTime(0); setDuration(song.duration); setEnded(false); setAudioFailed(false);
    element.src = song.audio;
    element.load();
    deck.current?.setRecord({ id: song.id, duration: song.duration, art: artOf(song) }, { drop: autoplay });
    if (autoplay) { decodeSound(song); void play(); }
  }, [decodeSound, play]);

  // 第一次翻到歌时把第一张放上唱机，不出声。
  const first = list.page === 1 ? list.items[0] : undefined;
  useEffect(() => { if (first && !audio.current?.getAttribute('src')) select(first, false); }, [first, select]);

  const toggle = useCallback(() => {
    const element = audio.current;
    if (!element || !current) return;
    if (element.paused) { decodeSound(current); void play(); } else element.pause();
  }, [current, decodeSound, play]);

  // 歌词：列表只给行数，歌词在作品详情里。
  const currentId = current?.id, lyricLines = current?.lyric_lines ?? 0;
  useEffect(() => {
    if (!currentId || lyricLines <= 0) return;
    let live = true;
    void call<CommunitySong>('community.song', { id: currentId }).then(song => { if (live) setLyrics(song.lyrics ?? []); }).catch(() => { if (live) setLyrics([]); });
    return () => { live = false; };
  }, [currentId, lyricLines]);

  // 播放时逐帧更新：当前句（只在换句时改状态）、当前句每个字唱到哪了。
  useEffect(() => {
    const lines = lyrics, element = audio.current;
    if (!playing || !lines?.length || !element) return;
    let frame = 0;
    const tick = () => {
      const now = element.currentTime, index = lineAt(lines, now);
      setLyricIndex(index);
      const line = lines[index], row = lyricBox.current?.querySelector<HTMLElement>(`[data-line="${index}"]`);
      if (line?.words?.length && row) for (const span of row.querySelectorAll<HTMLElement>('[data-word]')) {
        const word = line.words[Number(span.dataset.word)];
        if (word) span.style.setProperty('--community-music-fill', String(Math.min(1, Math.max(0, (now - word.start) / Math.max(0.05, word.end - word.start)))));
      }
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [playing, lyrics]);
  // 当前句滚到歌词框上面三分之一处。
  useEffect(() => {
    const box = lyricBox.current, row = box?.querySelector<HTMLElement>(`[data-line="${Math.max(0, lyricIndex)}"]`);
    if (!box || !row) return;
    const still = reducedMotion();
    box.scrollTo({ top: row.offsetTop - box.clientHeight * 0.3 + row.offsetHeight / 2, behavior: still ? 'auto' : 'smooth' });
  }, [lyricIndex, lyrics]);

  // 唱机：画不出来（没有 WebGL2）时只放封面。鼠标在唱机上的操作经 handlers 交回页面，始终用最新的状态。
  const handlers = useRef({ toggle, seek: (_: number | null) => {}, scratch: (_phase: 'start' | 'move' | 'end', _seconds?: number) => {}, frame: (_: DeckFrame) => {} });
  const scratchState = useRef({ resume: false, at: 0 });
  useLayoutEffect(() => {
    handlers.current = {
      toggle,
      // 唱机每画一帧，读数跟着更新：时间取 <audio> 当下的位置，波形用解码好的这首歌。
      frame(frame) {
        readout.current?.({ frame, time: audio.current?.currentTime ?? 0, duration: duration || current?.duration || 0,
          sound: sound.current?.id === current?.id ? sound.current : null, id: current?.id ?? '' });
      },
      seek(progress) {
        const element = audio.current;
        if (!element) return;
        if (progress === null) return void element.pause();
        element.currentTime = (element.duration || duration) * progress;
        if (current) decodeSound(current);
        void play();
      },
      scratch(phase, seconds = 0) {
        const element = audio.current, state = scratchState.current;
        if (!element) return;
        if (phase === 'start') {
          state.resume = !element.paused;
          element.pause();
          state.at = element.currentTime;
          // 唱针搭在唱片上、声音也解码好了才出声；唱臂在支架上时转唱片没有声音。
          const decoded = sound.current?.id === current?.id ? sound.current : null;
          if (decoded && deck.current?.onRecord()) void scratch.start(decoded, state.at);
        } else if (phase === 'end') {
          scratch.stop();
          if (state.resume) void play();
        } else if (element.readyState > 0) {
          state.at = Math.min(Math.max(0, state.at + seconds), element.duration || 0);
          scratch.move(state.at);
          element.currentTime = state.at;
        }
      },
    };
  });
  useEffect(() => {
    const element = canvas.current;
    if (!element) return;
    let created: Deck;
    try {
      created = createDeck(element, {
        onToggle: () => handlers.current.toggle(),
        onSeek: progress => handlers.current.seek(progress),
        onScratch: (phase, seconds) => handlers.current.scratch(phase, seconds),
        onOrbit: setOrbited,
        onFrame: frame => handlers.current.frame(frame),
      });
    } catch {
      setNoDeck(true);
      return;
    }
    deck.current = created;
    return () => { created.dispose(); deck.current = null; };
  }, []);
  useEffect(() => () => scratch.close(), [scratch]);
  // 暂停时唱针留在原处；放完或者还没开始，唱臂回到支架上。
  useEffect(() => {
    deck.current?.set({ playing, onRecord: !!current && (playing || (time > 0 && !ended)), progress: duration ? Math.min(1, time / duration) : 0 });
  }, [playing, current, time, duration, ended]);
  // 离开这一页就停下。
  useEffect(() => { if (!active) audio.current?.pause(); }, [active]);

  const next = () => {
    if (!current || mode === 'repeat') return;
    const others = list.items.filter(item => item.id !== current.id);
    const index = list.items.findIndex(item => item.id === current.id);
    const following = mode === 'shuffle' ? others[Math.floor(Math.random() * others.length)] : list.items[index + 1];
    if (following) select(following);
  };
  // 听到一半（最多 30 秒）才算一次播放，同一首在这次打开里只算一次。
  const countPlay = (element: HTMLAudioElement) => {
    const song = current, length = element.duration || song?.duration || 0;
    if (!song || !length || counted.current.has(song.id) || element.currentTime < Math.min(30, length / 2)) return;
    counted.current.add(song.id);
    patch(song.id, item => ({ ...item, play_count: item.play_count + 1 }));
    void call('community.played', { id: song.id }).catch(() => undefined);
  };
  // 喜欢：先在页面上变，接口失败再改回来。
  const toggleLike = async (song: CommunitySong) => {
    const on = !liked.has(song.id), flip = (set: Set<string>, value: boolean) => { const copy = new Set(set); if (value) copy.add(song.id); else copy.delete(song.id); return copy; };
    setLiked(set => flip(set, on));
    patch(song.id, item => ({ ...item, like_count: Math.max(0, item.like_count + (on ? 1 : -1)) }));
    try {
      const count = await call<number>(on ? 'community.like' : 'community.unlike', { id: song.id });
      patch(song.id, item => ({ ...item, like_count: count }));
    } catch {
      setLiked(set => flip(set, !on));
      patch(song.id, item => ({ ...item, like_count: Math.max(0, item.like_count + (on ? -1 : 1)) }));
    }
  };
  const cycleMode = () => {
    const value = modes[(modes.indexOf(mode) + 1) % modes.length];
    setMode(value);
    writeLocal(modeKey, value);
  };

  const length = duration || current?.duration || 0;
  const modeLabel = t(mode === 'order' ? '@yovoice.communityMusic.modeOrder' : mode === 'shuffle' ? '@yovoice.communityMusic.modeShuffle' : '@yovoice.communityMusic.modeRepeat');
  const filtered = !!(tag || search);
  const isLiked = !!current && liked.has(current.id);
  return <VStack className="community-music" gap={0} data-testid="community-music" data-playing={playing || undefined}>
    <section className="community-music-stage" aria-label={t('@yovoice.communityMusic.deck')}>
      <VStack className="community-music-player" gap={3}>
        <VStack className="community-music-deck" gap={0} hAlign="center" vAlign="center" data-no-deck={noDeck || undefined}>
          <canvas ref={canvas} className="community-music-canvas" title={noDeck ? undefined : t('@yovoice.communityMusic.deckHint')} aria-hidden="true" />
          {noDeck && current ? <HStack className="community-music-disc" gap={0} onClick={toggle}><SongArt song={current} size={480} /></HStack> : null}
          {orbited ? <Button className="community-music-reset" size="sm" variant="ghost" isIconOnly icon={<RotateCcw />} label={t('@yovoice.communityMusic.resetView')} onClick={() => deck.current?.resetView()} /> : null}
        </VStack>
        {noDeck ? null : <Readout bind={readout} />}
      </VStack>
      <VStack className="community-music-liner" gap={3} aria-live="polite">
        {current ? <>
          <HStack gap={4} vAlign="start">
            <HStack className="community-music-cover" gap={0}><SongArt song={current} size={240} /></HStack>
            <VStack className="grow community-music-id" gap={1}>
              <h2>{current.title}</h2>
              <p className="community-music-author"><UserRound size={14} aria-hidden />{current.author.nickname}</p>
              <HStack gap={3} vAlign="center" className="community-music-stats">
                <Button size="sm" variant="ghost" className="community-music-like" icon={<Heart fill={isLiked ? 'currentColor' : 'none'} />} label={`${current.like_count}`}
                  aria-label={t('@yovoice.communityMusic.like')} aria-pressed={isLiked} onClick={() => void toggleLike(current)} />
                <span className="community-music-plays" title={t('@yovoice.communityMusic.plays')} aria-label={`${t('@yovoice.communityMusic.plays')} ${current.play_count}`}><Play size={13} aria-hidden />{current.play_count}</span>
              </HStack>
              {current.tags?.length ? <p className="community-music-tags" title={current.tags.map(tagText).join(' · ')}>{current.tags.map(name => <span key={name}>{tagText(name)}</span>)}</p> : null}
            </VStack>
          </HStack>
          {current.description ? <p className="community-music-desc">{current.description}</p> : null}
          <HStack gap={2} vAlign="center" className="community-music-transport">
            <Button isIconOnly size="sm" variant="primary" className="community-music-play" icon={buffering && playing ? <LoaderCircle className="generation-spinner" /> : playing ? <Pause /> : <Play fill="currentColor" />} label={t(playing ? '@yovoice.communityMusic.pause' : '@yovoice.communityMusic.play')} aria-pressed={playing} onClick={toggle} />
            <input type="range" className="community-music-seek grow" min={0} max={1000} value={length ? Math.round(Math.min(1, time / length) * 1000) : 0} aria-label={t('@yovoice.communityMusic.seek')}
              style={{ '--community-music-progress': `${length ? Math.min(100, time / length * 100) : 0}%` } as CSSProperties}
              onChange={event => { const element = audio.current; if (element && length) { element.currentTime = Number(event.target.value) / 1000 * length; setTime(element.currentTime); } }} />
            <small className="community-music-time">{formatTime(time)} / {formatTime(length)}</small>
            <Button isIconOnly size="sm" variant="ghost" icon={mode === 'order' ? <ListOrdered /> : mode === 'shuffle' ? <Shuffle /> : <Repeat1 />} label={modeLabel} tooltip={modeLabel} onClick={cycleMode} />
          </HStack>
          {audioFailed ? <p className="community-music-status" role="status">{t('@yovoice.communityMusic.audioError')}</p> : null}
          {lyrics === null ? <p className="community-music-status">{t('@yovoice.communityMusic.loading')}</p>
            : lyrics.length ? <ol ref={lyricBox} className="community-music-lyrics" aria-label={t('@yovoice.music.lyrics')}>
              {lyrics.map((line, index) => <li key={index} data-line={index} data-current={index === lyricIndex || undefined}
                onClick={() => { const element = audio.current; if (!element) return; element.currentTime = line.start; setTime(line.start); decodeSound(current); void play(); }}>
                <LyricRow line={line} />
              </li>)}
            </ol>
            : <VStack className="community-music-nolyrics" gap={1}><strong>{t('@yovoice.communityMusic.noLyrics')}</strong><span>{t('@yovoice.communityMusic.noLyricsLead')}</span></VStack>}
        </> : <VStack className="community-music-welcome" gap={2}><h2>{t('@yovoice.communityMusic.pick')}</h2><p>{t('@yovoice.communityMusic.lead')}</p></VStack>}
      </VStack>
    </section>
    <section className="community-music-crate" aria-label={t('@yovoice.communityMusic.crate')}>
      <HStack className="community-music-tools" gap={2} vAlign="center" wrap="wrap">
        <SegmentedControl label={t('@yovoice.communityMusic.sort')} size="sm" value={sort} onChange={value => setSort(value as Sort)}>
          <SegmentedControlItem value="new" label={t('@yovoice.communityMusic.sortNew')} />
          <SegmentedControlItem value="hot" label={t('@yovoice.communityMusic.sortHot')} />
        </SegmentedControl>
        <Selector size="sm" label={t('@yovoice.communityMusic.filter')} isLabelHidden value={tag} onChange={setTag} width="calc(var(--spacing-10) * 4)"
          options={[{ value: '', label: t('@yovoice.communityMusic.allTags') }, ...(tag && !tags.includes(tag) ? [tag] : []).concat(tags).map(name => ({ value: name, label: tagText(name) }))]} />
        <TextInput size="sm" label={t('@yovoice.communityMusic.search')} isLabelHidden placeholder={t('@yovoice.communityMusic.search')} startIcon={<Search />} hasClear value={query} onChange={setQuery} width="calc(var(--spacing-10) * 5)" />
        <Button size="sm" variant={mine ? 'secondary' : 'ghost'} icon={<UserRound />} label={t('@yovoice.communityMusic.mine')} aria-pressed={mine}
          onClick={() => { if (account) setMine(value => !value); else setLoginHint(true); }} />
        {loginHint && !account ? <small className="community-music-hint" role="status">{t('@yovoice.communityMusic.mineLogin')}</small> : null}
      </HStack>
      {failed && !list.items.length ? <VStack className="community-music-empty" gap={2} hAlign="center" role="status">
        <p>{t('@yovoice.communityMusic.error')}</p>
        <Button size="sm" variant="secondary" label={t('@yovoice.communityMusic.retry')} onClick={() => void load(1)} />
      </VStack> : !list.items.length && list.page ? <VStack className="community-music-empty" gap={1} hAlign="center" role="status">
        {filtered ? <p>{t('@yovoice.communityMusic.noMatch')}</p> : mine ? <p>{t('@yovoice.communityMusic.emptyMine')}</p>
          : <><strong>{t('@yovoice.communityMusic.empty')}</strong><p>{t('@yovoice.communityMusic.emptyLead')}</p></>}
      </VStack> : <ul className="community-music-sleeves" aria-busy={loading}>
        {list.items.map(song => <li key={song.id}>
          <button type="button" className="community-music-sleeve" data-song-id={song.id} aria-current={song.id === current?.id || undefined} onClick={() => song.id === current?.id ? toggle() : select(song)}>
            <SongArt song={song} size={240} />
            <span className="community-music-sleeve-title">{song.title}</span>
            <small>{song.author.nickname} · {formatTime(song.duration)}</small>
          </button>
        </li>)}
      </ul>}
      {list.items.length < list.total ? <HStack hAlign="center"><Button size="sm" variant="secondary" label={t('@yovoice.communityMusic.loadMore')} isLoading={loading} onClick={() => void load(list.page + 1)} /></HStack> : null}
    </section>
    <audio ref={audio} preload="metadata" loop={mode === 'repeat'}
      onPlay={() => { setPlaying(true); setEnded(false); }} onPause={() => setPlaying(false)}
      onWaiting={() => setBuffering(true)} onPlaying={() => setBuffering(false)} onCanPlay={() => setBuffering(false)}
      onLoadedMetadata={event => { if (Number.isFinite(event.currentTarget.duration)) setDuration(event.currentTarget.duration); }}
      onTimeUpdate={event => { setTime(event.currentTarget.currentTime); countPlay(event.currentTarget); }}
      onError={() => { if (audio.current?.getAttribute('src')) { setAudioFailed(true); setPlaying(false); } }}
      onEnded={() => { setEnded(true); setPlaying(false); next(); }} />
  </VStack>;
}
