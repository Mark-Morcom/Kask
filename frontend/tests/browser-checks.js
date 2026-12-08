const pause = () => new Promise(resolve => setTimeout(resolve, 20))
function savedEditor() {
  const state = JSON.parse(foundationMock.record.payload)
  return state.editors?.find(editor => editor.id === state.activeId) ?? state.editor
}
async function waitFor(check) {
  for (let i = 0; i < 200; i++) {
    const result = check()
    if (result) return result
    await pause()
  }
  throw new Error('Timed out waiting for application state')
}
function assert(value, message) { if (!value) throw new Error(message) }
function click(selector) {
  const node = document.querySelector(selector)
  assert(node, 'Missing control: ' + selector)
  node.click()
  return node
}
async function navigate(label, selector) {
  const activities = { calendar: 'calendar', timeline: 'timeline', board: 'boards', 'all tasks': 'tasks', home: 'home', settings: 'settings' }
  const button = document.querySelector(`.activity-bar [data-activity="${activities[label.toLowerCase()]}"]`)
    || [...document.querySelectorAll('.sidebar .nav-item')].find(b => b.textContent.trim().toLowerCase() === label.toLowerCase())
  assert(button, 'Missing navigation: ' + label)
  button.click()
  if (label.toLowerCase() === 'all tasks') {
    if (!document.querySelector('#context-sidebar')) click('#sidebar-toggle')
    const all = await waitFor(() => [...document.querySelectorAll('.sidebar .nav-item')].find(node => node.textContent.trim().toLowerCase() === 'all tasks'))
    all.click()
  }
  return waitFor(() => document.querySelector(selector))
}
async function saveDetail() {
  const field = await waitFor(() => document.querySelector('.panel .desc'))
  const before = foundationMock.calls.Lists
  field.value += 'saved '
  field.dispatchEvent(new Event('input', { bubbles: true }))
  await pause()
  field.dispatchEvent(new FocusEvent('blur'))
  await waitFor(() => foundationMock.calls.Lists > before)
  await pause()
}
function closeDetail() { click('.panel .close') }

