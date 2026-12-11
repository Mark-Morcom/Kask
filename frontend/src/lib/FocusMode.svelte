<script>
  import { TaskService } from './api.js'
  import { t as tr } from '../i18n/index.svelte.js'

  let {
    onExit,           // () => {}
    onChanged,        // () => {}
  } = $props()

  let detail = $state(null)
  let queue = $state([])
  let err = $state('')
  let todayEvents = $state([])
  let focusedSecs = $state(0)

  $effect(() => { init() })

  // Gentle elapsed-time indicator — persisted so leaving and returning
  // continues the count rather than resetting it.
  let tickTimer = null
  $effect(() => () => clearInterval(tickTimer))

  // Recorded focus sessions: a heartbeat every two minutes keeps the open
  // session accurate, so closing the app mid-session loses at most that
  // much rather than inflating time away. Best-effort — a missed beat
  // must never interrupt the focus flow.
  const beat = () => TaskService.FocusHeartbeat().catch(() => {})
  let beatTimer = null
  $effect(() => {
    beat()
    beatTimer = setInterval(beat, 2 * 60 * 1000)
    return () => clearInterval(beatTimer)
  })

  async function startClock(id) {
    // Best-effort: the clock is a gentle indicator, so a settings failure
    // must never break the focus flow — just start counting from now.
    let started = 0
    const key = `focus_started_${id}`
    try {
      const s = await TaskService.Settings()
      started = parseInt(s[key] || '0') || 0
      if (!started) {
        started = Math.floor(Date.now() / 1000)
        await TaskService.SetSetting(key, String(started))
      }
    } catch { started = started || Math.floor(Date.now() / 1000) }
    clearInterval(tickTimer)
    const update = () => focusedSecs = Math.max(0, Math.floor(Date.now() / 1000) - started)
    update()
    tickTimer = setInterval(update, 30000)
  }

  function fmtElapsed() {
    const m = Math.round(focusedSecs / 60)
    if (m < 1) return tr('focus.elapsed.now')
    if (m < 60) return tr('focus.elapsed.min', { n: m })
    const h = Math.floor(m / 60), r = m % 60
    return tr(r ? 'focus.elapsed.hrmin' : 'focus.elapsed.hr', { h, m: r })
  }

  async function loadEvents() {
    const todayISO = new Date().toISOString().slice(0, 10)
    try { todayEvents = await TaskService.EventsIn(todayISO, todayISO) ?? [] } catch { todayEvents = [] }
  }
  loadEvents()

  // Next upcoming timed event today — a gentle awareness chip, never an alarm.
  function nextEvent() {
    const now = new Date()
    const nowMin = now.getHours() * 60 + now.getMinutes()
    const timed = todayEvents
      .filter(o => o.event.startMin != null && o.event.startMin > nowMin - 1)
      .sort((a, b) => a.event.startMin - b.event.startMin)
    return timed[0] ?? null
  }
  function fmtNext(o) {
    const now = new Date()
    const diff = o.event.startMin - (now.getHours() * 60 + now.getMinutes())
    if (diff <= 0) return tr('focus.evNow', { title: o.event.title })
    if (diff < 60) return tr('focus.evSoon', { title: o.event.title, n: diff })
    return tr('focus.evLater', { title: o.event.title, h: Math.floor(diff / 60), m: diff % 60 })
  }

  async function init() {
    let h
    try { h = await TaskService.Home() }
    catch (e) { err = String(e?.message ?? e); return }
    // Suggested sequence: focus picks, then due today, then overdue — no forced order.
    const seen = new Set()
    queue = [...h.focusTasks, ...h.dueToday, ...h.overdue]
      .filter(t => !seen.has(t.id) && seen.add(t.id))
      .map(t => t.id)
    let id = h.focusTaskId
    if (!id) {
      if (h.lastOpened) id = h.lastOpened.id
      else if (queue.length) id = queue[0]
    }
    if (id) await show(id)
  }

  async function show(id) {
    err = ''
    try {
      detail = await TaskService.Detail(id)
      await TaskService.SetFocusTaskID(id)
      startClock(id)
      if (!queue.includes(id)) queue = [id, ...queue]
    } catch (e) {
      // Task was deleted or completed elsewhere — step off it.
      queue = queue.filter(x => x !== id)
      if (queue.length) await show(queue[0])
      else { detail = null; await TaskService.SetFocusTaskID(0) }
    }
  }

  function idx() { return detail ? queue.indexOf(detail.task.id) : -1 }

  async function prev() { const i = idx(); if (i > 0) await show(queue[i - 1]) }
  async function next() {
    const i = idx()
    if (i >= 0 && i < queue.length - 1) await show(queue[i + 1])
    else if (i < 0 && queue.length) await show(queue[0])
  }

  async function complete() {
    err = ''
    try {
      const doneId = detail.task.id
      await TaskService.CompleteTask(doneId)
      TaskService.SetSetting(`focus_started_${doneId}`, '') // clear its clock
      queue = queue.filter(x => x !== doneId)
      onChanged?.()
      if (queue.length) await show(queue[Math.min(idx(), queue.length - 1)] ?? queue[0])
      else { detail = null; await TaskService.SetFocusTaskID(0) }
    } catch {
      err = tr('focus.blocked')
    }
  }

  async function exit() {
    // Exiting is a navigation decision — never trap the user in focus mode
    // because the bookkeeping write failed.
    try { await TaskService.SetFocusTaskID(0) } catch { /* recorded next time */ }
    onExit?.()
  }
