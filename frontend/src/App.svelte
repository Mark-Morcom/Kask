<script>
  // Experience dispatcher — owns the active experience, its presentation
  // payload (revision-checked, coalesced saves) and safe switching:
  // drain pending ops → save source payload → activate target → restore.
  import { onMount } from 'svelte'
  import { TaskService } from './lib/api.js'
  import { awaitServiceIdle } from './lib/service-lifecycle.js'
  import { parseExperiencePayload, serializeExperience } from './lib/experience-state.js'
  import { t as tr } from './i18n/index.svelte.js'
  import Studio from './shells/Studio.svelte'
  import Guided from './shells/Guided.svelte'
  import ConfirmDialog from './lib/ConfirmDialog.svelte'

  const SHELLS = { studio: Studio, guided: Guided, focus: Studio } // focus → Studio until 0.22
  let experience = $state(null)
  let expState = $state({})
  let expRevision = $state(0)
  let expBusy = $state(false)
  let expError = $state('')
  let saveQueue = Promise.resolve()
  let saveQueued = false
  let latestSave = null
  let saveBlocked = false
  let switching = false

  function queueSave() {
    if (!experience || saveBlocked || switching) return
    latestSave = { id: experience, payload: serializeExperience(experience, expState) }
    if (saveQueued) return
    saveQueued = true
    saveQueue = saveQueue.then(async () => {
      saveQueued = false
      const request = latestSave
      if (saveBlocked || switching || request.id !== experience) return
      try { expRevision = await TaskService.SaveExperienceState(request.id, request.payload, expRevision) }
      catch { saveBlocked = true; expError = tr('exp.saveError') }
    })
  }
  function onExperienceState(patch) {
    expState = { ...expState, ...patch }
    queueSave()
  }

  // Revision-checked save that tolerates concurrent writers: on a stale
  // revision it re-reads the current revision once and retries.
  async function persistExperience(id, state) {
    try {
      return await TaskService.SaveExperienceState(id, serializeExperience(id, state), expRevision)
    } catch {
      const record = await TaskService.ExperienceState(id)
      return await TaskService.SaveExperienceState(id, serializeExperience(id, state), record.revision)
    }
  }

  async function mountExperience(id) {
    let state = {}
    let revision = 0
    try {
      const record = await TaskService.ExperienceState(id)
      revision = record.revision
      state = parseExperiencePayload(id, record.payload)
    } catch { state = parseExperiencePayload(id, '') } // missing/malformed → defaults; save recovers
    expRevision = revision
    expState = state
    saveBlocked = false
    experience = id
    globalThis.__tcExperience = id
  }

  async function switchExperience(id) {
    if (!id || id === experience || expBusy || !SHELLS[id]) return
    expBusy = true
    expError = ''
    switching = true
    const previous = { id: experience, state: expState }
    try {
      await awaitServiceIdle()
      await globalThis.__tcFlushSession?.() // flush the leaving shell's pending session writes
      await saveQueue // drain pending writes so the final save is current
      expRevision = await persistExperience(previous.id, previous.state)
      await TaskService.SetActiveExperience(id)
      try { await mountExperience(id) }
      catch (e) {
        // Restore the source shell rather than leave the app unmounted.
        try { await TaskService.SetActiveExperience(previous.id) } catch { /* stay on previous in-memory */ }
        experience = previous.id
        expState = previous.state
        throw e
      }
    } catch { expError = tr('exp.switchError') }
    finally { expBusy = false; switching = false }
  }

  onMount(async () => {
    let id = 'studio'
    try { id = await TaskService.ActiveExperience() } catch { /* offline-safe default */ }
    // 'focus' has no shell of its own — it always rendered Studio. Treat the
    // stored value as what it already was rather than pretend otherwise.
    if (id === 'focus') id = 'studio'
    await mountExperience(SHELLS[id] ? id : 'studio')
  })
</script>

{#if experience}
  {@const Shell = SHELLS[experience]}
  {#key experience}
    <Shell {experience} savedExperience={expState} {onExperienceState}
      onSwitchExperience={switchExperience} experienceBusy={expBusy} />
  {/key}
{/if}
{#if expError}
  <div class="exp-error" role="status">{expError}</div>
{/if}
<ConfirmDialog />

<style>
  .exp-error {
    position: fixed; bottom: 14px; right: 14px; z-index: 60;
    border: 1px solid var(--line); border-radius: 8px; background: var(--card);
    padding: 8px 14px; font-size: 13px; box-shadow: 0 4px 16px rgba(0,0,0,.25);
  }
</style>