export async function runChecks() {
  const results = []
  async function check(name, run) {
    try { await run(); results.push({ name, passed: true }) }
    catch (error) { results.push({ name, passed: false, error: error.message }); throw error }
  }
  try {
    await waitFor(() => document.querySelector('.home .task-link'))
    await check('Home sends task ID to detail panel', async () => {
      click('.home .task-link')
      await waitFor(() => document.querySelector('.panel .title-in'))
      assert(document.querySelector('.panel .title-in').value === foundationMock.tasks[0].title, 'Wrong task opened')
      closeDetail()
    })
    await check('Calendar preserves mode, date and component through save/refresh', async () => {
      const calendar = await navigate('Calendar', '.cal')
      document.querySelectorAll('.cal-modes button')[1].click()
      await pause()
      document.querySelectorAll('.cal-nav button')[2].click()
      await pause()
      const heading = document.querySelector('.cal h1').textContent
      click('.cal .ev')
      await saveDetail()
      assert(document.querySelector('.cal') === calendar, 'Calendar was remounted')
      assert(document.querySelector('.cal-modes .sel').textContent === 'Week', 'Calendar mode reset')
      assert(document.querySelector('.cal h1').textContent === heading, 'Calendar date reset')
      closeDetail()
    })
    await check('Timeline preserves Activity mode, scale and collapsed rows through refresh', async () => {
      const timeline = await navigate('Timeline', '.gantt')
      document.querySelectorAll('.scales button')[1].click()
      await waitFor(() => document.querySelector('.seg-todo'))
      document.querySelectorAll('.scales button')[3].click()
      click('.gantt button.tw')
      click('.gantt .rname')
      await saveDetail()
      assert(document.querySelector('.gantt') === timeline, 'Timeline was remounted')
      assert(document.querySelectorAll('.scales button')[1].classList.contains('sel'), 'Activity mode reset')
      assert(document.querySelectorAll('.scales button')[3].classList.contains('sel'), 'Timeline scale reset')
      assert(document.querySelector('.gantt button.tw').getAttribute('aria-expanded') === 'false', 'Collapsed rows reset')
      closeDetail()
    })
    await check('Board preserves column-editing context through refresh', async () => {
      const board = await navigate('Board', '.board-wrap')
      await waitFor(() => document.querySelector('.card-title'))
      click('.board-top .mini')
      click('.card-title')
      await saveDetail()
      assert(document.querySelector('.board-wrap') === board, 'Board was remounted')
      assert(document.querySelector('.col-name'), 'Column editor reset')
      closeDetail()
    })
    await check('Task list preserves expanded children through refresh', async () => {
      await navigate('All tasks', '.tasklist')
      await waitFor(() => document.querySelector('.tasklist .exp'))
      const list = document.querySelector('.tasklist')
      click('.tasklist .exp')
      await waitFor(() => document.querySelectorAll('.tasklist .title').length === 2)
      click('.tasklist .title')
      await saveDetail()
      assert(document.querySelector('.tasklist') === list, 'Task list was remounted')
      assert(document.querySelectorAll('.tasklist .title').length === 2, 'Expanded children disappeared')
      closeDetail()
    })
    await check('Search sends task ID to detail panel', async () => {
      window.dispatchEvent(new KeyboardEvent('keydown', { key: '/' }))
      const field = await waitFor(() => document.querySelector('input.search'))
      field.value = 'Foundation'
      field.dispatchEvent(new Event('input', { bubbles: true }))
      await waitFor(() => document.querySelector('.hit'))
      click('.hit')
      await waitFor(() => document.querySelector('.panel .title-in'))
      closeDetail()
    })
    await check('Sidebar hides without unmounting the editor and returns keyboard focus', async () => {
      const calendar = await navigate('Calendar', '.cal')
      const close = await waitFor(() => document.querySelector('#context-sidebar .sidebar-heading button'))
      close.focus()
      close.click()
      await pause()
      assert(!document.querySelector('#context-sidebar'), 'Sidebar remained visible')
      assert(document.querySelector('.cal') === calendar, 'Hiding sidebar remounted editor')
      assert(document.activeElement.id === 'sidebar-toggle', 'Focus was lost when sidebar closed')
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b', ctrlKey: true }))
      await waitFor(() => document.querySelector('#context-sidebar'))
      assert(document.querySelector('.cal') === calendar, 'Showing sidebar remounted editor')
    })
    await check('Activity rail remains usable with sidebar hidden', async () => {
      click('#sidebar-toggle')
      await pause()
      click('[data-activity="activity"]')
      await waitFor(() => document.querySelector('.seg-todo'))
      assert(!document.querySelector('#context-sidebar'), 'Navigation forced sidebar open')
      assert(document.querySelector('[data-activity="activity"]').getAttribute('aria-current') === 'page', 'Activity selection is wrong')
      assert(document.querySelector('#main-editor').dataset.editorGroup === 'main', 'Editor group boundary missing')
      click('#sidebar-toggle')
      await waitFor(() => document.querySelector('#context-sidebar'))
    })
    await check('Sidebar keyboard resizing is bounded and persisted', async () => {
      const handle = document.querySelector('.resize-handle')
      handle.dispatchEvent(new KeyboardEvent('keydown', { key: 'End', bubbles: true }))
      await waitFor(() => handle.getAttribute('aria-valuenow') === '360')
      handle.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }))
      await pause()
      assert(handle.getAttribute('aria-valuenow') === '360', 'Sidebar exceeded maximum width')
      handle.dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true }))
      await waitFor(() => handle.getAttribute('aria-valuenow') === '200')
      await waitFor(() => JSON.parse(foundationMock.record.payload).sidebar.width === 200)
    })
    await check('Session write failure offers layout-only recovery', async () => {
      foundationMock.flags.failNextSave = true
      click('#sidebar-toggle')
      await waitFor(() => document.querySelector('.session-error'))
      assert(foundationMock.tasks.length === 2, 'Task data changed after layout failure')
      click('.session-error [data-reset-layout]')
      await waitFor(() => !document.querySelector('.session-error') && document.querySelector('.home'))
      await waitFor(() => savedEditor().kind === 'home')
    })
    await check('Two Calendars keep independent dates and modes; navigation reuses the recent instance', async () => {
      await navigate('Calendar', '.cal')
      document.querySelectorAll('.cal-modes button')[1].click()
      document.querySelectorAll('.cal-nav button')[2].click()
      await pause()
      const first = document.querySelector('.tab[aria-selected="true"]').id
      const firstHeading = document.querySelector('.cal h1').textContent
      click('.tab-tool')
      await waitFor(() => document.querySelector('.tab[aria-selected="true"]').id !== first)
      document.querySelectorAll('.cal-modes button')[2].click()
      document.querySelectorAll('.cal-nav button')[0].click()
      await pause()
      const second = document.querySelector('.tab[aria-selected="true"]').id
      const secondHeading = document.querySelector('.cal h1').textContent
      await navigate('Home', '.home')
      await navigate('Calendar', '.cal')
      assert(document.querySelector('.tab[aria-selected="true"]').id === second, 'Navigation did not reuse recent Calendar')
      document.getElementById(first).click()
      await waitFor(() => document.getElementById(first).getAttribute('aria-selected') === 'true')
      assert(document.querySelector('.cal-modes .sel').textContent === 'Week', 'First Calendar lost mode')
      assert(document.querySelector('.cal h1').textContent === firstHeading, 'First Calendar lost date')
      document.getElementById(second).click()
      await waitFor(() => document.getElementById(second).getAttribute('aria-selected') === 'true')
      assert(document.querySelector('.cal h1').textContent === secondHeading, 'Second Calendar lost date')
      assert(document.querySelectorAll('.cal').length === 1, 'Inactive Calendar is mounted')
    })
    await check('Two Boards retain independent editing state and unfinished column input', async () => {
      await navigate('Board', '.board-wrap')
      click('.board-top .mini')
      const field = await waitFor(() => document.querySelector('.add-col input'))
      field.value = 'Unfinished column'
      field.dispatchEvent(new Event('input', { bubbles: true }))
      await pause()
      const first = document.querySelector('.tab[aria-selected="true"]').id
      click('.tab-tool')
      await waitFor(() => document.querySelector('.tab[aria-selected="true"]').id !== first)
      assert(document.querySelector('.add-col input').value === '', 'Duplicate copied a pending submission')
      click('.board-top .mini')
      await pause()
      assert(!document.querySelector('.col-name'), 'Second Board did not exit editing')
      document.getElementById(first).click()
      await waitFor(() => document.getElementById(first).getAttribute('aria-selected') === 'true' && document.querySelector('.add-col input'))
      assert(document.querySelector('.add-col input').value === 'Unfinished column', 'First Board lost unfinished input')
      assert(document.querySelectorAll('.board-wrap').length === 1, 'Inactive Board is mounted')
    })
    await check('Task hierarchy and quick-add drafts survive tab switching and close/reopen', async () => {
      await navigate('All tasks', '.tasklist')
      click('.tasklist .exp')
      await waitFor(() => document.querySelectorAll('.tasklist .title').length === 2)
      const root = document.querySelector('.tasklist')
      root.querySelector(':scope > .add-btn').click()
      const field = await waitFor(() => root.querySelector(':scope > input.add-input'))
      field.value = 'Unfinished task'
      field.dispatchEvent(new Event('input', { bubbles: true }))
      await pause()
      const id = document.querySelector('.tab[aria-selected="true"]').id
      await navigate('Home', '.home')
      assert(!foundationMock.calls.CreateTask, 'Blur implicitly submitted a draft')
      document.getElementById(id).click()
      await waitFor(() => document.getElementById(id).getAttribute('aria-selected') === 'true' && document.querySelector('.tasklist input.add-input'))
      assert(document.querySelector('.tasklist input.add-input').value === 'Unfinished task', 'Task draft was lost')
      const count = document.querySelectorAll('.tab').length
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'w', ctrlKey: true }))
      await waitFor(() => document.querySelectorAll('.tab').length === count - 1)
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'T', ctrlKey: true, shiftKey: true }))
      await waitFor(() => document.getElementById(id)?.getAttribute('aria-selected') === 'true' && document.querySelector('.tasklist input.add-input'))
      assert(document.querySelector('.tasklist input.add-input').value === 'Unfinished task', 'Reopen lost task draft')
      await waitFor(() => document.querySelectorAll('.tasklist .title').length === 2)
    })
    await check('Tab reordering works without dragging', async () => {
      const tab = document.querySelector('.tab[aria-selected="true"]')
      const before = [...document.querySelectorAll('.tab')].map(node => node.id)
      const index = before.indexOf(tab.id)
      const direction = index > 0 ? -1 : 1
      tab.dispatchEvent(new KeyboardEvent('keydown', { key: direction < 0 ? 'ArrowLeft' : 'ArrowRight', altKey: true, bubbles: true }))
      await pause()
      const after = [...document.querySelectorAll('.tab')].map(node => node.id)
      assert(after[index + direction] === tab.id, 'Keyboard reorder failed')
      assert(document.querySelector('.tab[aria-selected="true"]').id === tab.id, 'Reorder changed active editor')
    })
    await check('Failed inspector saves block tab switching and retain a recoverable draft', async () => {
      click('.tasklist .title')
      const field = await waitFor(() => document.querySelector('.panel .desc'))
      foundationMock.flags.failUpdate = true
      field.value = 'Keep this failed save'
      field.dispatchEvent(new Event('input', { bubbles: true }))
      field.dispatchEvent(new FocusEvent('blur'))
      await waitFor(() => document.querySelector('.panel')?.textContent.includes('Simulated save failure'))
      const id = document.querySelector('.tab[aria-selected="true"]').id
      click('[data-activity="home"]')
      await pause()
      assert(document.querySelector('.tab[aria-selected="true"]').id === id, 'Failed save allowed tab switch')
      assert(document.querySelector('.panel .desc').value === 'Keep this failed save', 'Failed input was discarded')
      await waitFor(() => savedEditor().context.inspector?.description === 'Keep this failed save')
      foundationMock.flags.failUpdate = false
      await navigate('Home', '.home')
      assert(foundationMock.tasks[0].description === 'Keep this failed save', 'Retried save did not complete')
    })
    await check('Navigation waits for capture completion and does not restore a submitted draft', async () => {
      const before = foundationMock.tasks.length
      const beforeCalls = foundationMock.calls.QuickCapture || 0
      const field = document.querySelector('.capture-in')
      field.value = 'One pending capture'
      field.dispatchEvent(new Event('input', { bubbles: true }))
      foundationMock.flags.holdCapture = true
      click('.capture button')
      await waitFor(() => foundationMock.flags.releaseCapture)
      click('.capture button')
      field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
      click('[data-activity="calendar"]')
      await pause()
      assert(document.querySelector('.home'), 'Editor unmounted while capture was pending')
      foundationMock.flags.releaseCapture()
      await waitFor(() => document.querySelector('.cal'))
      await navigate('Home', '.home')
      assert(document.querySelector('.capture-in').value === '', 'Submitted input reappeared as a draft')
      assert(foundationMock.tasks.length === before + 1, 'Capture did not create exactly one task')
      assert(foundationMock.calls.QuickCapture === beforeCalls + 1, 'Repeated submission was not guarded')
    })
    await check('Layout save can be retried without resetting tabs or unfinished input', async () => {
      const count = document.querySelectorAll('.tab').length
      foundationMock.flags.failNextSave = true
      click('#sidebar-toggle')
      await waitFor(() => document.querySelector('.session-error'))
      click('[data-retry-session]')
      await waitFor(() => !document.querySelector('.session-error') && JSON.parse(foundationMock.record.payload).sidebar.visible === false)
      assert(document.querySelectorAll('.tab').length === count, 'Retry reset open tabs')
      assert(JSON.parse(foundationMock.record.payload).editors.some(editor => editor.context.board?.newCol === 'Unfinished column'), 'Retry discarded inactive draft')
      click('#sidebar-toggle')
      await waitFor(() => document.querySelector('#context-sidebar'))
    })
    await check('A fresh app restores active editor and hidden sidebar', async () => {
      await navigate('Calendar', '.cal')
      click('#sidebar-toggle')
      await waitFor(() => {
        const saved = JSON.parse(foundationMock.record.payload)
        return savedEditor().kind === 'calendar' && saved.sidebar.visible === false
      })
      const frame = document.createElement('iframe')
      frame.src = '/?restore-check=1'
      frame.style.width = '640px'
      frame.style.height = '480px'
      document.body.append(frame)
      try {
        await waitFor(() => frame.contentDocument?.querySelector('#main-editor[data-editor-kind="calendar"]'))
        assert(!frame.contentDocument.querySelector('#context-sidebar'), 'Restored sidebar visibility is wrong')
        const stored = JSON.parse(foundationMock.record.payload)
        assert(frame.contentDocument.querySelectorAll('.tab').length === stored.editors.length, 'Open tabs were not restored')
        assert(frame.contentDocument.querySelector('.tab[aria-selected="true"]').id === 'tab-' + stored.activeId, 'Active instance was not restored')
        assert(!frame.contentWindow.foundationMock.calls.Home && !frame.contentWindow.foundationMock.calls.Board, 'Inactive editors eagerly loaded data')
        const active = stored.editors.find(editor => editor.id === stored.activeId)
        assert(frame.contentDocument.querySelector('.cal-modes .sel').textContent.trim().toLowerCase() === active.context.calendar.mode, 'Restored Calendar mode is wrong')
        assert(stored.editors.filter(editor => editor.kind === 'calendar').length === 2, 'Independent Calendar descriptors were lost')
        assert(frame.contentDocument.documentElement.scrollWidth <= 640, 'Narrow restored shell overflows window')
      } finally { frame.remove() }
    })
    await check('Shell uses available width at 640, 1280 and 1920 pixels', async () => {
      for (const width of [640, 1280, 1920]) {
        const frame = document.createElement('iframe')
        frame.src = '/?restore-check=1'
        frame.style.width = width + 'px'
        frame.style.height = '720px'
        document.body.append(frame)
        try {
          const doc = await waitFor(() => frame.contentDocument?.querySelector('#main-editor') && frame.contentDocument)
          if (!doc.querySelector('#context-sidebar')) doc.querySelector('#sidebar-toggle').click()
          await waitFor(() => doc.querySelector('#context-sidebar'))
          assert(doc.documentElement.scrollWidth <= width, 'Shell overflows at ' + width)
          assert(doc.querySelector('#main-editor').clientWidth >= width - (width <= 900 ? 60 : 430), 'Editor is unnecessarily squeezed at ' + width)
        } finally { frame.remove() }
      }
    })
    await check('Closing the final tab persists an empty workspace and reopening never deletes tasks', async () => {
      const frame = document.createElement('iframe')
      frame.src = '/?restore-check=1'
      document.body.append(frame)
      try {
        await waitFor(() => frame.contentDocument?.querySelector('.tab[aria-selected="true"]'))
        const count = frame.contentWindow.foundationMock.tasks.length
        for (let guard = 0; guard < 64 && frame.contentDocument.querySelector('.tab'); guard++) {
          const before = frame.contentDocument.querySelectorAll('.tab').length
          frame.contentWindow.dispatchEvent(new frame.contentWindow.KeyboardEvent('keydown', { key: 'w', ctrlKey: true }))
          await waitFor(() => frame.contentDocument.querySelectorAll('.tab').length === before - 1)
        }
        await waitFor(() => JSON.parse(frame.contentWindow.foundationMock.record.payload).editors.length === 0)
        assert(frame.contentWindow.foundationMock.tasks.length === count, 'Closing tabs changed task records')
        frame.src = '/?restore-check=1&empty=1'
        await waitFor(() => frame.contentDocument?.querySelector('.empty-workspace')?.textContent.includes('No views open'))
        assert(!frame.contentDocument.querySelector('.tab') && !frame.contentDocument.querySelector('.home'), 'Restart forcibly reopened Home')
        frame.contentDocument.querySelectorAll('.tab-tool')[1].click()
        await waitFor(() => frame.contentDocument.querySelector('.tab[aria-selected="true"]'))
      } finally { frame.remove() }
    })
    await check('Board instances restore independent nested scroll positions', async () => {
      const frame = document.createElement('iframe')
      frame.src = '/?restore-check=1&scroll=1'
      frame.style.width = '640px'
      frame.style.height = '480px'
      document.body.append(frame)
      try {
        await waitFor(() => frame.contentDocument?.querySelector('.home'))
        const doc = frame.contentDocument
        doc.querySelector('[data-activity="boards"]').click()
        await waitFor(() => doc.querySelector('.board .col'))
        await pause()
        const first = doc.querySelector('.tab[aria-selected="true"]').id
        doc.querySelector('.board').scrollLeft = 60
        await waitFor(() => Object.values(JSON.parse(frame.contentWindow.foundationMock.record.payload).editors.find(editor => 'tab-' + editor.id === first).context.scrollPositions ?? {}).some(offset => offset[1] === 60))
        doc.querySelector('.tab-tool').click()
        await waitFor(() => doc.querySelector('.tab[aria-selected="true"]').id !== first && doc.querySelector('.board')?.scrollLeft === 60)
        doc.querySelector('.board').scrollLeft = 0
        await pause()
        doc.getElementById(first).click()
        await waitFor(() => doc.getElementById(first).getAttribute('aria-selected') === 'true' && doc.querySelector('.board')?.scrollLeft === 60)
      } finally { frame.remove() }
    })
  } catch (error) {
    console.error(error)
  }
  const status = document.createElement('pre')
  status.id = 'foundation-test-results'
  status.textContent = JSON.stringify(results, null, 2)
  document.body.append(status)
  return results
}
