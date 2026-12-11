<script>
  import { untrack, onDestroy } from 'svelte'
  import { TaskService } from './api.js'
  import { t as tr } from '../i18n/index.svelte.js'

  let {
    savedState = {}, onState = () => {},
    revision = 0,
    onOpenDetail,     // (taskId) => {}
    onEnterFocus,     // (taskId) => {}
    onChanged,        // () => {}
    offerUndo,        // (label, fn) => {}
    onError,          // (msg) => {} — transient error display in the shell
  } = $props()

  function fail() { onError?.(tr('shell.actionError')) }

  // Dashboard components. 'on' defaults preserve the classic Home layout;
  // newer components start hidden so nothing changes for existing users.
  const COMPONENTS = [
    { id: 'continue',   on: true  },
    { id: 'capacity',   on: true  },
    { id: 'focus',      on: true  },
    { id: 'due',        on: true  },
    { id: 'overdue',    on: true  },
    { id: 'upcoming',   on: true  },
    { id: 'inProgress', on: false },
    { id: 'recent',     on: false },
    { id: 'boardStrip', on: false },
    { id: 'weekStrip',  on: false },
    { id: 'capture',    on: true  },
    { id: 'events',     on: true  },
  ]

  const initial = untrack(() => savedState.home ?? {})
  let home = $state(null)
  let capture = $state(initial.capture ?? '')
  $effect(() => {
    const home = { capture }
    untrack(() => onState({ home }))
  })
  let captured = $state(false)
  let capturing = $state(false)
  let captureError = $state('')
  let captureTimer
  onDestroy(() => clearTimeout(captureTimer))
  let prompt = $state(null)   // { text, action? } — one gentle prompt at a time
  let layout = $state(COMPONENTS.map(c => ({ ...c })))
  let editing = $state(false)

  $effect(() => { revision; load() })
  let todayEvents = $state([])
  function committedMin() {
    let mins = 0
    for (const o of todayEvents) {
      if (o.event.startMin == null) mins += 480
      else if (o.event.endMin != null && o.event.endMin > o.event.startMin) mins += o.event.endMin - o.event.startMin
    }
    return mins
  }
  function fmtCommitted() {
    const m = committedMin()
    const h = Math.floor(m / 60), r = m % 60
    return h && r ? `${h}h ${r}m` : h ? `${h}h` : `${m}m`
  }
  async function load() {
    home = await TaskService.Home()
    const todayISO = new Date().toISOString().slice(0, 10)
    try { todayEvents = await TaskService.EventsIn(todayISO, todayISO) ?? [] } catch { todayEvents = [] }
    const s = await TaskService.Settings()
    if (s.dashboard_layout) {
      try {
        const saved = JSON.parse(s.dashboard_layout)
        // Merge: saved order first, then any components the save predates.
        const merged = []
        for (const it of saved) {
          const def = COMPONENTS.find(c => c.id === it.id)
          if (def) merged.push({ id: def.id, on: !!it.on })
        }
        for (const c of COMPONENTS) if (!merged.some(m => m.id === c.id)) merged.push({ ...c })
        layout = merged
      } catch { /* invalid JSON — keep defaults */ }
    }
    await maybePrompt(s)
  }

  async function saveLayout() {
    await TaskService.SetSetting('dashboard_layout', JSON.stringify(layout))
  }
  function move(i, dir) {
    const j = i + dir
    if (j < 0 || j >= layout.length) return
    const l = [...layout]
    ;[l[i], l[j]] = [l[j], l[i]]
    layout = l
    saveLayout()
  }
  function toggle(i) {
    layout = layout.map((c, k) => k === i ? { ...c, on: !c.on } : c)
    saveLayout()
  }

  // Gentle prompts: at most one per configured interval, contextual,
  // dismissible, globally disableable. Never guilt-based.
  async function maybePrompt(s) {
    if (s.prompts_enabled !== '1') { prompt = null; return }
    const everyH = parseInt(s.prompt_every_hours || '4') || 4
    const last = parseInt(s.prompt_last_shown || '0') || 0
    if (Date.now() - last * 1000 < everyH * 3600e3) return

    if (home.lastOpened) {
      prompt = { text: tr('prompt.continue'),
                 action: () => onEnterFocus(home.lastOpened.id), label: tr('home.continue') }
    } else if ((home.dueToday?.length || 0) > 0) {
      prompt = { text: tr('prompt.review'), action: null }
    } else {
      prompt = { text: tr('prompt.remember'), action: null }
    }
    await TaskService.SetSetting('prompt_last_shown', String(Math.floor(Date.now() / 1000)))
  }

  function dismissPrompt() { prompt = null }

  async function setCapacity(v) {
    try { await TaskService.SetCapacity(v) } catch { fail(); return }
    await load()
  }

  async function quickCapture() {
    const t = capture.trim()
    if (!t || capturing) return
    capturing = true
    captureError = ''
    try {
      await TaskService.QuickCapture(t)
      capture = ''; captured = true
      clearTimeout(captureTimer)
      captureTimer = setTimeout(() => captured = false, 3000)
      onChanged?.()
    } catch (e) { captureError = String(e?.message ?? e) }
    finally { capturing = false }
  }

  async function unfocus(t) {
    try { await TaskService.SetFocus(t.id, false) } catch { fail(); return }
    await load()
    onChanged?.()
  }

  async function complete(t, e) {
    try { await TaskService.CompleteTask(t.id) } catch { if (e?.target) e.target.checked = false; fail(); return }
    offerUndo?.(`Completed “${t.title}”`, () => TaskService.ReopenTask(t.id))
    await load()
    onChanged?.()
  }

  async function postpone(t) {
    try { await TaskService.PostponeTask(t.id, 1) } catch { fail(); return }
    await load()
    onChanged?.()
  }

  const capacity = $derived(home?.capacity || 'normal')
  const focusTasks = $derived(home?.focusTasks ?? [])
  const dueToday = $derived(home?.dueToday ?? [])
  const overdue = $derived(home?.overdue ?? [])
  const upcoming = $derived(home?.upcoming ?? [])
  const inProgress = $derived(home?.inProgress ?? [])
  const recent = $derived(home?.recent ?? [])
  const boardStrip = $derived(home?.boardStrip ?? [])
  const weekStrip = $derived(home?.weekStrip ?? [])

  // Capacity shapes how much is shown. Low = a short, calm list.
  const visibleFocus = $derived(capacity === 'low' ? focusTasks.slice(0, 3) : focusTasks)
  const visibleDue = $derived(capacity === 'low' ? dueToday.slice(0, 3) : dueToday)
  const showUpcoming = $derived(capacity !== 'low')
  const visible = $derived(layout.filter(c => c.on).map(c => c.id))
