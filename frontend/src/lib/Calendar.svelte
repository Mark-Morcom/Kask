<script>
  import { untrack } from 'svelte'
  import { TaskService } from './api.js'
  import { t as tr } from '../i18n/index.svelte.js'
  import { focus } from './focus.js'
  import EventDialog from './EventDialog.svelte'

  let {
    savedState = {}, onState = () => {},
    revision = 0,
    onOpen,       // (taskId) => {}
    onChanged,    // () => {}
  } = $props()

  const MODES = ['month', 'week', 'day', 'agenda']
  const initial = untrack(() => savedState.calendar ?? {})
  let mode = $state(initial.mode ?? 'month')
  let cursor = $state(initial.cursor ?? today())           // anchor date (YYYY-MM-DD)
  let tasks = $state([])
  let events = $state([])
  let err = $state('')
  let evDialog = $state(null)  // {event?, day?} when the event dialog is open
  let addingDay = $state(initial.addingDay ?? null)
  let newTitle = $state(initial.newTitle ?? '')
  let creating = $state(false)
  $effect(() => {
    const calendar = { mode, cursor, addingDay, newTitle }
    untrack(() => onState({ calendar }))
  })

  function today() { return new Date().toISOString().slice(0, 10) }
  function toISO(d) {
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  }
  function parseISO(s) { const [y, m, d] = s.split('-').map(Number); return new Date(y, m - 1, d) }
  function addDays(s, n) { const d = parseISO(s); d.setDate(d.getDate() + n); return toISO(d) }
  function dayOf(s) { return s ? s.slice(0, 10) : null }

  let loadVersion = 0
  $effect(() => { revision; mode; cursor; load() })

  async function load() {
    const version = ++loadVersion
    err = ''
    try {
      const { from, to } = range()
      const [nextTasks, nextEvents] = await Promise.all([
        TaskService.CalendarEntries(from, to),
        TaskService.EventsIn(from, to),
      ])
      if (version === loadVersion) { tasks = nextTasks; events = nextEvents ?? [] }
    } catch { if (version === loadVersion) err = tr('cal.loadErr') }
  }

  // Visible date window per mode.
  function range() {
    if (mode === 'month') {
      const d = parseISO(cursor)
      const first = new Date(d.getFullYear(), d.getMonth(), 1)
      const start = addDays(toISO(first), -first.getDay())
      return { from: start, to: addDays(start, 41) }
    }
    if (mode === 'week') {
      const d = parseISO(cursor)
      const start = addDays(cursor, -d.getDay())
      return { from: start, to: addDays(start, 6) }
    }
    if (mode === 'agenda') return { from: cursor, to: addDays(cursor, 30) }
    return { from: cursor, to: cursor }
  }

  function monthGrid() {
    const { from } = range()
    return Array.from({ length: 42 }, (_, i) => addDays(from, i))
  }
  function weekDays() {
    const { from } = range()
    return Array.from({ length: 7 }, (_, i) => addDays(from, i))
  }

  // Every date a task touches within the window.
  function taskDays(t) {
    const out = []
    const s = dayOf(t.startDate), f = dayOf(t.finishDate), due = dayOf(t.dueDate)
    if (s) out.push({ day: s, kind: 'start' })
    if (f && f !== s) out.push({ day: f, kind: 'finish' })
    if (s && f) {
      for (let d = addDays(s, 1); d < f; d = addDays(d, 1)) out.push({ day: d, kind: 'span' })
    }
    if (due) out.push({ day: due, kind: 'due' })
    if (t.isGanttMilestone && due) out.push({ day: due, kind: 'ms' })
    return out
  }

  function eventsFor(day) {
    return events.filter(o => o.day <= day && o.endDay >= day)
  }
  function evTime(o) {
    if (o.event.startMin == null) return ''
    const m = o.event.startMin
    return `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`
  }
  function openEvent(o) { evDialog = { event: o.event, day: o.day } }
  async function closeEventDialog(result) {
    evDialog = null
    if (result) { await load(); onChanged?.() }
  }

  function itemsFor(day) {
    const out = []
    for (const t of tasks) {
      for (const e of taskDays(t)) {
        if (e.day === day) out.push({ t, kind: e.kind })
      }
    }
    return out
  }

  function overdue() {
    const t = today()
    return tasks.filter(x => !x.completedAt && x.dueDate && dayOf(x.dueDate) < t)
  }

  function nav(n) {
    if (mode === 'month') {
      const d = parseISO(cursor); d.setMonth(d.getMonth() + n)
      cursor = toISO(d)
    } else if (mode === 'week') cursor = addDays(cursor, 7 * n)
    else cursor = addDays(cursor, n)
  }

  function label() {
    const d = parseISO(cursor)
    if (mode === 'month') return d.toLocaleDateString(undefined, { month: 'long', year: 'numeric' })
    if (mode === 'week') {
      const { from, to } = range()
      return `${from.slice(5).replace('-', ' ')} – ${to}`
    }
    if (mode === 'agenda') return tr('cal.agenda')
    return d.toLocaleDateString(undefined, { weekday: 'long', day: 'numeric', month: 'long' })
  }

  async function addTask(day) {
    const title = newTitle.trim()
    if (!title) { addingDay = null; return }
    if (creating) return
    creating = true
    let captured = false
    try {
      const created = await TaskService.QuickCapture(title)
      captured = true
      addingDay = null
      newTitle = ''
      await TaskService.UpdateTask(created.id, title, '', day, 1)
      await load()
      onChanged?.()
    } catch { err = tr(captured ? 'cal.dateSaveErr' : 'cal.addErr') }
    finally { creating = false }
  }

  function dayNum(s) { return s.slice(8) }
  const weekdayNames = $derived([0,1,2,3,4,5,6].map(i =>
    new Date(2024, 0, 7 + i).toLocaleDateString(undefined, { weekday: 'short' })))
