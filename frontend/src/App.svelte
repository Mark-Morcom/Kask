<script>
  import { TaskService, BackupService, NotificationService } from './lib/api.js'
  import Sidebar from './lib/Sidebar.svelte'
  import TaskList from './lib/TaskList.svelte'
  import DetailPanel from './lib/DetailPanel.svelte'
  import Home from './lib/Home.svelte'
  import FocusMode from './lib/FocusMode.svelte'

  let view = $state('home')
  let focusMode = $state(false)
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
  let appSettings = $state({})
  let appVersion = $state('')

  async function loadSettings() {
    appSettings = await TaskService.Settings()
    applyTextSize(appSettings.text_size || 'default')
    applyDensity(appSettings.density || 'default')
  }

  function applyTextSize(v) {
    if (v === 'default') document.documentElement.removeAttribute('data-textsize')
    else document.documentElement.setAttribute('data-textsize', v)
  }
  function applyDensity(v) {
    if (v === 'default') document.documentElement.removeAttribute('data-density')
    else document.documentElement.setAttribute('data-density', v)
  }

  async function setPref(key, value) {
    appSettings = { ...appSettings, [key]: value }
    await TaskService.SetSetting(key, value)
    if (key === 'text_size') applyTextSize(value)
    if (key === 'density') applyDensity(value)
  }

  // Keyboard: Escape backs out of whatever is open.
  function onKey(e) {
    if (e.key !== 'Escape') return
    if (focusMode) { focusMode = false; refresh(); return }
    if (detailID) { detailID = null; return }
  }

  // Gentle in-app break reminder (optional, user-configured, dismissible).
  let breakMsg = $state(false)
  let breakTimer = null
  function armBreakReminder() {
    clearInterval(breakTimer)
    breakTimer = null
    if (appSettings.break_enabled !== '1') return
    const mins = parseInt(appSettings.break_interval_min || '45') || 45
    breakTimer = setInterval(async () => {
      if (focusMode && appSettings.break_in_focus !== '1') return
      if (appSettings.notify_native === '1') {
        try {
          await NotificationService.SendNotification({
            id: 'kask-break', title: 'Kask', body: 'Would you like to take a break?',
          })
          return
        } catch { /* fall back to in-app toast */ }
      }
      breakMsg = true
    }, mins * 60000)
  }
  function postponeBreak() {
    breakMsg = false
    if (breakTimer) { clearInterval(breakTimer); armBreakReminder() }
  }
  $effect(() => { armBreakReminder(); return () => clearInterval(breakTimer) })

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
    TaskService.SetSetting('last_view', v)
    if (v === 'dashboard') await loadDashboard()
    if (v === 'all') allTasks = await TaskService.AllTasks()
    if (v === 'completed') archived = await TaskService.Completed()
    if (v === 'today') await loadToday()
    if (v === 'settings') { dbPath = await BackupService.DatabasePath(); await loadSettings(); appVersion = await TaskService.Version() }
    if (v === 'search') { results = null; query = '' }
    if (v === 'focus') { focusMode = true; view = 'home' }
  }

  function selectList(l) {
    selectedListID = l.id
    view = 'list'
    TaskService.SetSetting('last_view', 'list')
    TaskService.SetSetting('last_list', String(l.id))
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

  // Undo: a short window to reverse the last complete/delete.
  let undo = $state(null)   // { label, fn }
  let undoTimer = null
  function offerUndo(label, fn) {
    clearTimeout(undoTimer)
    undo = { label, fn }
    undoTimer = setTimeout(() => undo = null, 9000)
  }
  async function doUndo() {
    clearTimeout(undoTimer)
    const fn = undo?.fn
    undo = null
    if (fn) { await fn(); await refresh() }
  }

  function enterFocus(taskId) {
    if (taskId) TaskService.SetFocusTaskID(taskId)
    focusMode = true
  }

  // Continuity: reopen where the user left off (only on first load).
  let restored = $state(false)
  $effect(() => {
    if (restored || !lists.length || !Object.keys(appSettings).length) return
    restored = true
    const v = appSettings.last_view
    if (v === 'list' && appSettings.last_list) {
      const l = lists.find(x => String(x.id) === appSettings.last_list)
      if (l) { selectedListID = l.id; view = 'list'; return }
    }
    if (v && v !== 'home' && v !== 'list') navigate(v) // navigate() also loads the view's data
  })

  $effect(() => { refreshLists(); loadSettings() })
</script>

<svelte:window onkeydown={onKey} />

<div class="app">
  <Sidebar
    {view} {lists} {selectedListID}
    onNavigate={navigate}
    onSelectList={selectList}
    onListsChanged={refresh} />

  <main>
    {#if view === 'home'}
      <Home onOpenDetail={openDetail} onEnterFocus={enterFocus} onChanged={refresh} {offerUndo} />

    {:else if view === 'dashboard'}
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
        <TaskList listID={selectedListID} onOpenDetail={openDetail} onChanged={refresh} {offerUndo} />
      {/key}

    {:else if view === 'all'}
      <h1>All Tasks</h1>
      {#each allByList() as g (g.list.id)}
        <h2 class="group">{g.list.name}</h2>
        {#key refreshKey}
          <TaskList listID={g.list.id} tasks={g.roots}
            onOpenDetail={openDetail} onChanged={refresh} {offerUndo} />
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
        <h2>Comfort</h2>
        <label class="srow">Text size
          <select value={appSettings.text_size || 'default'}
            onchange={(e) => setPref('text_size', e.target.value)}>
            <option value="default">Default</option>
            <option value="large">Large</option>
            <option value="xlarge">Extra large</option>
          </select>
        </label>
        <label class="srow">Spacing
          <select value={appSettings.density || 'default'}
            onchange={(e) => setPref('density', e.target.value)}>
            <option value="default">Default</option>
            <option value="spacious">Spacious — larger, calmer</option>
          </select>
        </label>

        <h2>Gentle prompts</h2>
        <label class="srow">Occasional prompts
          <input type="checkbox" checked={appSettings.prompts_enabled === '1'}
            onchange={(e) => setPref('prompts_enabled', e.target.checked ? '1' : '0')} />
        </label>
        {#if appSettings.prompts_enabled === '1'}
          <label class="srow">At most every
            <select value={appSettings.prompt_every_hours || '4'}
              onchange={(e) => setPref('prompt_every_hours', e.target.value)}>
              <option value="2">2 hours</option>
              <option value="4">4 hours</option>
              <option value="8">8 hours</option>
              <option value="24">24 hours</option>
            </select>
          </label>
          <p class="hint">One calm suggestion at a time, on the Home screen — e.g. “would you
            like to continue where you left off?”. Always dismissible, never repeated.</p>
        {/if}

        <h2>Break reminders</h2>
        <label class="srow">Suggest a break
          <input type="checkbox" checked={appSettings.break_enabled === '1'}
            onchange={(e) => setPref('break_enabled', e.target.checked ? '1' : '0')} />
        </label>
        {#if appSettings.break_enabled === '1'}
          <label class="srow">Every
            <select value={appSettings.break_interval_min || '45'}
              onchange={(e) => setPref('break_interval_min', e.target.value)}>
              <option value="25">25 minutes</option>
              <option value="45">45 minutes</option>
              <option value="60">60 minutes</option>
              <option value="90">90 minutes</option>
            </select>
          </label>
          <label class="srow">Remind me during Focus Mode
            <input type="checkbox" checked={appSettings.break_in_focus === '1'}
              onchange={(e) => setPref('break_in_focus', e.target.checked ? '1' : '0')} />
          </label>
          <label class="srow">Show as system notification
            <input type="checkbox" checked={appSettings.notify_native === '1'}
              onchange={(e) => setPref('notify_native', e.target.checked ? '1' : '0')} />
          </label>
          <button class="mini-btn" onclick={async () => {
            try { await NotificationService.SendNotification({ id: 'kask-test', title: 'Kask', body: 'Notifications are working.' }) }
            catch { msg = 'System notifications are not available on this system.' }
          }}>Send test notification</button>
          <p class="hint">Breaks are gentle suggestions — never mandatory.</p>
        {/if}

        <h2>Data</h2>
        <p class="path">Database: <code>{dbPath}</code></p>
        <div class="row">
          <button onclick={backup}>Create backup…</button>
          <button onclick={restore}>Restore from backup…</button>
        </div>
        {#if msg}<p class="msg">{msg}</p>{/if}
        <p class="hint">Backups are single SQLite files and can be moved between machines.
          A safety copy is made automatically before every restore.</p>
        <p class="version">Kask v{appVersion}</p>
      </div>
    {/if}
  </main>

  {#if detailID && !focusMode}
    <DetailPanel taskId={detailID} {lists}
      onClose={closeDetail} onNavigate={panelNavigate} onChanged={refresh} {offerUndo} />
  {/if}

  {#if focusMode}
    <FocusMode onExit={() => { focusMode = false; refresh() }} onChanged={refresh} />
  {/if}

  {#if undo}
    <div class="undo-toast">
      <span>{undo.label}</span>
      <button class="undo-btn" onclick={doUndo}>Undo</button>
      <button class="mini-x" onclick={() => undo = null}>×</button>
    </div>
  {/if}

  {#if breakMsg && !focusMode}
    <div class="break-toast">
      <span>Would you like to take a break?</span>
      <button onclick={postponeBreak}>Later</button>
      <button onclick={() => breakMsg = false}>Dismiss</button>
    </div>
  {/if}
</div>

<style>
  .app { display: flex; height: 100%; }
  main { flex: 1; overflow-y: auto; padding: 18px 22px; min-width: 0; }
  h1 { font-size: 17px; margin: 0 0 12px; }
  h2 { font-size: 12px; text-transform: uppercase; letter-spacing: .5px; color: var(--mute); margin: 18px 0 6px; }
  h2.group { margin-top: 14px; }
  .dash { display: grid; grid-template-columns: 1fr 1fr; gap: 8px 32px; max-width: 780px; }
  .dash-list {
    display: flex; justify-content: space-between; width: 100%; padding: 7px 10px;
    border: 1px solid var(--line); border-radius: 6px; background: var(--card);
    cursor: pointer; margin-bottom: 4px; font-size: 13px; text-align: left;
  }
  .dash-list:hover { border-color: var(--dash-line); }
  .dash-task button, .due-row .t, .arch-row .t {
    border: 0; background: none; cursor: pointer; font-size: 13.5px; color: var(--ink);
    padding: 3px 4px; text-align: left;
  }
  .dash-task button:hover, .due-row .t:hover, .arch-row .t:hover, .hit:hover .hit-title { color: var(--accent); }
  .count, .due { font-size: 11.5px; color: var(--mute); }
  .due.over, .dash-task.overdue .due { color: var(--danger); }
  .empty { color: var(--mute); font-size: 12.5px; }
  .due-row, .arch-row { display: flex; align-items: center; gap: 10px; }
  .arch-row .done { text-decoration: line-through; color: var(--mute); }
  .arch-row .mini { border: 1px solid var(--line); background: var(--card); border-radius: 4px; padding: 2px 8px; font-size: 11.5px; cursor: pointer; color: var(--mute); }
  .arch-row .mini:hover { color: var(--accent); border-color: var(--accent); }
  .search {
    width: 100%; max-width: 480px; padding: 7px 12px; border: 1px solid var(--line);
    border-radius: 6px; font-size: 14px; outline: none; margin-bottom: 12px;
  }
  .search:focus { border-color: var(--accent); }
  .hit { padding: 7px 10px; border-radius: 6px; cursor: pointer; }
  .hit:hover { background: var(--hover); }
  .hit-title { font-size: 13.5px; }
  .hit-title.done { text-decoration: line-through; color: var(--mute); }
  .hit-meta { font-size: 11.5px; color: var(--mute); }
  .listdesc { color: var(--mute); font-size: 12.5px; margin: -8px 0 10px; }
  .settings { max-width: 480px; }
  .settings .path { font-size: 12.5px; color: var(--mute); }
  .settings .row { display: flex; gap: 10px; margin: 14px 0; }
  .settings .row button { padding: 7px 14px; border: 1px solid var(--line); border-radius: 6px; background: var(--card); cursor: pointer; font-size: 13px; }
  .settings .row button:hover { border-color: var(--accent); color: var(--accent); }
  .msg { background: var(--ok-bg); border: 1px solid var(--ok-line); padding: 7px 12px; border-radius: 6px; font-size: 12.5px; }
  .hint { font-size: 12px; color: var(--mute); }
  .srow {
    display: flex; justify-content: space-between; align-items: center;
    font-size: 13px; padding: 6px 0; max-width: 320px;
  }
  .srow select { border: 1px solid var(--line); border-radius: 5px; padding: 3px 6px; font-size: 12.5px; background: var(--card); }
  .version { margin-top: 24px; font-size: 11.5px; color: var(--mute); }
  .mini-btn {
    border: 1px solid var(--line); background: none; border-radius: 5px;
    padding: 3px 12px; font-size: 12px; cursor: pointer; color: var(--mute);
  }
  .mini-btn:hover { border-color: var(--accent); color: var(--accent); }
  .undo-toast {
    position: fixed; bottom: 20px; right: 20px; z-index: 30;
    display: flex; align-items: center; gap: 10px;
    background: var(--card); border: 1px solid var(--line); border-radius: 8px;
    padding: 10px 16px; font-size: 13px; box-shadow: 0 4px 18px rgba(0,0,0,.12);
  }
  .undo-btn {
    border: 1px solid var(--accent); background: none; border-radius: 5px;
    padding: 3px 14px; font-size: 12.5px; cursor: pointer; color: var(--accent); font-weight: 600;
  }
  .mini-x { border: 0; background: none; color: var(--mute); cursor: pointer; font-size: 14px; }
  .break-toast {
    position: fixed; bottom: 20px; left: 50%; transform: translateX(-50%);
    display: flex; align-items: center; gap: 10px; z-index: 30;
    background: var(--card); border: 1px solid var(--line); border-radius: 8px;
    padding: 10px 16px; font-size: 13.5px; box-shadow: 0 4px 18px rgba(0,0,0,.12);
  }
  .break-toast button {
    border: 1px solid var(--line); background: none; border-radius: 5px;
    padding: 3px 12px; font-size: 12.5px; cursor: pointer; color: var(--ink);
  }
  .break-toast button:hover { border-color: var(--accent); color: var(--accent); }
  .hbtn {
    float: right; border: 0; background: none; color: var(--accent);
    font-size: 11px; text-transform: none; letter-spacing: 0; cursor: pointer;
  }
  .dash-newlist {
    margin-top: 6px; border: 1px dashed var(--dash-line); background: none; border-radius: 6px;
    color: var(--accent); padding: 7px 10px; width: 100%; cursor: pointer; font-size: 13px;
  }
  .dash-newlist:hover { background: var(--accent-soft); border-color: var(--accent); }
  .add-input {
    margin-top: 6px; width: 100%; padding: 6px 10px; font-size: 13px;
    border: 1px solid var(--accent); border-radius: 6px; outline: none;
  }
</style>
