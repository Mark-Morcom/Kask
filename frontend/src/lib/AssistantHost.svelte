<script>
  // AssistantHost — the reserved assistant slot. Stage 1 renders deterministic
  // guidance from TaskService.Assistant(); a future stage can swap the data
  // source without changing shells. Never blocks app operation on failure.
  import { TaskService } from './api.js'
  import { t as tr } from '../i18n/index.svelte.js'

  let {
    revision = 0,
    collapsible = true,
    collapsed = $bindable(false),
    onOpenDetail = () => {},
  } = $props()

  let data = $state(null)
  let failed = $state(false)

  $effect(() => { revision; load() })
  async function load() {
    try {
      data = await TaskService.Assistant()
      failed = false
    } catch { failed = true; data = null }
  }

  function fmtBusy(min) {
    const h = Math.floor(min / 60), m = min % 60
    return h && m ? `${h}h ${m}m` : h ? `${h}h` : `${m}m`
  }
  function itemText(item) {
    if (item.kind === 'events') {
      if (item.count === 1) return tr('assist.events.one', { t: fmtBusy(item.minutes) })
      return tr('assist.events', { n: item.count, t: fmtBusy(item.minutes) })
    }
    if (item.count === 1 && ['today', 'wip', 'overdue', 'upcoming'].includes(item.kind)) return tr(`assist.${item.kind}.one`)
    const key = { continue: 'assist.continue', today: 'assist.today', wip: 'assist.wip', overdue: 'assist.overdue', upcoming: 'assist.upcoming', calm: 'assist.calm' }[item.kind]
    return tr(key ?? 'assist.calm', { n: item.count })
  }
</script>

<section class="assistant" aria-label={tr('guided.assistant')}>
  <div class="ahead">
    <h2>{tr('guided.assistant')}</h2>
    {#if collapsible}
      <button class="mini" onclick={() => collapsed = !collapsed}
        aria-expanded={!collapsed}>{tr(collapsed ? 'assist.expand' : 'assist.collapse')}</button>
    {/if}
  </div>
  {#if !collapsed}
    {#if failed}
      <p class="abody">{tr('assist.unavailable')}</p>
    {:else if data}
      <p class="greeting">{tr('assist.' + data.greeting)}</p>
      {#each data.items as item}
        <div class="aitem">
          <span class="atext">{itemText(item)}</span>
          {#if item.taskId}
            <button class="ghost" onclick={() => onOpenDetail(item.taskId)}>{tr('assist.openTask')}</button>
          {/if}
        </div>
      {/each}
    {/if}
  {/if}
</section>

<style>
  .assistant { border: 1px solid var(--line); border-radius: 10px; padding: 12px 16px; background: var(--card); }
  .ahead { display: flex; align-items: center; justify-content: space-between; }
  h2 { font-size: 12px; text-transform: uppercase; letter-spacing: .5px; color: var(--mute); margin: 0; }
  .greeting { font-size: 15px; font-weight: 600; margin: 8px 0 4px; }
  .aitem { display: flex; align-items: center; gap: 10px; padding: 3px 0; }
  .atext { flex: 1; font-size: 13.5px; }
  .abody { font-size: 13px; color: var(--mute); margin: 8px 0 0; }
  .ghost { border: 1px solid var(--line); background: none; border-radius: 6px; padding: 3px 10px; font-size: 12px; cursor: pointer; color: var(--accent); }
  .ghost:hover { border-color: var(--accent); background: var(--accent-soft); }
  .mini { border: 0; background: none; color: var(--mute); cursor: pointer; font-size: 12px; }
  .mini:hover { color: var(--accent); }
</style>