</script>

<div class="cal">
  <div class="cal-top">
    <div class="cal-nav">
      <button class="mini" onclick={() => nav(-1)}>←</button>
      <button class="mini" onclick={() => cursor = today()}>{tr('cal.today')}</button>
      <button class="mini" onclick={() => nav(1)}>→</button>
      <h1>{label()}</h1>
      <button class="mini evt-add" title={tr('ev.new')} onclick={() => evDialog = { day: cursor }}>◇ {tr('ev.addEvent')}</button>
    </div>
    <div class="cal-modes">
      {#each MODES as m}
        <button class="mini" class:sel={mode === m} onclick={() => mode = m}>{tr('cal.' + m)}</button>
      {/each}
    </div>
  </div>
  {#if err}<p class="err">{err}</p>{/if}

  {#if mode === 'month'}
    <div class="wk-head">
      {#each weekdayNames as w}<span>{w}</span>{/each}
    </div>
    <div class="grid">
      {#each monthGrid() as day}
        {@const items = itemsFor(day)}
        {@const otherMonth = day.slice(0, 7) !== cursor.slice(0, 7)}
        <div class="cell" class:other={otherMonth} class:today={day === today()}>
          <div class="cell-head">
            <span class="num">{dayNum(day)}</span>
            <button class="cell-add" title={tr('cal.add')}
              onclick={() => { addingDay = day; newTitle = '' }}>+</button>
          </div>
          {#if addingDay === day}
            <input class="add-in" readonly={creating} aria-busy={creating} bind:value={newTitle} use:focus
              placeholder={tr('cal.addPlaceholder')}
              onkeydown={(e) => { if (e.key === 'Enter') addTask(day); if (e.key === 'Escape') addingDay = null }}
              onblur={() => { if (!newTitle.trim()) addingDay = null }} />
          {/if}
          {#each eventsFor(day).slice(0, 2) as o}
            <button class="ev evt" onclick={() => openEvent(o)} title={o.event.title}>
              <span class="evt-time">{evTime(o) || '◆'}</span>{o.event.title}
            </button>
          {/each}
          {#each items.slice(0, Math.max(4 - Math.min(eventsFor(day).length, 2), 2)) as it}
            <button class="ev" class:done={it.t.completedAt} data-k={it.kind}
              onclick={() => onOpen?.(it.t.id)}>
              {#if it.kind === 'due'}<span class="dot due"></span>
              {:else if it.kind === 'start'}<span class="dot start"></span>
              {:else if it.kind === 'finish'}<span class="dot finish"></span>
              {:else if it.kind === 'ms'}<span class="dot ms">◆</span>
              {:else}<span class="dot span"></span>{/if}
              {it.t.title}
            </button>
          {/each}
          {#if items.length > 4}
            <span class="more">{items.length - 4} {tr('cal.more')}</span>
          {/if}
        </div>
      {/each}
    </div>

  {:else if mode === 'week' || mode === 'day'}
    {@const days = mode === 'week' ? weekDays() : [cursor]}
    <div class="cols" style="grid-template-columns: repeat({days.length}, 1fr)">
      {#each days as day}
        <section class="day-col">
          <header class:today={day === today()}>
            {parseISO(day).toLocaleDateString(undefined, { weekday: 'short', day: 'numeric' })}
            <button class="cell-add" onclick={() => { addingDay = day; newTitle = '' }}>+</button>
          </header>
          {#if addingDay === day}
            <input class="add-in" readonly={creating} aria-busy={creating} bind:value={newTitle} use:focus
              placeholder={tr('cal.addPlaceholder')}
              onkeydown={(e) => { if (e.key === 'Enter') addTask(day); if (e.key === 'Escape') addingDay = null }}
              onblur={() => { if (!newTitle.trim()) addingDay = null }} />
          {/if}
          {#each eventsFor(day) as o}
            <button class="ev row evt" onclick={() => openEvent(o)}>
              <span class="kind">{evTime(o) || tr('ev.allDay')}</span>{o.event.title}
            </button>
          {/each}
          {#each itemsFor(day) as it}
            <button class="ev row" class:done={it.t.completedAt} data-k={it.kind}
              onclick={() => onOpen?.(it.t.id)}>
              <span class="kind">{tr('cal.kind.' + it.kind)}</span>{it.t.title}
            </button>
          {/each}
          {#if !itemsFor(day).length && !eventsFor(day).length}<p class="none">{tr('cal.empty')}</p>{/if}
        </section>
      {/each}
    </div>

  {:else}
    <!-- agenda -->
    <div class="agenda">
      {#each Array.from({ length: 30 }, (_, i) => addDays(cursor, i)) as day}
        {@const items = itemsFor(day)}
        {@const evs = eventsFor(day)}
        {#if items.length || evs.length}
          <h3 class:today={day === today()}>
            {parseISO(day).toLocaleDateString(undefined, { weekday: 'long', day: 'numeric', month: 'short' })}
          </h3>
          {#each evs as o}
            <button class="ev row evt" onclick={() => openEvent(o)}>
              <span class="kind">{evTime(o) || tr('ev.allDay')}</span>{o.event.title}
            </button>
          {/each}
          {#each items as it}
            <button class="ev row" class:done={it.t.completedAt} data-k={it.kind}
              onclick={() => onOpen?.(it.t.id)}>
              <span class="kind">{tr('cal.kind.' + it.kind)}</span>{it.t.title}
            </button>
          {/each}
        {/if}
      {/each}
      {#if !tasks.length && !events.length}<p class="none">{tr('cal.empty')}</p>{/if}
    </div>
  {/if}

  {#if overdue().length && mode !== 'day'}
    <details class="overdue-box">
      <summary>{tr('cal.overdue')} ({overdue().length})</summary>
      {#each overdue() as t}
        <button class="ev row" data-k="due" onclick={() => onOpen?.(t.id)}>
          <span class="kind">{t.dueDate.slice(0, 10)}</span>{t.title}
        </button>
      {/each}
    </details>
  {/if}
  {#if evDialog}
    <EventDialog event={evDialog.event ?? null} day={evDialog.day} onClose={closeEventDialog} />
  {/if}
</div>

<style>
  .cal { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .cal-top { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-bottom: 10px; flex-wrap: wrap; }
  .cal-nav { display: flex; align-items: center; gap: 6px; }
  .cal-nav h1 { font-size: 16px; margin: 0 0 0 8px; }
  .cal-modes { display: flex; gap: 4px; }
  .mini { border: 1px solid var(--line); background: var(--card); border-radius: 5px; padding: 4px 10px; font-size: 12px; cursor: pointer; color: var(--ink); }
  .mini.sel { border-color: var(--accent); color: var(--accent); }
  .err { color: var(--danger); font-size: 13px; }

  .wk-head { display: grid; grid-template-columns: repeat(7, 1fr); font-size: 11px; color: var(--mute); padding: 0 2px 4px; }
  .wk-head span { text-align: center; }
  .grid { flex: 1; display: grid; grid-template-columns: repeat(7, 1fr); grid-auto-rows: minmax(84px, 1fr); gap: 4px; min-height: 0; }
  .cell {
    border: 1px solid var(--line); border-radius: 6px; padding: 4px 5px;
    background: color-mix(in srgb, var(--card) 75%, transparent);
    display: flex; flex-direction: column; gap: 2px; overflow: hidden;
  }
  .cell.other { opacity: .45; }
  .cell.today { border-color: var(--accent); }
  .cell-head { display: flex; justify-content: space-between; align-items: center; }
  .num { font-size: 11px; color: var(--mute); }
  .cell-add { border: 0; background: none; color: var(--mute); cursor: pointer; font-size: 12px; padding: 0 3px; opacity: 0; }
  .cell:hover .cell-add, .day-col:hover .cell-add { opacity: 1; }
  .cell-add:hover { color: var(--accent); }

  .ev {
    display: flex; align-items: center; gap: 5px; width: 100%;
    border: 0; background: none; text-align: left; font-size: 11.5px; color: var(--ink);
    padding: 1px 2px; border-radius: 3px; cursor: pointer; overflow: hidden;
    text-overflow: ellipsis; white-space: nowrap;
  }
  .ev:hover { background: var(--hover); }
  .ev.row { padding: 4px 6px; font-size: 12.5px; border-bottom: 1px solid var(--line); border-radius: 0; }
  .ev.done { opacity: .5; text-decoration: line-through; }
  .dot { width: 7px; height: 7px; border-radius: 50%; flex-shrink: 0; }
  .dot.due { background: var(--accent); }
  .dot.start { background: #4a7a4a; }
  .dot.finish { background: #a05a2c; }
  .dot.span { background: var(--mute); border-radius: 2px; }
  .dot.ms { color: var(--accent); font-size: 8px; width: auto; height: auto; background: none; }
  .kind { font-size: 10px; color: var(--mute); text-transform: uppercase; letter-spacing: .3px; min-width: 44px; flex-shrink: 0; }
  .ev.evt { color: var(--accent); }
  .ev.evt:hover { background: color-mix(in srgb, var(--accent) 12%, transparent); }
  .evt-time { font-size: 10px; color: var(--accent); opacity: 0.8; min-width: 30px; flex-shrink: 0; font-variant-numeric: tabular-nums; }
  .evt-add { color: var(--accent); }
  .more { font-size: 10px; color: var(--mute); }

  .cols { flex: 1; display: grid; gap: 8px; min-height: 0; }
  .day-col { border: 1px solid var(--line); border-radius: 7px; padding: 8px; overflow-y: auto; background: color-mix(in srgb, var(--card) 70%, transparent); }
  .day-col header { display: flex; justify-content: space-between; align-items: center; font-size: 12px; color: var(--mute); margin-bottom: 6px; }
  .day-col header.today { color: var(--accent); font-weight: 600; }
  .none { font-size: 11.5px; color: var(--mute); text-align: center; }

  .agenda h3 { font-size: 13px; margin: 14px 0 4px; color: var(--ink); }
  .agenda h3.today { color: var(--accent); }
  .add-in { width: 100%; font-size: 12px; border: 1px solid var(--accent); border-radius: 4px; padding: 4px 6px; background: var(--card); color: var(--ink); }
  .overdue-box { margin-top: 12px; font-size: 12px; }
  .overdue-box summary { cursor: pointer; color: var(--danger); margin-bottom: 4px; }
</style>
