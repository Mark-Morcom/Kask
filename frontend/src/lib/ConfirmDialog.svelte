<script>
  // In-app confirmation dialog — one at a time, driven by confirm.svelte.js.
  // Escape or the cancel button cancels; cancel takes initial focus because
  // every confirmation in the app is destructive-adjacent. There is no
  // backdrop-click cancel on purpose: these are destructive choices and an
  // accidental click must not dismiss them.
  import { confirmState, answerConfirm } from './confirm.svelte.js'
  import { t as tr } from '../i18n/index.svelte.js'
  let cancelBtn = $state(null)
  $effect(() => {
    if (!confirmState.open) return
    cancelBtn?.focus()
    // Capture phase so a visible dialog always intercepts Escape before the
    // shell's own navigation handlers, whichever element holds focus.
    const onKey = event => {
      if (event.key !== 'Escape') return
      event.stopPropagation()
      answerConfirm(false)
    }
    window.addEventListener('keydown', onKey, true)
    return () => window.removeEventListener('keydown', onKey, true)
  })
</script>

{#if confirmState.open}
  <div class="confirm-overlay">
    <div class="confirm-dialog" role="alertdialog" aria-modal="true" aria-label={tr('confirm.title')} tabindex="-1">
      <p class="confirm-message">{confirmState.message}</p>
      <div class="confirm-actions">
        <button bind:this={cancelBtn} onclick={() => answerConfirm(false)}>{tr('confirm.cancel')}</button>
        <button class="confirm-go" onclick={() => answerConfirm(true)}>{tr('confirm.confirm')}</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .confirm-overlay {
    position: fixed;
    inset: 0;
    z-index: 1000;
    background: rgb(0 0 0 / .28);
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .confirm-dialog {
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: var(--radius-card);
    box-shadow: 0 8px 32px rgb(0 0 0 / .22);
    padding: 18px 20px 14px;
    width: min(420px, calc(100vw - 48px));
  }
  .confirm-message {
    margin: 0 0 16px;
    line-height: 1.45;
  }
  .confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  .confirm-actions button {
    padding: 6px 14px;
    border-radius: 6px;
    border: 1px solid var(--line);
    background: var(--panel);
    color: inherit;
    cursor: pointer;
  }
  .confirm-actions .confirm-go {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-ink);
  }
</style>
