<script>
  import { TaskService } from './api.js'

  let {
    taskId,
    lists,
    onClose,          // () => {}
    onNavigate,       // (taskId) => {}  — drill into a child / breadcrumb
    onChanged,        // () => {}        — data mutated
  } = $props()

  let detail = $state(null)
  let title = $state('')
  let description = $state('')
  let dueDate = $state('')
  let priority = $state(1)
  let newSub = $state('')
  let addingSub = $state(false)
  let showCompleted = $state(false)
  let err = $state('')
  let dirty = $state(false)

  $effect(() => { load(taskId) })

  async function load(id) {
    err = ''
    detail = await TaskService.Detail(id)
    title = detail.task.title
    description = detail.task.description ?? ''
    dueDate = detail.task.dueDate ?? ''
    priority = detail.task.priority
    dirty = false
  }

  async function save() {
    if (!dirty) return
    err = ''
    try {
      await TaskService.UpdateTask(detail.task.id, title, description,
        dueDate || null, priority)
      dirty = false
      await load(detail.task.id)
      onChanged?.()
    } catch (e) { err = String(e?.message ?? e) }
  }

  async function toggleComplete() {
    err = ''
    try {
      if (detail.task.completedAt) await TaskService.ReopenTask(detail.task.id)
      else await TaskService.CompleteTask(detail.task.id)
      await load(detail.task.id)
      onChanged?.()
    } catch (e) {
      err = detail.task.completedAt ? String(e?.message ?? e)
        : 'This task has incomplete subtasks — finish them first.'
    }
  }

  async function del() {
    await TaskService.DeleteTask(detail.task.id)
    onClose(); onChanged?.()
  }

  async function addSub() {
    const t = newSub.trim()
    if (!t) { addingSub = false; return }
    err = ''
    try {
      await TaskService.CreateTask(detail.task.listId, detail.task.id, t)
      newSub = ''
      await load(detail.task.id)
      onChanged?.()
    } catch (e) { err = String(e?.message ?? e) }
  }

  async function completeChild(t) {
    err = ''
    try { await TaskService.CompleteTask(t.id) }
    catch (e) { err = `“${t.title}” has incomplete subtasks.` ; return }
    await load(detail.task.id); onChanged?.()
  }

  async function reopenChild(t) {
    await TaskService.ReopenTask(t.id)
    await load(detail.task.id); onChanged?.()
  }

  async function moveToList(e) {
    const lid = +e.target.value
    if (lid === detail.task.listId) return
    err = ''
    try {
      await TaskService.MoveTask(detail.task.id, lid, null, 1 << 30)
      await load(detail.task.id); onChanged?.()
    } catch (e2) { err = String(e2?.message ?? e2) }
  }

  function fmt(ts) {
    return new Date(ts * 1000).toLocaleString()
  }
</script>

