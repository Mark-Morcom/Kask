<script>
  import { untrack } from 'svelte'
  import { TaskService } from './api.js'
  import { t as tr } from '../i18n/index.svelte.js'

  let {
    savedState = {}, onState = () => {},
    revision = 0,
    listID = 0,       // 0 = all lists
    title = '',
    mode = $bindable('planned'),   // 'planned' | 'activity'
    onOpen,           // (taskId) => {}
    onChanged,
  } = $props()

  const SCALES = { week: 26, month: 9, quarter: 3 } // px per day
  const initial = untrack(() => savedState.gantt ?? {})
  let scale = $state(initial.scale ?? 'week')
  let rows = $state([])
  let edges = $state([])
  let collapsed = $state(initial.collapsed ?? {})
  $effect(() => {
    const gantt = { scale, collapsed: $state.snapshot(collapsed) }
    untrack(() => onState({ gantt }))
  })
  let milestones = $state([])
  let err = $state('')

  let loadVersion = 0
  $effect(() => { revision; listID; mode; load() })

  async function load() {
    const version = ++loadVersion
    err = ''
    try {
      if (mode === 'planned') {
        const g = await TaskService.Gantt(listID)
        if (version !== loadVersion) return
        rows = g.rows ?? []
        edges = g.edges ?? []
      } else {
        const [nextMilestones, ar] = await Promise.all([TaskService.Milestones(), TaskService.Activity(listID)])
        if (version !== loadVersion) return
        milestones = nextMilestones
        rows = (ar ?? []).map(r => ({ task: r.task, depth: r.depth, hasChildren: r.hasChildren, segs: segments(r) }))
        edges = []
      }
    } catch { if (version === loadVersion) err = tr('gantt.loadErr') }
  }

  // Milestone → bar class: done columns muted, WIP columns accent, rest grey.
  function phaseClass(milestoneId) {
    const m = milestones.find(m => m.id === milestoneId)
    if (m?.isDone) return 'seg-done'
    if (m?.isWip) return 'seg-doing'
    return 'seg-todo'
  }

  // Build observed phase segments from the event log. The task starts in
  // the first milestone column; each 'moved' event shifts the phase, and
  // 'completed'/'reopened' bookend periods of done-ness.
  function segments(r) {
    const firstCol = milestones.find(m => !m.isDone && m.sortOrder === Math.min(...milestones.filter(m => !m.isDone).map(m => m.sortOrder)))?.id ?? 1
    let phase = firstCol
    let open = true
    const ev = [...(r.events ?? [])].sort((a, b) => a.at - b.at)
    const bps = []
    for (const e of ev) {
      if (e.kind === 'moved' && e.detail) { bps.push({ at: e.at, phase: +e.detail, open: true }); }
      else if (e.kind === 'completed') { bps.push({ at: e.at, open: false }); }
      else if (e.kind === 'reopened') { bps.push({ at: e.at, phase: firstCol, open: true }); }
    }
    const start = ev.find(e => e.kind === 'created')?.at ?? r.task.createdAt
    const now = Math.floor(Date.now() / 1000)
    const out = []
    let cur = start, curPhase = phase, curOpen = true
    for (const b of bps) {
      if (b.at > cur) out.push({ s: cur, f: b.at, cls: curOpen ? phaseClass(curPhase) : 'seg-done' })
      cur = b.at
      if (b.phase) curPhase = b.phase
      curOpen = b.open
    }
    if (cur < now) out.push({ s: cur, f: now, cls: curOpen ? phaseClass(r.task.milestoneId) : 'seg-done' })
    return out.filter(s => s.f > s.s).map(s => ({ ...s, fs: toISO(new Date(s.s * 1000)), ff: toISO(new Date(s.f * 1000)) }))
  }

  function toISO(d) {
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  }
  function parseISO(s) { const [y, m, d] = s.split('-').map(Number); return new Date(y, m - 1, d) }
  function addDays(s, n) { const d = parseISO(s); d.setDate(d.getDate() + n); return toISO(d) }
  function today() { return toISO(new Date()) }

  // Collapse-aware visible rows.
  let visible = $derived.by(() => {
    const out = []
    const hiddenBelow = []
    for (const r of rows) {
      while (hiddenBelow.length && r.depth <= hiddenBelow[hiddenBelow.length - 1]) hiddenBelow.pop()
      if (hiddenBelow.length) continue
      out.push(r)
      if (r.hasChildren && collapsed[r.task.id]) hiddenBelow.push(r.depth)
    }
    return out
  })

  // Chart window: min effective start (or today) → max effective finish, padded.
  let window_ = $derived.by(() => {
    let lo = today(), hi = today()
    for (const r of visible) {
      for (const sg of r.segs ?? []) {
        if (sg.fs < lo) lo = sg.fs
        if (sg.ff > hi) hi = sg.ff
      }
      const s = r.effectiveStart ?? r.effectiveFinish
      const f = r.effectiveFinish ?? r.effectiveStart
      if (s && s < lo) lo = s
      if (f && f > hi) hi = f
      const due = r.task.dueDate?.slice(0, 10)
      if (due && due < lo) lo = due
      if (due && due > hi) hi = due
    }
    return { lo: addDays(lo, -4), hi: addDays(hi, 14) }
  })

  function dayDiff(a, b) {
    return Math.round((parseISO(b) - parseISO(a)) / 86400000)
  }
  function x(day) { return dayDiff(window_.lo, day) * SCALES[scale] }
  let totalW = $derived(dayDiff(window_.lo, window_.hi) * SCALES[scale] + 40)

  // Tick marks on the time axis.
  let ticks = $derived.by(() => {
    const out = []
    const step = scale === 'week' ? 7 : scale === 'month' ? 30 : 90
    for (let d = window_.lo; d <= window_.hi; d = addDays(d, step)) {
      const p = parseISO(d)
      const label = scale === 'week'
        ? p.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
        : p.toLocaleDateString(undefined, { month: 'short', year: 'numeric' })
      out.push({ day: d, x: x(d), label })
    }
    return out
  })

  const ROW_H = 34, LABEL_W = 240
  function barY(i) { return i * ROW_H + 6 }
  function rowOf(id) { return visible.findIndex(r => r.task.id === id) }
  function openFromKey(event, id) {
    if (event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    event.stopPropagation()
    onOpen?.(id)
  }

  // Dependency connectors between visible rows.
  let links = $derived.by(() => {
    const out = []
    for (const e of edges) {
      const fi = rowOf(e.from), ti = rowOf(e.to)
      if (fi < 0 || ti < 0) continue
      const fr = visible[fi], tr_ = visible[ti]
      const fx = fr.effectiveFinish ? x(fr.effectiveFinish) : x(fr.effectiveStart ?? window_.lo)
      const tx = tr_.effectiveStart ? x(tr_.effectiveStart) : x(tr_.effectiveFinish ?? window_.lo)
      out.push({
        x1: LABEL_W + fx, y1: barY(fi) + 13,
        x2: LABEL_W + tx, y2: barY(ti) + 13,
        unmet: !fr.task.completedAt && !tr_.task.completedAt,
      })
    }
    return out
  })
</script>

<div class="gantt">
  <div class="g-top">
    <h1>{title || tr('gantt.title')}</h1>
    <div class="scales">
      <button class="mini" class:sel={mode === 'planned'} aria-pressed={mode === 'planned'} onclick={() => mode = 'planned'}>{tr('gantt.planned')}</button>
      <button class="mini" class:sel={mode === 'activity'} aria-pressed={mode === 'activity'} onclick={() => mode = 'activity'}>{tr('gantt.activity')}</button>
      <span class="ssep"></span>
      {#each Object.keys(SCALES) as s}
        <button class="mini" class:sel={scale === s} aria-pressed={scale === s} onclick={() => scale = s}>{tr('gantt.' + s)}</button>
      {/each}
    </div>
  </div>
  {#if err}<p class="err">{err}</p>{/if}
  {#if !rows.length}
    <p class="empty">{tr('gantt.empty')}</p>
  {:else}
    <div class="chart">
      <svg width={LABEL_W + totalW} height={visible.length * ROW_H + 30}>
        <!-- today line -->
        {#if today() >= window_.lo && today() <= window_.hi}
          <line x1={LABEL_W + x(today())} y1={0} x2={LABEL_W + x(today())} y2={visible.length * ROW_H}
            stroke="var(--accent)" stroke-width="1" stroke-dasharray="3 3" opacity=".5" />
        {/if}
        <!-- ticks -->
        {#each ticks as tk}
          <line x1={LABEL_W + tk.x} y1={0} x2={LABEL_W + tk.x} y2={visible.length * ROW_H}
            stroke="var(--line)" stroke-width="1" />
          <text x={LABEL_W + tk.x + 4} y={visible.length * ROW_H + 18} class="tick">{tk.label}</text>
        {/each}
        <!-- dependency links -->
        {#each links as l}
          <path d={`M ${l.x1} ${l.y1} C ${l.x1 + 16} ${l.y1}, ${l.x2 - 16} ${l.y2}, ${l.x2} ${l.y2}`}
            fill="none" stroke={l.unmet ? 'var(--danger)' : 'var(--mute)'} stroke-width="1.4"
            stroke-dasharray={l.unmet ? '4 3' : 'none'} marker-end="url(#arr)" opacity=".7" />
        {/each}
        <defs>
          <marker id="arr" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto">
            <path d="M0,0 L7,3.5 L0,7" fill="none" stroke="var(--mute)" stroke-width="1.2" />
          </marker>
        </defs>
        <!-- rows -->
        {#each visible as r, i (r.task.id)}
          {@const y = barY(i)}
          <g class="row" class:done={r.task.completedAt}>
            <foreignObject x={0} y={y - 2} width={LABEL_W - 6} height={ROW_H}>
              <div class="label" style="padding-left:{r.depth * 16}px">
                {#if r.hasChildren}
                  <button class="tw" aria-label={r.task.title} aria-expanded={!collapsed[r.task.id]}
                    onclick={() => collapsed = { ...collapsed, [r.task.id]: !collapsed[r.task.id] }}>
                    {collapsed[r.task.id] ? '▸' : '▾'}
                  </button>
                {:else}<span class="tw"></span>{/if}
                <button class="rname" onclick={() => onOpen?.(r.task.id)}>{r.task.title}</button>
              </div>
            </foreignObject>
            {#if r.segs}
              {#each r.segs as sg}
                <rect x={LABEL_W + x(sg.fs)} y={y} width={Math.max(x(sg.ff) - x(sg.fs), 2)}
                  height={14} class={sg.cls} role="button" tabindex="0" aria-label={r.task.title}
                  onkeydown={(event) => openFromKey(event, r.task.id)} onclick={() => onOpen?.(r.task.id)} />
              {/each}
            {:else if r.effectiveStart || r.effectiveFinish}
              {@const bs = r.effectiveStart ?? r.effectiveFinish}
              {@const bf = r.effectiveFinish ?? r.effectiveStart}
              {@const bw = Math.max(x(bf) - x(bs), SCALES[scale])}
              <rect x={LABEL_W + x(bs)} y={y} width={bw} height={14} rx={3}
                class="bar" class:derived={r.derived} class:completed={r.task.completedAt}
                role="button" tabindex="0" aria-label={r.task.title}
                  onkeydown={(event) => openFromKey(event, r.task.id)} onclick={() => onOpen?.(r.task.id)} />
              {#if r.childCount > 0}
                <rect x={LABEL_W + x(bs)} y={y} width={bw * (r.completedChildCount / r.childCount)}
                  height={14} rx={3} class="fill" />
              {/if}
            {/if}
            {#if r.task.isGanttMilestone}
              {@const mx = r.effectiveFinish ?? r.effectiveStart ?? r.task.dueDate?.slice(0,10)}
              {#if mx}
                <path d={`M ${LABEL_W + x(mx)} ${y + 2} l 7 7 l -7 7 l -7 -7 z`} class="ms"
                  role="button" tabindex="0" aria-label={r.task.title}
                  onkeydown={(event) => openFromKey(event, r.task.id)} onclick={() => onOpen?.(r.task.id)} />
              {/if}
            {/if}
            {#if r.task.dueDate && r.task.dueDate.slice(0,10) !== r.effectiveFinish}
              <line x1={LABEL_W + x(r.task.dueDate.slice(0,10))} y1={y - 2}
                x2={LABEL_W + x(r.task.dueDate.slice(0,10))} y2={y + 16}
                stroke="var(--danger)" stroke-width="1.5" opacity=".7" />
            {/if}
          </g>
        {/each}
      </svg>
    </div>
    <div class="legend">
      {#if mode === 'planned'}
        <span><i class="sw bar-s"></i>{tr('gantt.planned')}</span>
        <span><i class="sw bar-d"></i>{tr('gantt.derived')}</span>
        <span><i class="sw fill-s"></i>{tr('gantt.progress')}</span>
        <span><i class="sw ms-s">◆</i>{tr('gantt.milestone')}</span>
        <span><i class="sw due-s"></i>{tr('gantt.due')}</span>
        <span><i class="sw dep-s"></i>{tr('gantt.unmet')}</span>
      {:else}
        <span><i class="sw seg-todo-s"></i>{tr('gantt.waiting')}</span>
        <span><i class="sw seg-doing-s"></i>{tr('gantt.inProgress')}</span>
        <span><i class="sw seg-done-s"></i>{tr('gantt.done')}</span>
        <span class="note">{tr('gantt.activityNote')}</span>
      {/if}
    </div>
  {/if}
</div>

<style>
  .gantt { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .g-top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
  .g-top h1 { font-size: 17px; margin: 0; }
  .scales { display: flex; gap: 4px; }
  .mini { border: 1px solid var(--line); background: var(--card); border-radius: 5px; padding: 4px 10px; font-size: 12px; cursor: pointer; color: var(--ink); }
  .mini.sel { border-color: var(--accent); color: var(--accent); }
  .err { color: var(--danger); font-size: 13px; }
  .empty { color: var(--mute); font-size: 13px; margin-top: 30px; text-align: center; }
  .chart { flex: 1; overflow: auto; border: 1px solid var(--line); border-radius: 8px; background: color-mix(in srgb, var(--card) 65%, transparent); }
  .tick { font-size: 10px; fill: var(--mute); }
  .label { display: flex; align-items: center; gap: 2px; height: 100%; overflow: hidden; }
  .tw { width: 14px; border: 0; background: none; color: var(--mute); font-size: 9px; cursor: pointer; padding: 0; flex-shrink: 0; }
  .rname {
    border: 0; background: none; font-size: 12px; color: var(--ink); cursor: pointer;
    padding: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  .rname:hover { color: var(--accent); }
  button:focus-visible, [role="button"]:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
  .done .rname { text-decoration: line-through; color: var(--mute); }
  .bar { fill: color-mix(in srgb, var(--accent) 45%, transparent); cursor: pointer; }
  .bar.derived { fill: none; stroke: var(--accent); stroke-dasharray: 4 3; stroke-width: 1.2; }
  .bar.completed { fill: var(--mute); opacity: .4; }
  .fill { fill: var(--accent); opacity: .75; pointer-events: none; }
  .ms { fill: var(--accent); cursor: pointer; }
  .legend { display: flex; gap: 16px; margin-top: 8px; font-size: 11px; color: var(--mute); flex-wrap: wrap; }
  .sw { display: inline-block; width: 14px; height: 8px; border-radius: 2px; margin-right: 4px; vertical-align: middle; }
  .sw.bar-s { background: color-mix(in srgb, var(--accent) 45%, transparent); }
  .sw.bar-d { background: none; border: 1px dashed var(--accent); }
  .sw.fill-s { background: var(--accent); }
  .sw.ms-s { background: none; color: var(--accent); height: auto; width: auto; }
  .sw.due-s { width: 2px; height: 10px; background: var(--danger); border-radius: 0; }
  .sw.dep-s { width: 14px; height: 0; border-top: 2px dashed var(--danger); border-radius: 0; }
  .ssep { width: 8px; }
  .note { font-style: italic; }
  .seg-todo { fill: color-mix(in srgb, var(--mute) 35%, transparent); cursor: pointer; }
  .seg-doing { fill: color-mix(in srgb, var(--accent) 60%, transparent); cursor: pointer; }
  .seg-done { fill: var(--mute); opacity: .35; cursor: pointer; }
  .sw.seg-todo-s { background: color-mix(in srgb, var(--mute) 35%, transparent); }
  .sw.seg-doing-s { background: color-mix(in srgb, var(--accent) 60%, transparent); }
  .sw.seg-done-s { background: var(--mute); opacity: .5; }
</style>
