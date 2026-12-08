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
if (!new URLSearchParams(location.search).has('restore-check')) sessionStorage.removeItem(sessionKey)
const readRecord = () => JSON.parse(sessionStorage.getItem(sessionKey) || '{"payload":"","revision":0}')
const flags = {}
const api = {
  WorkspaceSession: () => readRecord(),
  SaveWorkspaceSession: (payload, revision) => {
    if (flags.failNextSave) { flags.failNextSave = false; throw new Error('Test write failure') }
    const current = readRecord()
    if (current.revision !== revision) throw new Error('Stale test session')
    sessionStorage.setItem(sessionKey, JSON.stringify({ payload, revision: revision + 1 }))
    return revision + 1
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
globalThis.foundationMock = { calls, tasks, flags, get record() { return readRecord() } }
