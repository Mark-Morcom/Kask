<script>
  import { TaskService } from './api.js'
  import { currentTheme, toggleTheme } from './theme.js'
  import { t } from '../i18n/index.svelte.js'
  import { focus } from './focus.js'

  let {
    view,
    lists,
    selectedListID,
    activity,
    width = 240,
    onClose,
    onResize,
    onSelectBoard,
    onNavigate,      // (viewName) => {}
    onSelectList,    // (list) => {}
    onListsChanged,  // () => {}  refresh
  } = $props()

  let addingList = $state(false)
  let newListName = $state('')
  let renamingID = $state(null)
  let renameText = $state('')
  let confirmDeleteID = $state(null)
  let dragListID = $state(null)
  let dropIndex = $state(null)

  let theme = $state(currentTheme())
  function flipTheme() { theme = toggleTheme() }

  const nav = [
    { id: 'home', label: 'nav.home' },
    { id: 'focus', label: 'nav.focus' },
    { id: 'today', label: 'nav.today' },
  ]
  const groups = [
    { id: 'views', label: 'nav.group.views', items: [
      { id: 'all', label: 'nav.all' },
    ]},
    { id: 'library', label: 'nav.group.library', items: [
      { id: 'completed', label: 'nav.completed' },
      { id: 'search', label: 'nav.search' },
      { id: 'dashboard', label: 'nav.lists' },
    ]},
  ]
  // Collapsed state persists per group; a group containing the active
  // view is always shown expanded.
  let collapsed = $state({})
  $effect(() => { loadCollapsed() })
  async function loadCollapsed() {
    const s = await TaskService.Settings()
    const out = {}
    for (const g of groups) out[g.id] = s['nav_group_' + g.id] === '1'
    collapsed = out
  }
  function isOpen(g) {
    if (g.items.some(i => i.id === view)) return true
    return !collapsed[g.id]
  }
  async function toggleGroup(g) {
    collapsed = { ...collapsed, [g.id]: !collapsed[g.id] }
    await TaskService.SetSetting('nav_group_' + g.id, collapsed[g.id] ? '1' : '0')
  }

  async function addList() {
    const name = newListName.trim()
    if (!name) { addingList = false; return }
    await TaskService.CreateList(name, '')
    newListName = ''; addingList = false
    onListsChanged()
  }

  async function commitRename(l) {
    const name = renameText.trim()
    renamingID = null
    if (name && name !== l.name) {
      await TaskService.RenameList(l.id, name)
      onListsChanged()
    }
  }

  async function deleteList(l) {
    await TaskService.DeleteList(l.id)
    confirmDeleteID = null
    onListsChanged()
    if (selectedListID === l.id) onNavigate('dashboard')
  }

  function onListDragStart(e, l) {
    dragListID = l.id
    e.dataTransfer.effectAllowed = 'move'
  }
  function onListDragOver(e, i) {
    if (dragListID == null) return
    e.preventDefault()
    dropIndex = i
  }
  async function onListDrop(e, i) {
    e.preventDefault()
    if (dragListID == null) return
    const ids = lists.map(l => l.id).filter(id => id !== dragListID)
    let at = i
    const from = lists.findIndex(l => l.id === dragListID)
    if (from < i) at = i - 1
    ids.splice(at, 0, dragListID)
    dragListID = null; dropIndex = null
    await TaskService.ReorderLists(ids)
    onListsChanged()
  }
  function onListDragEnd() { dragListID = null; dropIndex = null }

  const labels = { home: 'nav.home', tasks: 'nav.lists', boards: 'nav.board', calendar: 'nav.calendar', timeline: 'nav.gantt', activity: 'gantt.activity', settings: 'nav.settings' }
  let dragWidth = $state(null)
  let resizeStart = 0
  let resizeWidth = 240
  function beginResize(e) {
    if (e.button !== 0) return
    resizeStart = e.clientX
    resizeWidth = width
    dragWidth = width
    e.currentTarget.setPointerCapture(e.pointerId)
  }
  function moveResize(e) {
    if (e.currentTarget.hasPointerCapture(e.pointerId)) dragWidth = Math.max(200, Math.min(360, resizeWidth + e.clientX - resizeStart))
  }
  function finishResize(e) {
    if (dragWidth === null) return
    onResize(dragWidth)
    dragWidth = null
    if (e.currentTarget.hasPointerCapture(e.pointerId)) e.currentTarget.releasePointerCapture(e.pointerId)
  }
  function resizeKey(e) {
    if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
    e.preventDefault()
    onResize(e.key === 'Home' ? 200 : e.key === 'End' ? 360 : Math.max(200, Math.min(360, width + (e.key === 'ArrowLeft' ? -20 : 20))))
  }
