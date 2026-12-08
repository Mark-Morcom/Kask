<script>
  import { t } from '../i18n/index.svelte.js'
  let { editors, activeId, closedCount, titleFor, onActivate, onClose, onMove, onDuplicate, onReopen } = $props()
  let dragging = null
  async function tabKey(e, index) {
    const delta = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0
    if (!delta) return
    e.preventDefault()
    if (e.altKey) { onMove(editors[index].id, delta); return }
    const target = editors[(index + delta + editors.length) % editors.length]
    if (await onActivate(target.id)) document.getElementById('tab-' + target.id)?.focus()
  }
</script>

<div class="tabs-toolbar">
  <div class="tabs" role="tablist" aria-label={t('tabs.open')}>
    {#each editors as editor, index (editor.id)}
      <div class="tab-wrap" role="presentation" draggable="true"
        ondragstart={(e) => { dragging = editor.id; e.dataTransfer.setData('text/plain', editor.id) }}
        ondragover={(e) => e.preventDefault()} ondragend={() => dragging = null}
        ondrop={(e) => { e.preventDefault(); if (dragging) onMove(dragging, index - editors.findIndex(tab => tab.id === dragging)); dragging = null }}>
        <button class="tab" class:active={editor.id === activeId} role="tab" id={'tab-' + editor.id}
          aria-selected={editor.id === activeId} aria-controls="editor-panel" tabindex={editor.id === activeId ? 0 : -1}
          title={titleFor(editor)} onclick={() => onActivate(editor.id)} onkeydown={(e) => tabKey(e, index)}>{titleFor(editor)}</button>
        <button class="close-tab" aria-label={t('tabs.close', { name: titleFor(editor) })} title={t('tabs.close', { name: titleFor(editor) })}
          onclick={() => onClose(editor.id)}>×</button>
      </div>
    {/each}
  </div>
  <button class="tab-tool" disabled={!activeId || editors.length >= 64} title={t('tabs.duplicate')} aria-label={t('tabs.duplicate')} onclick={onDuplicate}>+</button>
  <button class="tab-tool" disabled={!closedCount || editors.length >= 64} title={t('tabs.reopen')} aria-label={t('tabs.reopen')} onclick={onReopen}>↶</button>
</div>

<style>
  .tabs-toolbar { display: flex; min-height: 38px; border-bottom: 1px solid var(--line); background: var(--panel); min-width: 0; }
  .tabs { display: flex; overflow-x: auto; flex: 1; min-width: 0; }
  .tab-wrap { display: flex; flex-shrink: 0; border-right: 1px solid var(--line); }
  button { color: var(--mute); background: transparent; border: 0; cursor: pointer; font: inherit; font-size: 12px; }
  .tab { max-width: 220px; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; padding: 8px 10px; border-top: 2px solid transparent; }
  .tab.active { color: var(--accent); background: var(--card); border-top-color: var(--accent); }
  .close-tab, .tab-tool { padding: 4px 10px; min-width: 32px; }
  button:hover { background: var(--hover); color: var(--ink); }
  button:disabled { opacity: .4; cursor: default; }
</style>
