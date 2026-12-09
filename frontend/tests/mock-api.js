import { trackService } from '../src/lib/service-lifecycle.js'

const day = new Date().toISOString().slice(0, 10)
const now = Math.floor(Date.now() / 1000)
const tasks = [
  { id: 1, listId: 1, parentId: null, title: 'Foundation project', description: '', dueDate: day, startDate: day, finishDate: day, priority: 1, milestoneId: 1, childCount: 1, completedChildCount: 0, childTitles: ['Foundation child'], createdAt: now - 86400 },
  { id: 2, listId: 1, parentId: 1, title: 'Foundation child', description: '', dueDate: day, priority: 1, milestoneId: 1, childCount: 0, completedChildCount: 0, createdAt: now - 86400 },
]
const lists = [{ id: 1, name: 'Foundation list', description: '', outstanding: 2 }]
const milestones = [{ id: 1, name: 'To Do', sortOrder: 0 }, { id: 2, name: 'In Progress', sortOrder: 1, isWip: true }, { id: 3, name: 'Done', sortOrder: 2, isDone: true }]
const copy = value => structuredClone(value)
const calls = {}
const settings = { capacity: 'normal', language: 'en', last_view: 'home' }
const sessionKey = 'thoughtcompass-foundation-session'
const environmentsKey = sessionKey + '-environments'
if (!new URLSearchParams(location.search).has('restore-check')) {
  sessionStorage.removeItem(sessionKey)
  sessionStorage.removeItem(environmentsKey)
}
const readRecord = () => JSON.parse(sessionStorage.getItem(sessionKey) || '{"payload":"","revision":0}')
const readEnvironments = () => JSON.parse(sessionStorage.getItem(environmentsKey) || '{"active":"everything","environments":[{"id":"everything","name":"Everything"}],"records":{},"history":{}}')
const writeEnvironments = state => sessionStorage.setItem(environmentsKey, JSON.stringify(state))
const environmentRecord = id => {
  const state = readEnvironments()
  if (!state.environments.some(env => env.id === id)) throw new Error('Unknown environment')
  return id === 'everything' ? readRecord() : state.records[id]
}
const flags = {}
const api = {
  WorkspaceSession: () => environmentRecord('everything'),
  SaveWorkspaceSession: (payload, revision) => api.SaveEnvironmentSession('everything', payload, revision),
  Environments: () => readEnvironments().environments.map(env => ({ ...env, revision: environmentRecord(env.id).revision })),
  ActiveEnvironment: () => readEnvironments().active,
  EnvironmentSession: id => copy(environmentRecord(id)),
  CreateEnvironment: name => {
    const state = readEnvironments()
    name = name.trim()
    if (!name || state.environments.some(env => env.name.toLowerCase() === name.toLowerCase())) throw new Error('Invalid or duplicate environment name')
    const env = { id: 'env-' + crypto.randomUUID(), name, revision: 0 }
    state.environments.push(env)
    state.records[env.id] = { payload: '', revision: 0 }
    writeEnvironments(state)
    return copy(env)
  },
  CreateEnvironmentFromSession: (name, payload) => {
    JSON.parse(payload)
    const env = api.CreateEnvironment(name)
    const state = readEnvironments()
    state.records[env.id] = { payload, revision: 1 }
    writeEnvironments(state)
    return { ...env, revision: 1 }
  },
  RenameEnvironment: (id, previousName, name) => {
    const state = readEnvironments()
    const env = state.environments.find(env => env.id === id && env.name === previousName)
    if (!env || id === 'everything') throw new Error('Invalid environment rename')
    env.name = name.trim()
    writeEnvironments(state)
  },
  ActivateEnvironment: (id, revision) => {
    if (flags.failActivation) throw new Error('Simulated environment activation failure')
    if (environmentRecord(id).revision !== revision) throw new Error('Stale environment activation')
    const state = readEnvironments()
    state.active = id
    writeEnvironments(state)
  },
  DeleteEnvironment: (id, revision) => {
    const state = readEnvironments()
    if (id === 'everything' || state.active === id || environmentRecord(id).revision !== revision) throw new Error('Invalid environment deletion')
    state.environments = state.environments.filter(env => env.id !== id)
    delete state.records[id]
    delete state.history[id]
    writeEnvironments(state)
  },
  SaveEnvironmentSession: async (id, payload, revision) => {
    if (flags.holdNextSave) {
      flags.holdNextSave = false
      await new Promise(resolve => { flags.releaseSave = resolve })
    }
    if (flags.failNextSave) { flags.failNextSave = false; throw new Error('Test write failure') }
    const current = environmentRecord(id)
    if (current.revision !== revision) throw new Error('Stale test session')
    const state = readEnvironments()
    if (current.payload && current.payload !== payload) {
      try {
        JSON.parse(current.payload)
        state.history[id] = [{ ...current, updatedAt: now }, ...(state.history[id] || [])].slice(0, 5)
      } catch {}
    }
    const record = { payload, revision: revision + 1 }
    if (id === 'everything') sessionStorage.setItem(sessionKey, JSON.stringify(record))
    else state.records[id] = record
    writeEnvironments(state)
    return revision + 1
  },
  EnvironmentHistory: id => copy(readEnvironments().history[id] || []),
  RestoreEnvironmentSession: (id, historyRevision, revision) => {
    const snapshot = readEnvironments().history[id]?.find(snapshot => snapshot.revision === historyRevision)
    if (!snapshot) throw new Error('Missing previous layout')
    return api.SaveEnvironmentSession(id, snapshot.payload, revision)
  },
  Lists: () => copy(lists),
  Settings: () => copy(settings),
  SetSetting: (key, value) => { settings[key] = value },
  Version: () => 'test',
  Home: () => copy({ lastOpened: tasks[0], focusTasks: [tasks[0]], dueToday: [tasks[0]], overdue: [], upcoming: [], capacity: 'normal', inboxId: 1 }),
  AllTasks: () => copy(tasks),
  TasksIn: (listID, parentID) => copy(tasks.filter(t => t.listId === listID && t.parentId === parentID)),
  Board: (listID, parentID) => copy(milestones.map(m => ({ ...m, tasks: tasks.filter(t => t.milestoneId === m.id && t.parentId === (parentID || null)) }))),
  Milestones: () => copy(milestones),
  WIPCount: () => 0,
  CalendarEntries: (from) => copy([{ ...tasks[0], startDate: null, finishDate: null, dueDate: from }]),
  Gantt: () => copy({ rows: tasks.map((task, i) => ({ task, depth: i, hasChildren: i === 0, effectiveStart: day, effectiveFinish: day, childCount: task.childCount, completedChildCount: 0 })), edges: [] }),
  Activity: () => copy(tasks.map((task, i) => ({ task, depth: i, hasChildren: i === 0, events: [{ kind: 'created', at: now - 86400 }] }))),
  Detail: id => {
    const task = tasks.find(t => t.id === id)
    if (!task) throw new Error('Unknown task ID: ' + id)
    return copy({ task, listName: lists[0].name, breadcrumb: [], children: tasks.filter(t => t.parentId === id), completed: [], dependsOn: [] })
  },
  UpdateTask: (id, title, description, dueDate, priority) => {
    if (flags.failUpdate) throw new Error('Simulated save failure')
    return Object.assign(tasks.find(t => t.id === id), { title, description, dueDate, priority })
  },
  CreateTask: (listId, parentId, title) => {
    const task = { ...tasks[0], id: Math.max(...tasks.map(t => t.id)) + 1, listId, parentId, title, description: '', childCount: 0, childTitles: [], dueDate: null }
    tasks.push(task)
    return copy(task)
  },
  QuickCapture: async (title) => {
    if (flags.failCapture) throw new Error('Simulated capture failure')
    if (flags.holdCapture) await new Promise(resolve => { flags.releaseCapture = () => { flags.holdCapture = false; resolve() } })
    return api.CreateTask(1, null, title)
  },
  RenameMilestone: (id, name) => { milestones.find(m => m.id === id).name = name },
  SetDates: (id, startDate, finishDate) => Object.assign(tasks.find(t => t.id === id), { startDate, finishDate }),
  TodayTasks: () => copy(tasks),
  OverdueTasks: () => [],
  Completed: () => [],
  Search: () => copy(tasks.map(task => ({ task, listName: lists[0].name, breadcrumb: [] }))),
  SetFocus: (id, isFocus) => { tasks.find(t => t.id === id).isFocus = isFocus },
}
export const TaskService = trackService(Object.fromEntries(Object.entries(api).map(([key, fn]) => [key, async (...args) => {
  calls[key] = (calls[key] || 0) + 1
  return fn(...args)
}])))
export const BackupService = { DatabasePath: async () => 'test.db' }
export const NotificationService = {}
export function SetThemeMode() {}
globalThis.foundationMock = { calls, tasks, flags,
  get record() { return environmentRecord(readEnvironments().active) },
  get environments() { return api.Environments() },
  get activeEnvironment() { return readEnvironments().active },
  environmentHistory: id => api.EnvironmentHistory(id),
  environmentRecord,
  corruptEnvironment(id) {
    const record = { ...environmentRecord(id), payload: '{invalid', revision: environmentRecord(id).revision + 1 }
    if (id === 'everything') sessionStorage.setItem(sessionKey, JSON.stringify(record))
    else { const state = readEnvironments(); state.records[id] = record; writeEnvironments(state) }
  },
}
