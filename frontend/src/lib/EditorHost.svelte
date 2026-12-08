<script>
  import Home from './Home.svelte'
  import Board from './Board.svelte'
  import Calendar from './Calendar.svelte'
  import Gantt from './Gantt.svelte'
  import TaskList from './TaskList.svelte'
  import { t } from '../i18n/index.svelte.js'
  let {
    kind, revision, selectedList, boardScope, capacity, timelineMode = $bindable('planned'),
    onOpen, onChanged, onEnterFocus, onBoard, onBack, offerUndo, children,
  } = $props()
</script>

<main id="main-editor" data-editor-kind={kind} data-editor-group="main" tabindex="-1" aria-label={t('shell.editor')}>
  {#if kind === 'home'}
    <Home {revision} onOpenDetail={onOpen} {onEnterFocus} {onChanged} {offerUndo} />
  {:else if kind === 'board'}
    {#key `${boardScope?.listID ?? 0}:${boardScope?.parentID ?? 0}`}
      <Board {revision} listID={boardScope?.listID ?? 0} parentID={boardScope?.parentID ?? 0}
        title={boardScope?.title ?? t('nav.board')} {capacity} {onOpen} {onChanged} {onBack} {onBoard} {offerUndo} />
    {/key}
  {:else if kind === 'calendar'}
    <Calendar {revision} {onOpen} {onChanged} />
  {:else if kind === 'gantt'}
    <Gantt {revision} bind:mode={timelineMode} {onOpen} {onChanged} />
  {:else if kind === 'list' && selectedList}
    <div class="list-head">
      <h1>{selectedList.name}</h1>
      <button onclick={() => onBoard(null, selectedList.name, selectedList.id)}>{t('nav.board')}</button>
    </div>
    {#if selectedList.description}<p class="listdesc">{selectedList.description}</p>{/if}
    {#key selectedList.id}
      <TaskList {revision} listID={selectedList.id} onOpenDetail={onOpen} {onChanged} {offerUndo} />
    {/key}
  {:else}
    {@render children?.()}
  {/if}
</main>

<style>
  main { flex: 1; overflow: auto; padding: 18px 22px; min-width: 0; min-height: 0; }
  .list-head { display: flex; align-items: center; gap: 10px; }
  h1 { font-size: 17px; margin: 0 0 12px; }
  .list-head button { border: 1px solid var(--line); background: var(--card); border-radius: 6px; padding: 5px 12px; font-size: 12px; cursor: pointer; color: var(--mute); }
  .list-head button:hover { border-color: var(--accent); color: var(--accent); }
  .listdesc { color: var(--mute); font-size: 12.5px; margin: -8px 0 10px; }
  @media (max-width: 760px) { main { padding: 14px 12px; } }
</style>