{#if detail}
<div class="panel">
  <div class="crumbs">
    <button class="close" onclick={onClose} title="Close">×</button>
    <span class="crumb" onclick={() => onNavigate('list:' + detail.task.listId)}>{detail.listName}</span>
    {#each detail.breadcrumb as b}
      <span class="sep">/</span>
      <button class="crumb" onclick={() => onNavigate(b.id)}>{b.title}</button>
    {/each}
  </div>

  <div class="body">
    {#if err}<div class="err">{err}</div>{/if}

    <div class="title-row">
      <input type="checkbox" checked={!!detail.task.completedAt}
        title={detail.task.completedAt ? 'Reopen' : 'Complete'}
        onchange={toggleComplete} />
      <input class="title-in" class:done={detail.task.completedAt} bind:value={title}
        oninput={() => dirty = true} onblur={save}
        onkeydown={(e) => e.key === 'Enter' && e.target.blur()} />
    </div>

    <textarea class="desc" placeholder="Add a description…" rows="3"
      bind:value={description} oninput={() => dirty = true} onblur={save}></textarea>

    <div class="fields">
      <label>Due
        <input type="text" class="due-in" placeholder="e.g. next friday 6pm" bind:value={dueDate}
          onchange={() => { dirty = true; save() }} />
      </label>
      <label>Priority
        <select bind:value={priority} onchange={() => { dirty = true; save() }}>
          <option value={0}>Low</option>
          <option value={1}>Normal</option>
          <option value={2}>High</option>
        </select>
      </label>
      <label>List
        <select value={detail.task.listId} onchange={moveToList}>
          {#each lists as l}<option value={l.id}>{l.name}</option>{/each}
        </select>
      </label>
    </div>

    <div class="sub-head">
      <span>Subtasks
        {#if detail.children.length + detail.completed.length > 0}
          <em>{detail.completed.length}/{detail.children.length + detail.completed.length} done</em>
        {/if}
      </span>
      <button class="mini" onclick={() => addingSub = true}>+ Add</button>
    </div>

    <div class="subs">
      {#each detail.children as c (c.id)}
        <div class="sub-row">
          <input type="checkbox" onchange={() => completeChild(c)} />
          <button class="sub-title" onclick={() => onNavigate(c.id)}>{c.title}</button>
          {#if c.dueDate}<span class="due">{c.dueDate}</span>{/if}
        </div>
      {/each}

      {#if addingSub}
        <input class="add-input" placeholder="Subtask name…" bind:value={newSub} autofocus
          onkeydown={(e) => { if (e.key === 'Enter') addSub(); if (e.key === 'Escape') { addingSub=false; newSub='' } }}
          onblur={() => { if (!newSub.trim()) addingSub = false; else addSub() }} />
      {/if}

      {#if detail.completed.length}
        <button class="done-toggle" onclick={() => showCompleted = !showCompleted}>
          {showCompleted ? '▾' : '▸'} Completed ({detail.completed.length})
        </button>
        {#if showCompleted}
          {#each detail.completed as c (c.id)}
            <div class="sub-row done">
              <input type="checkbox" checked onchange={() => reopenChild(c)} />
              <button class="sub-title done" onclick={() => onNavigate(c.id)}>{c.title}</button>
            </div>
          {/each}
        {/if}
      {/if}
    </div>

    <div class="meta">
      {#if detail.task.completedAt}<div>Completed {fmt(detail.task.completedAt)}</div>{/if}
      <div>Created {fmt(detail.task.createdAt)}</div>
    </div>

    <div class="actions">
      <button class="danger" onclick={del}>Delete task</button>
    </div>
  </div>
</div>
{/if}

<style>
  .panel {
    width: 340px; flex-shrink: 0; height: 100%; overflow-y: auto;
    border-left: 1px solid var(--color-line); background: #fff;
    display: flex; flex-direction: column;
  }
  .crumbs {
    display: flex; align-items: center; flex-wrap: wrap; gap: 4px;
    padding: 10px 12px; border-bottom: 1px solid var(--color-line);
    font-size: 12px; color: var(--color-mute);
  }
  .close {
    margin-right: 4px; border: 0; background: none; font-size: 16px;
    cursor: pointer; color: var(--color-mute);
  }
  .crumb { border: 0; background: none; cursor: pointer; color: var(--color-accent); font-size: 12px; padding: 0; }
  .sep { color: var(--color-line); }
  .body { padding: 14px; display: flex; flex-direction: column; gap: 12px; }
  .err { background: #fdf0ee; border: 1px solid #ecc7c0; color: #8f2d23; padding: 6px 10px; border-radius: 6px; font-size: 12px; }
  .title-row { display: flex; align-items: center; gap: 8px; }
  .title-in {
    flex: 1; font-size: 15px; font-weight: 600; border: 1px solid transparent;
    border-radius: 5px; padding: 4px 6px; background: transparent;
  }
  .title-in:hover, .title-in:focus { border-color: var(--color-line); background: #fff; outline: none; }
  .title-in.done { text-decoration: line-through; color: var(--color-mute); }
  .desc {
    width: 100%; resize: vertical; border: 1px solid var(--color-line);
    border-radius: 6px; padding: 6px 8px; font-size: 13px; font-family: inherit;
  }
  .fields { display: flex; flex-direction: column; gap: 8px; }
  .fields label { display: flex; align-items: center; justify-content: space-between; font-size: 12px; color: var(--color-mute); }
  .fields input, .fields select { border: 1px solid var(--color-line); border-radius: 5px; padding: 3px 6px; font-size: 12.5px; background: #fff; }
  .sub-head { display: flex; justify-content: space-between; align-items: center; font-size: 12px; text-transform: uppercase; letter-spacing: .5px; color: var(--color-mute); }
  .sub-head em { font-style: normal; text-transform: none; letter-spacing: 0; }
  .subs { display: flex; flex-direction: column; gap: 2px; }
  .sub-row { display: flex; align-items: center; gap: 7px; padding: 3px 2px; border-radius: 4px; }
  .sub-row:hover { background: #f4f3ef; }
  .sub-title { flex: 1; text-align: left; border: 0; background: none; cursor: pointer; font-size: 13px; padding: 0; }
  .sub-title.done { text-decoration: line-through; color: var(--color-mute); }
  .due { font-size: 11px; color: var(--color-mute); }
  .add-input { padding: 4px 8px; border: 1px solid var(--color-accent); border-radius: 5px; font-size: 13px; outline: none; }
  .done-toggle { align-self: flex-start; border: 0; background: none; color: var(--color-mute); font-size: 12px; cursor: pointer; padding: 4px 0; }
  .meta { font-size: 11px; color: var(--color-mute); display: flex; flex-direction: column; gap: 2px; }
  .actions { border-top: 1px solid var(--color-line); padding-top: 12px; }
  .danger { border: 1px solid #e2c6c2; background: #fdf6f5; color: #b3352b; padding: 5px 12px; border-radius: 5px; cursor: pointer; }
  .mini { border: 0; background: none; color: var(--color-accent); cursor: pointer; font-size: 12px; }
</style>