</script>

{#if home}
<div class="home">
  <div class="top">
    <h1>{tr('home.greeting')}</h1>
    <button class="mini editbtn" class:sel={editing} onclick={() => editing = !editing}>
      {editing ? tr('home.editDone') : tr('home.editLayout')}
    </button>
  </div>

  {#if editing}
    <div class="editor">
      <p class="ed-lead">{tr('home.editHint')}</p>
      {#each layout as c, i}
        <div class="ed-row">
          <label class="ed-name"><input type="checkbox" checked={c.on} onchange={() => toggle(i)} /> {tr('dash.' + c.id)}</label>
          <button class="mini" disabled={i === 0} onclick={() => move(i, -1)}>▲</button>
          <button class="mini" disabled={i === layout.length - 1} onclick={() => move(i, 1)}>▼</button>
        </div>
      {/each}
    </div>
  {/if}

  {#if prompt}
    <div class="prompt">
      <span>{prompt.text}</span>
      {#if prompt.action}
        <button class="ghost" onclick={prompt.action}>{prompt.label}</button>
      {/if}
      <button class="mini" onclick={dismissPrompt}>{tr('prompt.notNow')}</button>
    </div>
  {/if}

  {#each visible as cid (cid)}

  {#if cid === 'continue' && home.lastOpened}
    <section class="continue">
      <p class="lead">{tr('home.lastOpened')}</p>
      <div class="row">
        <button class="task-link" onclick={() => onOpenDetail(home.lastOpened.id)}>
          {home.lastOpened.title}
        </button>
        <button class="ghost" onclick={() => onEnterFocus(home.lastOpened.id)}>{tr('home.continue')}</button>
      </div>
    </section>
  {/if}

  {#if cid === 'capacity'}
    <section class="cap">
      <span class="cap-label">{tr('home.capacity')}</span>
      <div class="cap-btns" role="radiogroup" aria-label={tr('home.capacity')}>
        {#each [['low','home.cap.low'],['normal','home.cap.normal'],['high','home.cap.high']] as [v, labelKey]}
          <button class="cap-btn" class:sel={capacity === v} onclick={() => setCapacity(v)}>{tr(labelKey)}</button>
        {/each}
      </div>
    </section>
  {/if}

  {#if cid === 'focus' && visibleFocus.length}
    <section>
      <h2>{tr('home.yourFocus')}</h2>
      {#each visibleFocus as t (t.id)}
        <div class="task-row">
          <input type="checkbox" title={tr('home.complete')} onchange={(e) => complete(t, e)} />
          <button class="task-link" onclick={() => onOpenDetail(t.id)}>{t.title}</button>
          <button class="ghost" onclick={() => onEnterFocus(t.id)}>{tr('home.focus')}</button>
          <button class="mini" title={tr('home.unfocus')} onclick={() => unfocus(t)}>×</button>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'events' && todayEvents.length}
    <section>
      <h2>{tr('home.eventsToday')}{#if committedMin() > 0}<span class="committed">{tr('home.committed', { t: fmtCommitted() })}</span>{/if}</h2>
      {#each todayEvents as o (o.event.id + o.day)}
        <div class="task-row ev-row">
          <span class="ev-time">{o.event.startMin != null ? String(Math.floor(o.event.startMin / 60)).padStart(2, '0') + ':' + String(o.event.startMin % 60).padStart(2, '0') : tr('ev.allDay')}</span>
          <span class="ev-title">{o.event.title}</span>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'due' && visibleDue.length}
    <section>
      <h2>{tr('home.dueToday')}</h2>
      {#each visibleDue as t (t.id)}
        <div class="task-row">
          <input type="checkbox" title={tr('home.complete')} onchange={(e) => complete(t, e)} />
          <button class="task-link" onclick={() => onOpenDetail(t.id)}>{t.title}</button>
          <button class="ghost" onclick={() => onEnterFocus(t.id)}>{tr('home.focus')}</button>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'overdue' && overdue.length}
    <section>
      <h2>{tr('home.overdue')}</h2>
      {#each (capacity === 'low' ? overdue.slice(0,2) : overdue) as t (t.id)}
        <div class="task-row">
          <input type="checkbox" title={tr('home.complete')} onchange={(e) => complete(t, e)} />
          <button class="task-link" onclick={() => onOpenDetail(t.id)}>{t.title}</button>
          <span class="due">{t.dueDate}</span>
          <button class="mini" title={tr('home.postponeTomorrow')} onclick={() => postpone(t)}>{tr('home.postponeTomorrow')}</button>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'upcoming' && showUpcoming && upcoming.length}
    <section>
      <h2>{tr('home.upcoming')}</h2>
      {#each upcoming.slice(0, 8) as t (t.id)}
        <div class="task-row">
          <button class="task-link" onclick={() => onOpenDetail(t.id)}>{t.title}</button>
          <span class="due">{t.dueDate}</span>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'inProgress' && inProgress.length}
    <section>
      <h2>{tr('dash.inProgress')}</h2>
      {#each inProgress.slice(0, 8) as t (t.id)}
        <div class="task-row">
          <button class="task-link" onclick={() => onOpenDetail(t.id)}>{t.title}</button>
          <button class="ghost" onclick={() => onEnterFocus(t.id)}>{tr('home.focus')}</button>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'recent' && recent.length}
    <section>
      <h2>{tr('dash.recent')}</h2>
      {#each recent.slice(0, 6) as t (t.id)}
        <div class="task-row">
          <button class="task-link" onclick={() => onOpenDetail(t.id)}>{t.title}</button>
        </div>
      {/each}
    </section>
  {/if}

  {#if cid === 'boardStrip' && boardStrip.length}
    <section>
      <h2>{tr('dash.boardStrip')}</h2>
      <div class="strip">
        {#each boardStrip as m (m.id)}
          <span class="chip">{m.name} <b>{m.count}</b></span>
        {/each}
      </div>
    </section>
  {/if}

  {#if cid === 'weekStrip' && weekStrip.length}
    <section>
      <h2>{tr('dash.weekStrip')}</h2>
      <div class="strip">
        {#each weekStrip as d (d.date)}
          {@const dt = new Date(d.date + 'T00:00')}
          <span class="chip" class:today={d.date === weekStrip[0]?.date}>
            {dt.toLocaleDateString(undefined, { weekday: 'short' })} {dt.getDate()}
            {#if d.count}<b>{d.count}</b>{/if}
          </span>
        {/each}
      </div>
    </section>
  {/if}

  {#if cid === 'capture'}
    <section class="capture">
      <h2>{tr('home.capturePrompt')}</h2>
      <div class="capture-row">
        <input class="capture-in" readonly={capturing} aria-busy={capturing} placeholder={tr('home.capturePlaceholder')}
          bind:value={capture}
          onkeydown={(e) => e.key === 'Enter' && quickCapture()} />
        <button class="ghost" disabled={capturing} onclick={quickCapture}>{tr('home.save')}</button>
      </div>
      {#if captureError}<p role="status">{captureError}</p>{/if}
      {#if captured}<p class="ok">{tr('home.saved')}</p>{/if}
    </section>
  {/if}

  {/each}
</div>
{/if}

<style>
  .home { max-width: 560px; margin: 0 auto; }
  .top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }
  h1 { font-size: 20px; margin: 0; font-weight: 600; }
  h2 { font-size: 12px; text-transform: uppercase; letter-spacing: .5px; color: var(--mute); margin: 20px 0 6px; }
  .lead { color: var(--mute); font-size: 13px; margin: 0 0 4px; }
  .continue { margin-bottom: 4px; }
  .editbtn { border: 1px solid var(--line); border-radius: 6px; padding: 3px 10px; font-size: 12px; }
  .editbtn.sel { border-color: var(--accent); color: var(--accent); }
  .editor { border: 1px dashed var(--line); border-radius: 8px; padding: 10px 14px; margin-bottom: 12px; }
  .ed-lead { font-size: 12px; color: var(--mute); margin: 0 0 6px; }
  .ed-row { display: flex; align-items: center; gap: 6px; padding: 2px 0; }
  .ed-name { flex: 1; font-size: 13px; display: flex; align-items: center; gap: 8px; cursor: pointer; }
  .task-row, .continue .row { display: flex; align-items: center; gap: 8px; padding: 4px 0; }
  .task-link {
    flex: 1; text-align: left; border: 0; background: none; cursor: pointer;
    font-size: 14.5px; color: var(--ink); padding: 4px;
  }
  .task-link:hover { color: var(--accent); }
  .continue .task-link { font-size: 15.5px; font-weight: 600; }
  .ghost {
    border: 1px solid var(--line); background: var(--card); border-radius: 6px;
    padding: 4px 12px; font-size: 12.5px; cursor: pointer; color: var(--accent);
  }
  .ghost:hover { border-color: var(--accent); background: var(--accent-soft); }
  .mini { border: 0; background: none; color: var(--mute); cursor: pointer; font-size: 13px; }
  .mini:hover { color: var(--accent); }
  .mini:disabled { opacity: .3; cursor: default; }
  .due { font-size: 11.5px; color: var(--mute); }
  .cap { display: flex; align-items: center; gap: 10px; margin-top: 12px; }
  .cap-label { font-size: 12.5px; color: var(--mute); }
  .cap-btns { display: flex; gap: 6px; }
  .cap-btn {
    border: 1px solid var(--line); background: var(--card); border-radius: 999px;
    padding: 4px 14px; font-size: 12.5px; cursor: pointer; color: var(--mute);
  }
  .cap-btn:hover { border-color: var(--accent); }
  .cap-btn.sel { background: var(--accent-soft); border-color: var(--accent); color: var(--accent); font-weight: 600; }
  .prompt {
    display: flex; align-items: center; gap: 10px; margin: 6px 0 14px;
    padding: 10px 14px; border: 1px solid var(--line); border-radius: var(--radius-card);
    background: var(--card); font-size: 13.5px;
  }
  .prompt span { flex: 1; }
  .strip { display: flex; gap: 6px; flex-wrap: wrap; }
  .chip {
    border: 1px solid var(--line); border-radius: 999px; padding: 4px 12px;
    font-size: 12.5px; color: var(--mute); background: var(--card);
  }
  .chip b { color: var(--accent); margin-left: 4px; }
  .chip.today { border-color: var(--accent); color: var(--ink); }
  .capture { margin-top: 24px; }
  .capture-row { display: flex; gap: 8px; }
  .capture-in {
    flex: 1; padding: 8px 12px; border: 1px solid var(--line); border-radius: 6px;
    font-size: 14px; outline: none; background: var(--card);
  }
  .capture-in:focus { border-color: var(--accent); }
  .ok { color: var(--ok-line); font-size: 12.5px; margin-top: 4px; }
  input[type="checkbox"] { width: 16px; height: 16px; }
  .ev-row { align-items: baseline; }
  .ev-time { font-size: 11px; color: var(--accent); font-variant-numeric: tabular-nums; min-width: 42px; }
  .ev-title { font-size: 13px; color: var(--ink); }
  .committed { font-size: 11px; color: var(--mute); font-weight: 400; margin-left: 8px; }
</style>
