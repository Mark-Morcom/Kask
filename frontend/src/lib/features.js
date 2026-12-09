// Central feature registry — one kind → one component contract.
// Experience shells read this to decide what to surface; no per-shell
// component forks. Capability flags: shelfable (Focus shelf),
// explorable (Focus Explore catalogue), dashboardable (Guided component).
export const FEATURES = {
  home:      { kind: 'home',      title: 'nav.home',      icon: 'M3 11 12 3l9 8M5 10v11h5v-7h4v7h5V10',    shelfable: true,  explorable: true,  dashboardable: false, needsListID: false },
  dashboard: { kind: 'dashboard', title: 'nav.lists',     icon: 'M4 4h16v4H4zM4 12h16v4H4zM4 20h10',       shelfable: true,  explorable: true,  dashboardable: false, needsListID: false },
  list:      { kind: 'list',      title: 'nav.lists',     icon: 'M4 6h16M4 12h16M4 18h10',                 shelfable: false, explorable: false, dashboardable: false, needsListID: true },
  all:       { kind: 'all',       title: 'nav.all',       icon: 'M4 5l2 2 4-4M4 13l2 2 4-4M4 21h16',       shelfable: true,  explorable: true,  dashboardable: true,  needsListID: false },
  today:     { kind: 'today',     title: 'nav.today',     icon: 'M4 5h16v16H4zM4 10h16M8 2v6m8-6v6',       shelfable: true,  explorable: true,  dashboardable: true,  needsListID: false },
  completed: { kind: 'completed', title: 'nav.completed', icon: 'M4 4h16v6H4zM6 10v10h12V10M10 14h4',      shelfable: true,  explorable: true,  dashboardable: false, needsListID: false },
  search:    { kind: 'search',    title: 'nav.search',    icon: 'M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM21 21l-5-5', shelfable: true, explorable: true, dashboardable: false, needsListID: false },
  board:     { kind: 'board',     title: 'nav.board',     icon: 'M3 3h5v18H3zm7 0h5v13h-5zm7 0h4v8h-4z',   shelfable: true,  explorable: true,  dashboardable: true,  needsListID: false },
  calendar:  { kind: 'calendar',  title: 'nav.calendar',  icon: 'M4 5h16v16H4zM4 10h16M8 2v6m8-6v6',       shelfable: true,  explorable: true,  dashboardable: true,  needsListID: false },
  gantt:     { kind: 'gantt',     title: 'nav.gantt',     icon: 'M3 3v18h18M6 6h8v3H6zm4 6h10v3H10z',      shelfable: true,  explorable: true,  dashboardable: true,  needsListID: false },
  focus:     { kind: 'focus',     title: 'nav.focus',     icon: 'M12 4a8 8 0 1 0 0 16 8 8 0 0 0 0-16zM12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z', shelfable: true, explorable: true, dashboardable: false, needsListID: false },
  settings:  { kind: 'settings',  title: 'nav.settings',  icon: 'M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM4 12h2m12 0h2M12 4v2m0 12v2M6 6l1.5 1.5m9 9L18 18m0-12-1.5 1.5m-9 9L6 18', shelfable: true, explorable: true, dashboardable: false, needsListID: false },
}

export function getFeature(kind) {
  return FEATURES[kind] ?? null
}

export function shelfFeatures() {
  return Object.values(FEATURES).filter(f => f.shelfable)
}

export function explorableFeatures() {
  return Object.values(FEATURES).filter(f => f.explorable)
}

export function dashboardComponents() {
  return Object.values(FEATURES).filter(f => f.dashboardable)
}
