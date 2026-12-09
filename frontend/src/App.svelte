<script>
  // Experience dispatcher — mounts the shell for the active experience.
  // Studio is the only shipped shell (0.20); Focus/Guided land in 0.21/0.22
  // and fall back to Studio until then.
  import { onMount } from 'svelte'
  import { TaskService } from './lib/api.js'
  import Studio from './shells/Studio.svelte'

  const SHELLS = { studio: Studio, focus: Studio, guided: Studio }
  let Shell = $state(null)

  onMount(async () => {
    let id = 'studio'
    try { id = await TaskService.ActiveExperience() } catch { /* offline-safe default */ }
    globalThis.__tcExperience = SHELLS[id] ? id : 'studio'
    Shell = SHELLS[id] ?? Studio
  })
</script>

{#if Shell}
  <Shell />
{/if}