</script>

<aside id="context-sidebar" class="sidebar" style:width="{dragWidth ?? width}px" aria-label={t(labels[activity])}>
  <div class="sidebar-heading">
    <div class="brand">{t(labels[activity])}</div>
    <button class="mini" aria-label={t('shell.hideSidebar')} title={t('shell.hideSidebar')} onclick={onClose}>×</button>
  </div>

  <nav aria-label={t('shell.context')}>
    {#if activity === 'home'}
    {#each nav as item}
      <button
        class="nav-item" class:active={view === item.id}
        onclick={() => onNavigate(item.id)}>
        {t(item.label)}
      </button>
    {/each}
    {:else if activity === 'tasks'}
    {#each groups as g}
      <button class="group-head" class:open={isOpen(g)}
        class:has-active={g.items.some(i => i.id === view)}
        onclick={() => toggleGroup(g)}>
        <span class="caret">{isOpen(g) ? '▾' : '▸'}</span>{t(g.label)}
      </button>
      {#if isOpen(g)}
        <div class="group-items">
          {#each g.items as item}
            <button
              class="nav-item" class:active={view === item.id}
              onclick={() => onNavigate(item.id)}>
              {t(item.label)}
            </button>
          {/each}
        </div>
      {/if}
    {/each}
    {:else if activity === 'timeline' || activity === 'activity'}
      <button class="nav-item" class:active={activity === 'timeline'} onclick={() => onNavigate('gantt')}>{t('gantt.planned')}</button>
      <button class="nav-item" class:active={activity === 'activity'} onclick={() => onNavigate('activity')}>{t('gantt.activity')}</button>
    {:else}
      <button class="nav-item active" onclick={() => onNavigate(activity === 'boards' ? 'board' : activity)}>{t(labels[activity])}</button>
    {/if}
  </nav>

  {#if activity === 'tasks' || activity === 'boards'}
  <div class="section-head">
    <span>{t('nav.lists')}</span>
    <button class="mini" title={t('nav.newList')} onclick={() => { addingList = true }}>+</button>
  </div>

  <div class="lists" role="list">
    {#each lists as l, i (l.id)}
      <div
        class="list-row"
        class:drop-above={dropIndex === i && dragListID !== l.id}
        draggable={renamingID !== l.id}
        ondragstart={(e) => onListDragStart(e, l)}
        ondragover={(e) => onListDragOver(e, i)}
        ondrop={(e) => onListDrop(e, i)}
        ondragend={onListDragEnd}
        role="listitem">
        {#if renamingID === l.id}
          <input class="rename" bind:value={renameText} use:focus
            onblur={() => commitRename(l)}
            onkeydown={(e) => { if (e.key === 'Enter') commitRename(l); if (e.key === 'Escape') renamingID = null }} />
        {:else}
          <button class="list-btn" class:active={view === 'list' && selectedListID === l.id}
            onclick={() => activity === 'boards' ? onSelectBoard(l) : onSelectList(l)}
            ondblclick={() => { renamingID = l.id; renameText = l.name }}>
            <span class="name">{l.name}</span>
            {#if l.outstanding > 0}<span class="count">{l.outstanding}</span>{/if}
          </button>
          <span class="row-actions">
            <button class="mini" title={t('lists.rename')} onclick={() => { renamingID = l.id; renameText = l.name }}>✎</button>
            <button class="mini danger" title={t('lists.delete')} onclick={() => confirmDeleteID = l.id}>×</button>
          </span>
        {/if}
        {#if confirmDeleteID === l.id}
          <div class="confirm">
            <p>{t('lists.deleteTitle', { name: l.name })}</p>
            <button class="danger" onclick={() => deleteList(l)}>{t('lists.delete')}</button>
            <button onclick={() => confirmDeleteID = null}>{t('lists.cancel')}</button>
          </div>
        {/if}
      </div>
    {/each}
    <div class="drop-end" role="listitem" ondragover={(e) => onListDragOver(e, lists.length)} ondrop={(e) => onListDrop(e, lists.length)}></div>
  </div>

  {#if addingList}
    <input class="new-list" placeholder={t('lists.name')} bind:value={newListName} use:focus
      onkeydown={(e) => { if (e.key === 'Enter') addList(); if (e.key === 'Escape') { addingList = false; newListName = '' } }}
      onblur={addList} />
  {/if}

  {/if}
  <p class="scope-hint">{t('shell.sharedData')}</p>
  <div class="spacer"></div>
  <div class="foot">
    <button class="nav-item theme" onclick={flipTheme} title={t('lists.theme')}>
      {theme === 'dark' ? t('lists.dark') : t('lists.light')}
    </button>
    <button class="nav-item settings" class:active={view === 'settings'} onclick={() => onNavigate('settings')}>
      {t('nav.settings')}
    </button>
  </div>
  <div class="resize-handle" role="slider" tabindex="0" aria-orientation="horizontal"
    aria-label={t('shell.resizeSidebar')} aria-valuemin="200" aria-valuemax="360" aria-valuenow={dragWidth ?? width}
    onpointerdown={beginResize} onpointermove={moveResize} onpointerup={finishResize} onpointercancel={finishResize}
    onkeydown={resizeKey} ondblclick={() => onResize(240)}></div>
</aside>

<style>
  .sidebar {
    position: relative; flex-shrink: 0; display: flex; flex-direction: column;
    border-right: 1px solid var(--line); background: var(--panel);
    padding: 10px 8px; gap: 4px; height: 100%; overflow-y: auto;
  }
  .sidebar-heading { display: flex; align-items: center; justify-content: space-between; gap: 6px; }
  .brand { font-weight: 700; font-size: 15px; padding: 2px 8px 10px; letter-spacing: .2px; }
  .scope-hint { font-size: 12px; color: var(--mute); padding: 8px; }
  .resize-handle { position: absolute; right: 0; top: 0; bottom: 0; width: 5px; cursor: col-resize; touch-action: none; }
  .resize-handle:hover, .resize-handle:focus-visible { background: var(--accent); }
  nav { display: flex; flex-direction: column; gap: 1px; }
  .nav-item {
    text-align: left; padding: 5px 8px; border: 0; border-radius: 5px;
    background: transparent; cursor: pointer; font-size: 13px; color: var(--ink);
  }
  .nav-item:hover { background: var(--hover); }
  .nav-item.active { background: var(--accent-soft); color: var(--accent); font-weight: 600; }
  .group-head {
    display: flex; align-items: center; gap: 5px; width: 100%;
    text-align: left; padding: 4px 8px; border: 0; border-radius: 5px;
    background: transparent; cursor: pointer; font-size: 11px;
    text-transform: uppercase; letter-spacing: .6px; color: var(--mute);
    margin-top: 8px;
  }
  .group-head:hover { color: var(--ink); }
  .group-head.has-active { color: var(--accent); }
  .caret { font-size: 9px; width: 10px; }
  .group-items { display: flex; flex-direction: column; gap: 1px; padding-left: 15px; }
  .section-head {
    display: flex; justify-content: space-between; align-items: center;
    margin: 14px 8px 4px; font-size: 11px; text-transform: uppercase;
    letter-spacing: .6px; color: var(--mute);
  }
  .lists { display: flex; flex-direction: column; }
  .list-row { position: relative; border-top: 2px solid transparent; }
  .list-row.drop-above { border-top-color: var(--accent); }
  .list-btn {
    display: flex; width: 100%; align-items: center; gap: 6px; padding: 5px 8px;
    border: 0; border-radius: 5px; background: transparent; cursor: pointer; font-size: 13px;
  }
  .list-btn:hover { background: var(--hover); }
  .list-btn.active { background: var(--accent-soft); font-weight: 600; }
  .list-btn .name { flex: 1; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .count { font-size: 11px; color: var(--mute); }
  .row-actions { position: absolute; right: 4px; top: 4px; display: none; gap: 2px; }
  .list-row:hover .row-actions { display: inline-flex; }
  .mini {
    border: 0; background: transparent; cursor: pointer; color: var(--mute);
    font-size: 12px; padding: 1px 4px; border-radius: 3px;
  }
  .mini:hover { background: var(--hover); color: var(--ink); }
  .mini.danger:hover { color: var(--danger); }
  .rename, .new-list {
    width: 100%; padding: 5px 8px; border: 1px solid var(--accent);
    border-radius: 5px; font-size: 13px; outline: none; background: var(--card);
  }
  .new-list { margin-top: 4px; }
  .confirm {
    margin: 2px 4px 6px; padding: 8px; border: 1px solid var(--danger-line); border-radius: 6px;
    background: var(--danger-bg); font-size: 12px;
  }
  .confirm p { margin: 0 0 6px; }
  .confirm button { margin-right: 6px; padding: 3px 10px; border-radius: 4px; border: 1px solid var(--line); background: var(--card); cursor: pointer; }
  .confirm button.danger { background: var(--danger); color: var(--card); border-color: var(--danger); }
  .drop-end { height: 6px; }
  .spacer { flex: 1; }
  .foot { display: flex; justify-content: space-between; align-items: center; margin-top: 8px; border-top: 1px solid var(--line); padding-top: 8px; }
  .foot .nav-item { display: inline-block; width: auto; }
</style>
