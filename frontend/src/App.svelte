<script>
  import { TaskService, BackupService } from './lib/api.js'
  import Sidebar from './lib/Sidebar.svelte'
  import TaskList from './lib/TaskList.svelte'
  import DetailPanel from './lib/DetailPanel.svelte'

  let view = $state('dashboard')
  let lists = $state([])
  let selectedListID = $state(null)

  let detailID = $state(null)

  // dashboard
  let todayTasks = $state([])
  let overdueTasks = $state([])

  // all tasks
  let allTasks = $state([])

  // completed
  let archived = $state([])

  // search
  let query = $state('')
  let results = $state(null)

  // dashboard quick add
  let newListName = $state('')
  let addingList = $state(false)

  async function quickAddList() {
    const name = newListName.trim()
    if (!name) { addingList = false; return }
    const l = await TaskService.CreateList(name, '')
    newListName = ''; addingList = false
    await refresh()
    selectList(l)
  }

  // settings
  let dbPath = $state('')
  let msg = $state('')

  let refreshKey = $state(0) // bump to force TaskList reloads

  async function refreshLists() {
    lists = await TaskService.Lists()
  }

  async function refresh() {
    await refreshLists()
    refreshKey++
    if (view === 'dashboard') await loadDashboard()
    if (view === 'all') allTasks = await TaskService.AllTasks()
    if (view === 'completed') archived = await TaskService.Completed()
    if (view === 'search' && query.trim()) await doSearch()
    if (view === 'today') await loadToday()
    if (detailID) { /* panel reloads itself via $effect */ }
  }

  async function loadDashboard() {
    todayTasks = await TaskService.TodayTasks()
    overdueTasks = await TaskService.OverdueTasks()
  }
  async function loadToday() {
    todayTasks = await TaskService.TodayTasks()
    overdueTasks = await TaskService.OverdueTasks()
  }

  async function navigate(v) {
    view = v
    if (v === 'dashboard') await loadDashboard()
    if (v === 'all') allTasks = await TaskService.AllTasks()
    if (v === 'completed') archived = await TaskService.Completed()
    if (v === 'today') await loadToday()
    if (v === 'settings') dbPath = await BackupService.DatabasePath()
    if (v === 'search') { results = null; query = '' }
  }

  function selectList(l) {
    selectedListID = l.id
    view = 'list'
  }

  function openDetail(t) { detailID = t.id }
  function closeDetail() { detailID = null }

  // Detail panel navigation: taskId to drill, 'list:<id>' to jump to a list.
  async function panelNavigate(target) {
    if (typeof target === 'string' && target.startsWith('list:')) {
      const lid = +target.slice(5)
      const l = lists.find(x => x.id === lid)
      if (l) { selectList(l); detailID = null }
      return
    }
    detailID = target
  }

  async function doSearch() {
    if (!query.trim()) { results = null; return }
    results = await TaskService.Search(query)
  }

  async function restoreFromArchive(t) {
    await TaskService.ReopenTask(t.id)
    await refresh()
  }

  async function backup() {
    msg = ''
    const path = await BackupService.CreateBackup()
    msg = path ? `Backup written to ${path}` : ''
  }
  async function restore() {
    msg = ''
    try {
      const path = await BackupService.RestoreBackup()
      if (path) {
        msg = `Restored from ${path}`
        detailID = null
        await refresh()
      }
    } catch (e) { msg = String(e?.message ?? e) }
  }

  const selectedList = $derived(lists.find(l => l.id === selectedListID))
  const allByList = $derived(() => {
    const m = new Map()
    for (const l of lists) m.set(l.id, { list: l, roots: [] })
    for (const t of allTasks) {
      if (!t.parentId) m.get(t.listId)?.roots.push(t)
    }
    return [...m.values()].filter(g => g.roots.length)
  })

  $effect(() => { refreshLists() })
</script>

