<script>
  // Small, consistent experience selector — identifies the current experience
  // and switches deliberately (a select requires an explicit change, no
  // accidental activation). Guided/Workshop exist today; Focus joins them when its interface is implemented.
  import { EXPERIENCES } from './experience-state.js'
  import { t as tr } from '../i18n/index.svelte.js'

  let { active = 'studio', busy = false, onSwitch = () => {} } = $props()
</script>

<label class="exp-switch" title={tr('exp.switch')}>
  <span class="exp-label">{tr('exp.label')}</span>
  <select value={active} disabled={busy} aria-label={tr('exp.switch')}
    onchange={(e) => onSwitch(e.target.value)}>
    {#each EXPERIENCES.filter(id => id !== 'focus') as id}
      <option value={id} selected={id === active}>{tr('exp.' + id)}</option>
    {/each}
  </select>
</label>

<style>
  .exp-switch { display: flex; align-items: center; gap: 6px; }
  .exp-label { font-size: 11.5px; color: var(--mute); }
  select {
    font: inherit; font-size: 12.5px; padding: 3px 8px; border: 1px solid var(--line);
    border-radius: 6px; background: var(--card); color: var(--ink); cursor: pointer;
  }
  select:disabled { opacity: .5; cursor: default; }
</style>
