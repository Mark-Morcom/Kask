<script>
  import { t } from '../i18n/index.svelte.js'
  let { activity, onNavigate } = $props()
  const items = [
    { id: 'home', view: 'home', label: 'nav.home', path: 'M3 11 12 3l9 8M5 10v11h5v-7h4v7h5V10' },
    { id: 'tasks', view: 'all', label: 'shell.tasks', path: 'm3 6 2 2 4-4M12 6h9M3 13h6m3 0h9M3 20h6m3 0h9' },
    { id: 'boards', view: 'board', label: 'nav.board', path: 'M3 3h5v18H3zm7 0h5v13h-5zm7 0h4v8h-4z' },
    { id: 'calendar', view: 'calendar', label: 'nav.calendar', path: 'M4 5h16v16H4zM4 10h16M8 2v6m8-6v6' },
    { id: 'timeline', view: 'gantt', label: 'nav.gantt', path: 'M3 3v18h18M6 6h8v3H6zm4 6h10v3H10z' },
    { id: 'activity', view: 'activity', label: 'gantt.activity', path: 'M3 12h4l3-8 4 16 3-8h4' },
  ]
</script>

<nav class="activity-bar" aria-label={t('shell.navigation')}>
  {#each items as item}
    <button class:active={activity === item.id} aria-current={activity === item.id ? 'page' : undefined}
      aria-label={t(item.label)} title={t(item.label)} data-activity={item.id} onclick={() => onNavigate(item.view)}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d={item.path} /></svg>
    </button>
  {/each}
  <div class="spacer"></div>
  <button class:active={activity === 'settings'} aria-current={activity === 'settings' ? 'page' : undefined}
    aria-label={t('nav.settings')} title={t('nav.settings')} data-activity="settings" onclick={() => onNavigate('settings')}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 7h16M4 17h16M8 4v6m8 4v6" /></svg>
  </button>
</nav>

<style>
  .activity-bar { width: 54px; flex-shrink: 0; display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 8px 3px; background: var(--panel); border-right: 1px solid var(--line); overflow-y: auto; }
  button { width: 44px; min-height: 44px; flex-shrink: 0; display: grid; place-items: center; border: 0; border-radius: 5px; background: transparent; color: var(--mute); cursor: pointer; }
  button:hover { background: var(--hover); color: var(--ink); }
  button.active { color: var(--accent); background: var(--accent-soft); box-shadow: inset 3px 0 var(--accent); }
  svg { width: 24px; height: 24px; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; vertical-align: middle; }
  .spacer { flex: 1; }
</style>