<div class="app">
  <Sidebar
    {view} {lists} {selectedListID}
    onNavigate={navigate}
    onSelectList={selectList}
    onListsChanged={refresh} />

  <main>
    {#if view === 'dashboard'}
      <h1>Dashboard</h1>
      <div class="dash">
        <section>
          <h2>Lists <button class="hbtn" onclick={() => addingList = true}>+ New list</button></h2>
          {#each lists as l}
            <button class="dash-list" onclick={() => selectList(l)}>
              <span>{l.name}</span>
              <span class="count">{l.outstanding} open</span>
            </button>
          {:else}
            <p class="empty">No lists yet — create your first one below.</p>
          {/each}
          {#if addingList}
            <input class="add-input" placeholder="List name…" bind:value={newListName} autofocus
              onkeydown={(e) => { if (e.key === 'Enter') quickAddList(); if (e.key === 'Escape') { addingList = false; newListName = '' } }}
              onblur={() => { if (!newListName.trim()) addingList = false }} />
          {:else}
            <button class="dash-newlist" onclick={() => addingList = true}>＋ New list</button>
          {/if}
        </section>
        <section>
          <h2>Today</h2>
          {#each todayTasks as t}
            <div class="dash-task"><button onclick={() => openDetail(t)}>{t.title}</button></div>
          {:else}<p class="empty">Nothing due today.</p>{/each}
          <h2>Overdue</h2>
          {#each overdueTasks as t}
            <div class="dash-task overdue">
              <button onclick={() => openDetail(t)}>{t.title}</button>
              <span class="due">{t.dueDate}</span>
            </div>
          {:else}<p class="empty">Nothing overdue.</p>{/each}
        </section>
      </div>

    {:else if view === 'list' && selectedList}
      <h1>{selectedList.name}</h1>
      {#if selectedList.description}<p class="listdesc">{selectedList.description}</p>{/if}
      {#key refreshKey + ':' + selectedListID}
        <TaskList listID={selectedListID} onOpenDetail={openDetail} onChanged={refresh} />
      {/key}

    {:else if view === 'all'}
      <h1>All Tasks</h1>
      {#each allByList() as g (g.list.id)}
        <h2 class="group">{g.list.name}</h2>
        {#key refreshKey}
          <TaskList listID={g.list.id} tasks={g.roots}
            onOpenDetail={openDetail} onChanged={refresh} />
        {/key}
      {:else}
        <p class="empty">No active tasks.</p>
      {/each}

    {:else if view === 'today'}
      <h1>Today</h1>
      <h2 class="group">Due today</h2>
      {#each todayTasks as t (t.id)}
        <div class="due-row"><button class="t" onclick={() => openDetail(t)}>{t.title}</button><span class="due">{t.dueDate}</span></div>
      {:else}<p class="empty">Nothing due today.</p>{/each}
      <h2 class="group">Overdue</h2>
      {#each overdueTasks as t (t.id)}
        <div class="due-row"><button class="t overdue" onclick={() => openDetail(t)}>{t.title}</button><span class="due over">{t.dueDate}</span></div>
      {:else}<p class="empty">Nothing overdue.</p>{/each}

    {:else if view === 'completed'}
      <h1>Completed</h1>
      {#each archived as t (t.id)}
        <div class="arch-row">
          <button class="t done" onclick={() => openDetail(t)}>{t.title}</button>
          <span class="due">{t.completedAt ? new Date(t.completedAt*1000).toLocaleDateString() : ''}</span>
          <button class="mini" onclick={() => restoreFromArchive(t)}>Restore</button>
        </div>
      {:else}<p class="empty">Nothing completed yet.</p>{/each}

    {:else if view === 'search'}
      <h1>Search</h1>
      <input class="search" placeholder="Search tasks…" bind:value={query} oninput={doSearch} autofocus />
      {#if results}
        {#each results as r (r.task.id)}
          <div class="hit" onclick={() => openDetail(r.task)}>
            <div class="hit-title" class:done={r.task.completedAt}>{r.task.title}</div>
            <div class="hit-meta">
              {r.listName}{#each r.breadcrumb as b} / {b.title}{/each}
              {#if r.task.completedAt} · completed{/if}
            </div>
          </div>
        {:else}
          <p class="empty">No matches.</p>
        {/each}
      {/if}

    {:else if view === 'settings'}
      <h1>Settings</h1>
      <div class="settings">
        <p class="path">Database: <code>{dbPath}</code></p>
        <div class="row">
          <button onclick={backup}>Create backup…</button>
          <button onclick={restore}>Restore from backup…</button>
        </div>
        {#if msg}<p class="msg">{msg}</p>{/if}
        <p class="hint">Backups are single SQLite files and can be moved between machines.
          A safety copy is made automatically before every restore.</p>
      </div>
    {/if}
  </main>

  {#if detailID}
    <DetailPanel taskId={detailID} {lists}
      onClose={closeDetail} onNavigate={panelNavigate} onChanged={refresh} />
  {/if}
</div>

<style>
  .app { display: flex; height: 100%; }
  main { flex: 1; overflow-y: auto; padding: 18px 22px; min-width: 0; }
  h1 { font-size: 17px; margin: 0 0 12px; }
  h2 { font-size: 12px; text-transform: uppercase; letter-spacing: .5px; color: var(--color-mute); margin: 18px 0 6px; }
  h2.group { margin-top: 14px; }
  .dash { display: grid; grid-template-columns: 1fr 1fr; gap: 8px 32px; max-width: 780px; }
  .dash-list {
    display: flex; justify-content: space-between; width: 100%; padding: 7px 10px;
    border: 1px solid var(--color-line); border-radius: 6px; background: #fff;
    cursor: pointer; margin-bottom: 4px; font-size: 13px; text-align: left;
  }
  .dash-list:hover { border-color: #cfccc2; }
  .dash-task button, .due-row .t, .arch-row .t {
    border: 0; background: none; cursor: pointer; font-size: 13.5px; color: var(--color-ink);
    padding: 3px 4px; text-align: left;
  }
  .dash-task button:hover, .due-row .t:hover, .arch-row .t:hover, .hit:hover .hit-title { color: var(--color-accent); }
  .count, .due { font-size: 11.5px; color: var(--color-mute); }
  .due.over, .dash-task.overdue .due { color: #b3352b; }
  .empty { color: var(--color-mute); font-size: 12.5px; }
  .due-row, .arch-row { display: flex; align-items: center; gap: 10px; }
  .arch-row .done { text-decoration: line-through; color: var(--color-mute); }
  .arch-row .mini { border: 1px solid var(--color-line); background: #fff; border-radius: 4px; padding: 2px 8px; font-size: 11.5px; cursor: pointer; color: var(--color-mute); }
  .arch-row .mini:hover { color: var(--color-accent); border-color: var(--color-accent); }
  .search {
    width: 100%; max-width: 480px; padding: 7px 12px; border: 1px solid var(--color-line);
    border-radius: 6px; font-size: 14px; outline: none; margin-bottom: 12px;
  }
  .search:focus { border-color: var(--color-accent); }
  .hit { padding: 7px 10px; border-radius: 6px; cursor: pointer; }
  .hit:hover { background: #f0efe9; }
  .hit-title { font-size: 13.5px; }
  .hit-title.done { text-decoration: line-through; color: var(--color-mute); }
  .hit-meta { font-size: 11.5px; color: var(--color-mute); }
  .listdesc { color: var(--color-mute); font-size: 12.5px; margin: -8px 0 10px; }
  .settings { max-width: 480px; }
  .settings .path { font-size: 12.5px; color: var(--color-mute); }
  .settings .row { display: flex; gap: 10px; margin: 14px 0; }
  .settings .row button { padding: 7px 14px; border: 1px solid var(--color-line); border-radius: 6px; background: #fff; cursor: pointer; font-size: 13px; }
  .settings .row button:hover { border-color: var(--color-accent); color: var(--color-accent); }
  .msg { background: #eef6ee; border: 1px solid #cfe5cf; padding: 7px 12px; border-radius: 6px; font-size: 12.5px; }
  .hint { font-size: 12px; color: var(--color-mute); }
  .hbtn {
    float: right; border: 0; background: none; color: var(--color-accent);
    font-size: 11px; text-transform: none; letter-spacing: 0; cursor: pointer;
  }
  .dash-newlist {
    margin-top: 6px; border: 1px dashed #cfccc2; background: none; border-radius: 6px;
    color: var(--color-accent); padding: 7px 10px; width: 100%; cursor: pointer; font-size: 13px;
  }
  .dash-newlist:hover { background: var(--color-accent-soft); border-color: var(--color-accent); }
  .add-input {
    margin-top: 6px; width: 100%; padding: 6px 10px; font-size: 13px;
    border: 1px solid var(--color-accent); border-radius: 6px; outline: none;
  }
</style>
