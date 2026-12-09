<script>
  import { tick } from 'svelte'
  import { t as tr } from '../i18n/index.svelte.js'

  let { environments, activeId, disabled = false, onSwitch, onCreate, onSaveAs, onRefresh, onRename, onDelete, onHistory, onRecover } = $props()
  let open = $state(false)
  let busy = $state(false)
  let error = $state('')
  let name = $state('')
  let names = $state({})
  let historyId = $state(null)
  let history = $state([])

  async function run(action) {
    if (busy || disabled) return
    busy = true
    error = ''
    try { await action() }
    catch (e) { error = String(e?.message ?? e) }
    finally {
      busy = false
      await tick()
      if (document.activeElement === document.body) document.querySelector('[data-environment-switch]')?.focus()
    }
  }
  async function choose(event) {
    const select = event.currentTarget
    await run(async () => { await onSwitch(select.value); open = false })
    select.value = activeId
  }
</script>

<div class="environment-controls">
  <select data-environment-switch value={activeId} aria-label={tr('env.choose')} disabled={disabled || busy} onchange={choose}>
    {#each environments as env (env.id)}<option value={env.id}>{env.id === 'everything' ? tr('shell.everything') : env.name}</option>{/each}
  </select>
  <button data-environment-manage type="button" aria-expanded={open} aria-controls="environment-manager" disabled={disabled || busy} onclick={() => open = !open}>{tr('env.manage')}</button>
  {#if error && !open}<span class="error" role="status">{error}</span>{/if}
  {#if open}
    <section id="environment-manager" aria-label={tr('env.manage')}>
      <div class="heading"><h2>{tr('env.manage')}</h2><div class="row"><button type="button" disabled={busy || disabled} onclick={() => run(onRefresh)}>{tr('env.refresh')}</button><button type="button" disabled={busy} onclick={() => open = false}>{tr('common.close')}</button></div></div>
      <p>{tr('env.shared')}</p>
      {#if error}<p class="error" role="status">{error}</p>{/if}
      <form onsubmit={(event) => { event.preventDefault(); run(async () => { await onCreate(name); name = ''; open = false }) }}>
        <label for="environment-name">{tr('env.newName')}</label>
        <div class="row"><input id="environment-name" data-environment-name bind:value={name} maxlength="80" readonly={busy} required /><button data-environment-create disabled={busy || disabled || !name.trim()}>{tr('env.create')}</button></div>
        <button type="button" data-environment-save-as disabled={busy || disabled || !name.trim()} onclick={() => run(async () => { await onSaveAs(name); name = ''; open = false })}>{tr('env.saveAs')}</button>
        <p>{tr('env.saveAsHelp')}</p>
      </form>
      <ul>
        {#each environments as env (env.id)}
          <li>
            <label for={'environment-' + env.id}>{env.id === activeId ? tr('env.current') : tr('env.saved')}</label>
            <input id={'environment-' + env.id} aria-label={tr('env.rename')} value={names[env.id] ?? env.name} readonly={env.id === 'everything' || busy}
              oninput={(event) => names[env.id] = event.target.value} maxlength="80" />
            <div class="row">
              <button type="button" disabled={busy || disabled || env.id === 'everything' || !(names[env.id]?.trim()) || names[env.id] === env.name}
                onclick={() => run(async () => { await onRename(env, names[env.id]); delete names[env.id] })}>{tr('env.rename')}</button>
              <button type="button" data-environment-delete={env.id} disabled={busy || disabled || env.id === 'everything' || env.id === activeId}
                onclick={() => { if (window.confirm(tr('env.deleteConfirm', { name: env.name }))) run(async () => { await onDelete(env); delete names[env.id]; if (historyId === env.id) { historyId = null; history = [] } }) }}>{tr('env.delete')}</button>
              <button type="button" data-environment-history={env.id} disabled={busy || disabled}
                onclick={() => run(async () => { history = await onHistory(env.id); historyId = env.id })}>{tr('env.history')}</button>
            </div>
          </li>
        {/each}
      </ul>
      {#if historyId}
        <section class="history" aria-label={tr('env.history')}>
          <h3>{environments.find(env => env.id === historyId)?.name} — {tr('env.history')}</h3>
          {#if !history.length}<p>{tr('env.noHistory')}</p>{/if}
          {#each history as snapshot (snapshot.revision)}
            <div class="row"><span>{tr('env.revision', { revision: snapshot.revision })} — {new Date(snapshot.updatedAt * 1000).toLocaleString()}</span>
              <button type="button" data-environment-recover={snapshot.revision} disabled={busy || disabled}
                onclick={() => { if (window.confirm(tr('env.recoverConfirm'))) run(async () => { await onRecover(historyId, snapshot); history = await onHistory(historyId) }) }}>{tr('env.recover')}</button>
            </div>
          {/each}
        </section>
      {/if}
    </section>
  {/if}
</div>

<style>
  .environment-controls { position: relative; display: flex; align-items: center; gap: 6px; min-width: 0; }
  select { max-width: 180px; min-width: 70px; }
  button, input, select { font: inherit; color: var(--ink); border: 1px solid var(--line); border-radius: 5px; background: var(--card); padding: 5px 8px; }
  button { cursor: pointer; white-space: nowrap; }
  button:disabled { opacity: .5; cursor: default; }
  #environment-manager { position: fixed; z-index: 30; top: 52px; left: max(60px, calc((100vw - 480px) / 2)); box-sizing: border-box; width: min(470px, calc(100vw - 88px)); max-height: 75vh; overflow: auto; padding: 14px; border: 1px solid var(--line); border-radius: 8px; background: var(--card); box-shadow: 0 8px 24px #0003; }
  h2, h3 { font-size: 14px; margin: 0; }
  p { font-size: 12px; color: var(--mute); line-height: 1.5; }
  .heading, .row { display: flex; align-items: center; gap: 6px; }
  .heading { justify-content: space-between; }
  label { display: block; font-size: 12px; margin: 8px 0 4px; }
  input { box-sizing: border-box; min-width: 0; width: 100%; }
  ul { list-style: none; margin: 12px 0; padding: 0; }
  li { border-top: 1px solid var(--line); padding: 4px 0 10px; }
  li .row { margin-top: 6px; flex-wrap: wrap; }
  .history .row { justify-content: space-between; margin-top: 8px; flex-wrap: wrap; font-size: 12px; }
  .error { color: var(--danger); font-size: 12px; }
</style>