</script>

<div class="focus">

  <div class="top">
    <button class="link" onclick={exit}>{tr('focus.back')}</button>
  </div>

  {#if detail}
    <div class="card">
      {#if detail.breadcrumb.length}
        <p class="ctx">
          {detail.listName} {#each detail.breadcrumb as b}/ {b.title} {/each}
        </p>
      {:else}
        <p class="ctx">{detail.listName}</p>
      {/if}

      <h1 class:done={detail.task.completedAt}>{detail.task.title}</h1>

      {#if detail.task.description}
        <p class="desc">{detail.task.description}</p>
      {/if}

      <div class="meta">
        {#if detail.task.dueDate}<span class="chip">{tr('focus.due', { date: detail.task.dueDate })}</span>{/if}
        {#if detail.task.priority === 2}<span class="chip">{tr('focus.highPriority')}</span>{/if}
        <span class="chip calm">{fmtElapsed()}</span>
        {#if nextEvent()}<span class="chip ev-chip">{fmtNext(nextEvent())}</span>{/if}
        {#if queue.length > 1}<span class="chip calm">{tr('focus.position', { i: idx() + 1, n: queue.length })}</span>{/if}
      </div>

      {#if detail.children.length}
        <div class="steps">
          <h2>{tr('focus.steps')}</h2>
          {#each detail.children as c (c.id)}
            <div class="step">
              <input type="checkbox" title={tr('focus.markComplete')}
                onchange={async (e) => {
                  err = ''
                  try { await TaskService.CompleteTask(c.id) } catch { e.target.checked = false; err = tr('shell.actionError'); return }
                  detail = await TaskService.Detail(detail.task.id)
                  onChanged?.()
                }} />
              <button class="step-title" onclick={() => show(c.id)}>{c.title}</button>
            </div>
          {/each}
        </div>
      {/if}

      {#if err}<p class="err">{err}</p>{/if}

      <div class="actions">
        <button class="done-btn" onclick={complete}>{tr('focus.markComplete')}</button>
        <button class="nav" onclick={prev} disabled={idx() <= 0}>{tr('focus.previous')}</button>
        <button class="nav" onclick={next}>{tr('focus.next')}</button>
      </div>
    </div>
  {:else}
    <div class="card empty">
      <p>{tr('focus.empty')}</p>
      <p class="sub">{tr('focus.emptyHint')}</p>
      <button class="link" onclick={exit}>{tr('focus.back')}</button>
    </div>
  {/if}
</div>

<style>
  .focus {
    flex: 1; min-height: 0; width: 100%;
    background: var(--paper); display: flex; flex-direction: column;
    align-items: center; overflow-y: auto;
  }
  .top { width: 100%; max-width: 560px; padding: 16px 20px; }
  .link { border: 0; background: none; color: var(--mute); cursor: pointer; font-size: 13px; }
  .link:hover { color: var(--accent); }
  .card {
    width: 100%; max-width: 560px; margin-top: 4vh; padding: 0 20px 40px;
  }
  .card.empty { text-align: center; margin-top: 20vh; }
  .ctx { font-size: 12px; color: var(--mute); margin: 0 0 6px; }
  h1 { font-size: 24px; font-weight: 600; margin: 0 0 8px; }
  h1.done { text-decoration: line-through; color: var(--mute); }
  .desc { font-size: 15px; line-height: 1.55; color: var(--ink); white-space: pre-wrap; }
  .meta { display: flex; gap: 8px; margin-top: 10px; }
  .chip {
    font-size: 12px; color: var(--mute); border: 1px solid var(--line);
    border-radius: 999px; padding: 2px 10px;
  }
  .chip.calm { border-style: dashed; }
  .steps { margin-top: 18px; }
  h2 { font-size: 12px; text-transform: uppercase; letter-spacing: .5px; color: var(--mute); margin: 0 0 6px; }
  .step { display: flex; align-items: center; gap: 8px; padding: 4px 0; }
  .step-title { flex: 1; text-align: left; border: 0; background: none; cursor: pointer; font-size: 14.5px; color: var(--ink); }
  .step-title:hover { color: var(--accent); }
  .err { color: var(--danger); font-size: 13px; margin-top: 12px; }
  .actions { display: flex; gap: 8px; margin-top: 28px; flex-wrap: wrap; }
  .done-btn {
    background: var(--accent); color: var(--accent-ink, #fff); border: 0;
    border-radius: 6px; padding: 9px 18px; font-size: 14px; cursor: pointer;
  }
  .nav {
    border: 1px solid var(--line); background: var(--card); border-radius: 6px;
    padding: 9px 16px; font-size: 13px; cursor: pointer; color: var(--ink);
  }
  .nav:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }
  .nav:disabled { opacity: .4; cursor: default; }
  input[type="checkbox"] { width: 17px; height: 17px; }
  .sub { color: var(--mute); font-size: 13px; }
  .ev-chip { color: var(--accent); border-color: color-mix(in srgb, var(--accent) 40%, transparent); }
</style>
