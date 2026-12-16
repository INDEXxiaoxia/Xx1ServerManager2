<script setup>
import GroupedServerSelect from "@/components/GroupedServerSelect.vue"
import {ref, computed, watch, onMounted, onActivated, onDeactivated, onBeforeUnmount, nextTick} from 'vue'
import {useRoute} from 'vue-router'
import {ElMessage} from 'element-plus'
import {Terminal} from 'xterm'
import {FitAddon} from '@xterm/addon-fit'
import 'xterm/css/xterm.css'
import {api, events} from '@/api'
import {themeState, getTerminalTheme} from '@/theme'
import {ordered} from '@/utils/list-order'
import {groupIdOf, orderedGroups} from '@/utils/groups'
import DirectoryPicker from './DirectoryPicker.vue'
import QuickPanel from './QuickPanel.vue'
import GeminiTakeoverPill from '@/components/GeminiTakeoverPill.vue'
import GeminiTakeoverEffect from '@/components/GeminiTakeoverEffect.vue'
import {geminiMotionState} from '@/utils/gemini-motion'

// 组件名供 Layout 的 <keep-alive :include> 匹配：切到其他页面时本页不销毁，
// 终端会话/标签/输出/侧栏状态都继续保留，切回来即原样恢复。
defineOptions({name: 'TerminalPage'})

const route = useRoute()
const servers = ref([])
const groups = ref([])
const tabs = ref([])         // {key, serverId, serverName, title, termId, connected}
const activeKey = ref('')
const terms = new Map()      // key -> xterm instance
const fitAddons = new Map()  // key -> fit addon
const dialogVisible = ref(false)
const dialogMode = ref('single') // 'single' | 'group'
const selectedServer = ref(localStorage.getItem('xx1.terminal.server') || '')
const selectedGroup = ref('')
watch(selectedServer, id => localStorage.setItem('xx1.terminal.server', id || ''))
const terminalZoom = ref(100)
function zoomTerminal(delta) {
  terminalZoom.value = Math.max(50, Math.min(200, terminalZoom.value + delta))
  for (const term of terms.values()) term.options.fontSize = 13 * terminalZoom.value / 100
  nextTick(refitAll)
}

// 同步操作自定义网格（窗口数超过 4 个时显示行列输入栏，支持手动输入几行几列）
const syncMode = ref(false)
const syncRows = ref(2)
const syncCols = ref(3)
const syncRowsInput = ref('2')
const syncColsInput = ref('3')
const useCustomSyncGrid = computed(() => syncMode.value && tabs.value.length > 4)
const syncGridStyle = computed(() => (
  useCustomSyncGrid.value ? {'--sync-rows': syncRows.value, '--sync-cols': syncCols.value} : null
))
function clampGridDim(val, fallback) {
  const n = parseInt(String(val), 10)
  if (!Number.isFinite(n)) return fallback
  return Math.max(1, Math.min(8, n))
}
function onSyncRowsInput(e) {
  const raw = e.target.value
  syncRowsInput.value = raw
  const n = parseInt(raw, 10)
  if (Number.isFinite(n) && n >= 1 && n <= 8) {
    syncRows.value = n
    nextTick(refitAll)
  }
}
function onSyncColsInput(e) {
  const raw = e.target.value
  syncColsInput.value = raw
  const n = parseInt(raw, 10)
  if (Number.isFinite(n) && n >= 1 && n <= 8) {
    syncCols.value = n
    nextTick(refitAll)
  }
}
function normalizeSyncGrid() {
  syncRows.value = clampGridDim(syncRowsInput.value, syncRows.value)
  syncCols.value = clampGridDim(syncColsInput.value, syncCols.value)
  syncRowsInput.value = String(syncRows.value)
  syncColsInput.value = String(syncCols.value)
  nextTick(refitAll)
}
watch(() => [syncMode.value, tabs.value.length > 4], () => {
  if (syncMode.value) nextTick(refitAll)
})

const groupOptions = computed(() => {
  const svs = ordered(servers.value, 'servers')
  return ordered(orderedGroups(svs, groups.value), 'groups')
    .map(g => {
      const list = g.isUngrouped ? svs.filter(s => !groupIdOf(s)) : svs.filter(s => groupIdOf(s) === g.id)
      return {id: g.id, name: g.name, color: g.color || '', servers: list}
    })
    .filter(g => g.servers.length > 0)
})
const currentGroupOption = computed(() => groupOptions.value.find(g => g.id === selectedGroup.value) || null)
const draggedTab = ref('')
function reorderTab(target) {
  const from = tabs.value.findIndex(t => t.key === draggedTab.value)
  const to = tabs.value.findIndex(t => t.key === target)
  if (from >= 0 && to >= 0 && from !== to) {
    const [tab] = tabs.value.splice(from, 1)
    tabs.value.splice(to, 0, tab)
    nextTick(refitAll)
  }
  draggedTab.value = ''
}
const tabsRef = ref(null)

// 右侧面板：像编辑器的侧边栏一样，用「页签」表示当前展开哪一块。
// '' = 收起（只留一排竖着的展开按钮）| 'presets' = 预设操作 | 'ai' = AI 辅助
const SIDEBAR_TAB_KEY = 'xx1.terminal.sidebarTab'
const SIDEBAR_KEY = 'xx1.terminal.sidebar' // 旧键，仅用于迁移
function initialSidebarTab() {
  const saved = localStorage.getItem(SIDEBAR_TAB_KEY)
  if (saved === 'presets' || saved === 'ai' || saved === '') return saved
  // 没有新键时按旧键（'1' = 展开）迁移一次
  return localStorage.getItem(SIDEBAR_KEY) === '1' ? 'presets' : ''
}
const sidebarTab = ref(initialSidebarTab())
const sidebarOpen = computed(() => !!sidebarTab.value)
watch(sidebarTab, (v) => localStorage.setItem(SIDEBAR_TAB_KEY, v))

// ---- AI 接管状态 ----
// AI 面板把状态转交上来：full 表示"完全接管"。此时锁住终端（标签/键盘/粘贴），
// 但 paused + kind=input 时必须把键盘**交还**给用户——密码得他自己输。
// 所有提示都是覆盖层，不改变页面结构，也不会让终端重新排版。
const takeover = ref({
  active: false, full: false, paused: false, kind: '', locked: false,
  mode: '', sessionId: '', round: 0, maxRounds: 0, message: ''
})
const takeoverFull = computed(() => !!takeover.value.full)
// 「完全接管模式」一旦选中就先套上外框（ARMED）：让用户在还没派任务时就知道
// 这台终端处于"随时会被接管"的状态；真正开始执行时才升级成 ACTIVE 并加动效。
const tkArmed = computed(() => takeover.value.mode === 'takeover' && !takeoverFull.value)
const overlayVisible = computed(() => takeoverFull.value || tkArmed.value)
// 键盘/粘贴是否被接管收回（暂停等输入时会放行）
const inputLocked = computed(() => !!takeover.value.lockedKeys?.includes(activeKey.value))

// ---- 开大动画：中央打字机提示 ----
const CAST_DURATION = 3600
const CAST_MAIN = 'AI 接管已启动'
const CAST_SUB = 'CONTROL TRANSFERRED · 终端控制权已移交'
const castPlaying = ref(false)
const castMain = ref('')
const castSub = ref('')
let castTimers = []
function clearCastTimers() {
  castTimers.forEach(t => clearTimeout(t))
  castTimers = []
}
// 节奏（总长约 3.6s，比上一版慢）：闪光 → 冲击环 → 能量带 → 中央打字 → 停留 → 淡出
function playCast() {
  clearCastTimers()
  castPlaying.value = true
  castMain.value = ''
  castSub.value = ''
  const mainStart = 520
  const mainStep = 95
  ;[...CAST_MAIN].forEach((ch, i) => {
    castTimers.push(setTimeout(() => { castMain.value += ch }, mainStart + i * mainStep))
  })
  const subStart = mainStart + CAST_MAIN.length * mainStep + 220
  ;[...CAST_SUB].forEach((ch, i) => {
    castTimers.push(setTimeout(() => { castSub.value += ch }, subStart + i * 26))
  })
  castTimers.push(setTimeout(() => { castPlaying.value = false }, CAST_DURATION))
}

const sakura = computed(() => themeState.name === 'sakura')
const gemini = computed(() => themeState.name === 'gemini')
const mascotTheme = computed(() => sakura.value || gemini.value)
const GEMINI_INTRO_MS = 2600
const resultLabels = {done:'已完成', stopped:'已停止', error:'执行失败', maxrounds:'已达轮次上限'}
const starResult = ref('')
const starEntry = ref(false)
const geminiResult = ref('')
const geminiEntry = ref(false)
let lastStarSession = ''
const playedGeminiSessions = new Set()
let resultTimer, entryTimer, gmResultTimer, gmEntryTimer
function clearStars() {
  clearTimeout(resultTimer)
  clearTimeout(entryTimer)
  starEntry.value = false
  starResult.value = ''
}
function clearGeminiStars() {
  clearTimeout(gmResultTimer)
  clearTimeout(gmEntryTimer)
  geminiEntry.value = false
  geminiResult.value = ''
}
watch([activeKey, sakura], clearStars)
watch([activeKey, gemini], clearGeminiStars)
onBeforeUnmount(() => {
  clearStars()
  clearGeminiStars()
  geminiMotionState.takeoverActive = false
})

function onTakeoverUpdate(st) {
  const next = st || {
    active: false, full: false, paused: false, kind: '', locked: false,
    mode: '', sessionId: '', round: 0, maxRounds: 0, message: ''
  }
  const wasFull = takeoverFull.value
  const previous = takeover.value
  takeover.value = next
  if (sakura.value && next.full && next.sessionId && next.sessionId !== lastStarSession) {
    clearStars()
    lastStarSession = next.sessionId
    starEntry.value = true
    entryTimer = setTimeout(() => { starEntry.value = false }, CAST_DURATION)
  }
  if (sakura.value && wasFull && !next.full && previous.sessionId === next.sessionId && resultLabels[next.state]) {
    clearStars()
    lastStarSession = ''
    starResult.value = next.state
    resultTimer = setTimeout(() => { starResult.value = '' }, 1600)
  }
  const gmKey = next.sessionId ? `${activeKey.value}:${next.sessionId}` : ''
  if (gemini.value && next.full && !wasFull && (!gmKey || !playedGeminiSessions.has(gmKey))) {
    clearGeminiStars()
    if (gmKey) {
      playedGeminiSessions.add(gmKey)
      if (playedGeminiSessions.size > 32) playedGeminiSessions.clear()
    }
    const startIntro = () => {
      geminiEntry.value = true
      gmEntryTimer = setTimeout(() => { geminiEntry.value = false }, GEMINI_INTRO_MS)
    }
    if (syncMode.value) setTimeout(startIntro, 80)
    else startIntro()
  }
  if (gemini.value && wasFull && !next.full && resultLabels[next.state]) {
    clearGeminiStars()
    geminiResult.value = next.state
    gmResultTimer = setTimeout(() => { geminiResult.value = '' }, 1800)
  }
  if (next.full && !wasFull) {
    if (!mascotTheme.value) playCast()
    // 接管期间禁止多终端并行：同步模式会自动关掉
    if (syncMode.value) {
      syncMode.value = false
      ElMessage.warning('AI 接管期间已自动关闭「同步操作」（接管只对当前终端生效）')
    }
    ElMessage.info('AI 已接管当前终端：需要你输入密码时终端会自动解锁并提示')
  }
  if (!next.full && wasFull) {
    clearCastTimers()
    castPlaying.value = false
    if (!mascotTheme.value && !next.busyKeys?.length) ElMessage.success('AI 接管已结束，终端已恢复可操作')
  }
}

// 紧急释放：接管中连按 3 次 Esc 立即停止（防止界面卡住时点不到「停止」）
let escCount = 0
let escTimer = null
async function emergencyStop() {
  if (!takeover.value.sessionId) return
  try {
    await api.aiStopTakeover(takeover.value.sessionId)
    ElMessage.warning('已触发紧急停止（连按 3 次 Esc）')
  } catch (e) {
    ElMessage.error('停止失败：' + e)
  }
}
async function stopTakeover() {
  if (!takeover.value.sessionId) return
  try {
    await api.aiStopTakeover(takeover.value.sessionId)
  } catch (e) {
    ElMessage.error('停止失败：' + e)
  }
}
// 暂停时（等密码/等确认）：把键盘交还用户后，由用户点这个按钮告诉 AI 继续
async function continueTakeover() {
  if (!takeover.value.sessionId) return
  try {
    await api.aiTakeoverControl(takeover.value.sessionId, 'continue')
  } catch (e) {
    ElMessage.error('操作失败：' + e)
  }
}

function openSidebarTab(t) {
  sidebarTab.value = sidebarTab.value === t ? '' : t
}

const activeTab = computed(() => tabs.value.find(t => t.key === activeKey.value) || null)

// 页面根元素：用于判断本页当前是否真的在文档里（keep-alive 停用期间会整体移出文档）
const pageRoot = ref(null)

// 右键菜单
const menuVisible = ref(false)
const menuPos = ref({x: 0, y: 0})
const hasSelection = ref(false)
const menuEl = ref(null)
// 先渲染再量尺寸，量完才显示：否则菜单会先在光标处闪一下再跳回边界内
const menuReady = ref(false)

// 标签页右键菜单（关闭本窗口 / 关闭左侧 / 关闭右侧 / 关闭全部）
const tabMenuVisible = ref(false)
const tabMenuKey = ref('')
const tabMenuPos = ref({x: 0, y: 0})
const tabMenuEl = ref(null)
const tabMenuReady = ref(false)
const tabMenuIndex = computed(() => tabs.value.findIndex(t => t.key === tabMenuKey.value))
const tabMenuBusy = computed(() => !!takeover.value.busyKeys?.includes(tabMenuKey.value))

async function loadServers() {
  const [svs, gs] = await Promise.all([api.listServers(), api.listGroups()])
  servers.value = svs || []
  groups.value = gs || []
}

async function openRouteTerminal() {
  const sid = route.query.serverId
  if (!sid || !servers.value.some(s => s.id === sid)) { addTab(); return }
  const containerId = route.query.containerId
  const engine = route.query.engine
  if (containerId) {
    if (!/^[a-fA-F0-9]{12,64}$/.test(containerId) || !['docker','podman'].includes(engine)) {
      ElMessage.error('容器终端参数无效'); return
    }
    await openNew(sid, {id: containerId, engine, name: String(route.query.containerName || containerId.slice(0,12))})
  } else await openNew(sid)
}
async function openNew(serverId, container = null) {
  const sv = servers.value.find(s => s.id === serverId)
  if (!sv) return
  const key = 't' + Date.now() + Math.random().toString(36).slice(2, 6)
  if (container) syncMode.value = false
  tabs.value.push({key, serverId, serverName: sv.name, title: container ? `${container.name} · ${sv.name}` : sv.name, container, connected: true})
  activeKey.value = key
  closeMenu()
  await nextTick()
  if (syncMode.value) await nextTick() // 网格模式下列宽变化，等布局稳定再初始化
  await initTerminal(key)
  // 新标签可能把标签栏撑到可视区外，滚动到可见位置
  const el = document.getElementById('tab-' + key)
  if (el && el.scrollIntoView) el.scrollIntoView({block: 'nearest', inline: 'nearest'})
  // 同步模式下新开的终端也要参与广播
  await nextTick()
  refitAll()
}

const picker = ref(null)
function eligible(tab) {
  return tab?.connected && tab.termId && !tab.container && !syncMode.value &&
    tabs.value.length === 1 && activeKey.value === tab.key && !takeoverFull.value &&
    !takeover.value.busyKeys?.includes(tab.key)
}
function cdLine(term) {
  const b = term.buffer.active
  if (b.type !== 'normal') return ''
  const line = b.getLine(b.baseY + b.cursorY)
  if (!line || line.translateToString(true, b.cursorX).trim()) return ''
  const text = line.translateToString(false, 0, b.cursorX)
  return /(?:^|[#$%>❯➜]\s*)cd *$/u.test(text) ? text : ''
}
function closePicker(focus = true) {
  const current = picker.value
  picker.value = null
  if (current && focus) terms.get(current.key)?.focus()
}
function chooseDirectory(name) {
  const current = picker.value
  if (!current) return
  const tab = tabs.value.find(t => t.key === current.key)
  const term = terms.get(current.key)
  if (eligible(tab) && cdLine(term) === current.line) {
    tab.resetTyped?.()
    const path = "./" + name.replaceAll("'", "'\\''")
    ignoreSessionError(api.terminalWrite(tab.termId, " '" + path + "'\r"))
  }
  closePicker()
}
watch(() => picker.value && eligible(tabs.value.find(t => t.key === picker.value.key)), ok => {
  if (picker.value && !ok) closePicker(false)
})
async function initTerminal(key) {
  const tab = tabs.value.find(t => t.key === key)
  const el = document.getElementById('term-' + key)
  if (!el) return
  const term = new Terminal({
    fontSize: 13 * terminalZoom.value / 100,
    fontFamily: 'Cascadia Code, Consolas, monospace',
    cursorBlink: true,
    // 同步网格里格子较小，光标改成实心块更醒目，方便确认"输入到底进了哪个窗口"
    cursorStyle: 'block',
    // 保留鼠标拖拽选择文本的能力（关掉后左键选择交给 xterm，而不是被应用独占）
    rightClickSelectsWord: false,
    minimumContrastRatio: mascotTheme.value ? 4.5 : 1,
    theme: getTerminalTheme(themeState.name)
  })
  const fit = new FitAddon()
  term.loadAddon(fit)
  term.open(el)
  fit.fit()
  terms.set(key, term)
  fitAddons.set(key, fit)

  // 右键：弹出 复制 / 粘贴 菜单（同时阻止 WebView 默认菜单）
  term.element?.addEventListener('contextmenu', (ev) => {
    ev.preventDefault()
    openMenu(ev, term)
  })

  // Ctrl+Shift+C 复制选中内容（Ctrl+C 保持为发送给远端的中断信号 SIGINT）
  let typed = ''
  tab.resetTyped = () => { typed = '' }
  term.attachCustomKeyEventHandler((ev) => {
    if (ev.type === 'keydown' && ev.key === 'Tab' && !ev.shiftKey && !ev.ctrlKey && !ev.altKey && !ev.metaKey &&
        !ev.isComposing && eligible(tab) && /^cd *$/.test(typed)) {
      const line = cdLine(term)
      if (line) {
        const b = term.buffer.active
        const rect = term.element.querySelector('.xterm-screen').getBoundingClientRect()
        const y = rect.top + (b.cursorY + 1) * rect.height / term.rows
        picker.value = {key, session: tab.termId, line,
          x: Math.max(0, Math.min(innerWidth - 250, rect.left + b.cursorX * rect.width / term.cols)),
          y: Math.max(0, y + 240 > innerHeight ? y - rect.height / term.rows - 240 : y)}
        ev.preventDefault()
        ev.stopPropagation()
        return false
      }
    }
    if (ev.type === 'keydown' && ev.ctrlKey && ev.shiftKey && (ev.key === 'C' || ev.key === 'c')) {
      copySelection(term)
      return false
    }
    return true
  })

  const cols = term.cols
  const rows = term.rows
  let termId
  try {
    termId = tab.container ? crypto.randomUUID() : await api.terminalOpen(tab.serverId, cols, rows)
  } catch(e) {
    tab.connected = false; term.writeln('\r\n连接失败：' + e); return
  }
  if (!tabs.value.some(t => t.key === key)) { if (!tab.container) ignoreSessionError(api.terminalClose(termId)); return }
  tab.termId = termId

  // 输出 -> 终端
  // 写完必须把视口钉到底部：xterm 的 scrollOnUserInput 只在"键盘输入"时回到底部，
  // 而同步模式下其他窗口的输出是被动写进来的，视口会停在原处、新行被顶上去，
  // 表现为"最后一行（提示符）不出现，按一下回车才出来"。
  tab._offData = events.on('terminal:data:' + termId, (data) => {
    if (picker.value?.key === key) closePicker()
    term.write(data)
    term.scrollToBottom()
  })
  tab._offClose = events.on('terminal:close:' + termId, () => {
    tab.connected = false
  })

  if (tab.container) {
    try {
      await window.go.main.App.TerminalOpenContainer(tab.serverId, tab.container.engine, tab.container.id, termId, cols, rows)
      if (!tabs.value.some(t => t.key === key)) { ignoreSessionError(api.terminalClose(termId)); return }
    } catch(e) {
      tab.connected = false; tab._offData?.(); tab._offClose?.()
      term.writeln('\r\n无法打开容器终端：' + e); return
    }
  }

  // 输入 -> 后端；开启同步操作时把输入广播给其他终端。
// 以键盘真实输入为准：谁在接收键盘事件，谁就是焦点终端（顺带纠正高亮状态）。
  term.onData((data) => {
    // AI 接管中收回键盘：手敲的命令与 AI 注入的命令交错会直接搞乱 shell。
    // 例外：暂停等输入（密码 / y-n 确认 / 退出 vim）时键盘要交还给用户 —— 密码只能自己输。
    if (takeover.value.lockedKeys?.includes(key)) {
      if (!takeoverHintShown) {
        takeoverHintShown = true
        ElMessage.warning('AI 接管中，请勿操作；需要手动介入请先点「停止」')
      }
      return
    }
    if (/^[\r\n\x03\x15]$/.test(data)) typed = ''
    else if (typed !== null && data === '\x7f') typed = typed.slice(0, -1)
    else if (typed !== null) typed = /^(?:c|cd *)$/.test(typed + data) && typed.length < 64 ? typed + data : null
    if (activeKey.value !== key) activeKey.value = key
    ignoreSessionError(api.terminalWrite(termId, data))
    if (syncMode.value) broadcastInput(key, data)
  })

  // 给终端输入框打上可识别 id（调试/自动化定位用）
  if (term.textarea) term.textarea.id = 'ta-' + key

  // xterm 的 textarea 获得焦点（例如用户用 Tab 键或直接点进终端）时同步高亮
  term.textarea?.addEventListener('focus', () => onPaneFocusIn(key))

  // 尺寸变化：所有终端统一重新 fit（同步网格下每格尺寸都不同）
  const onResize = () => {
    refitAll()
  }
  window.addEventListener('resize', onResize)
  tab._resize = onResize
}

// ---- 激活终端（输入焦点）----
// 关键：xterm 的键盘输入只认它内部 textarea 的焦点，而 activeKey 只是我们自己维护的
// 高亮状态。两者一旦不一致，就会出现"看起来选中了另一个窗口，但输入其实还在旧窗口"
// —— 广播时又会把旧窗口当成焦点排除掉，于是旧窗口总是"慢一拍"或收不到命令。
// 因此所有切换都走这里：改状态 → 立即把焦点真正交给 xterm。
function activateTab(key) {
  if (!key) return
  // 接管中禁止切换终端：AI 的命令只注入被接管的那个终端，切走会让界面与实际执行错位

  // 幂等：已经在激活态就只确保焦点，不再走一遍流程（避免 focus 事件递归）
  if (activeKey.value !== key) activeKey.value = key
  closeMenu()
  focusTerm(key)
}

// 把键盘焦点真正交给某个 xterm。
// 先同步尝试一次（保证在浏览器默认聚焦流程之前拿到焦点），
// 一帧后再校验一次：若焦点没落在该终端的输入区，则用 DOM 兜底再聚焦一次。
// 这一步是为了彻底消除"高亮切了、键盘输入却还在旧窗口"的情况。
function focusTerm(key) {
  tryFocus(key)
  requestAnimationFrame(() => {
    if (activeKey.value !== key) return
    if (!isTermFocused(key)) tryFocus(key)
  })
}

function tryFocus(key) {
  const term = terms.get(key)
  if (!term) return
  try {
    term.focus()
    term.textarea?.focus()
  } catch (e) { /* ignore */ }
  if (isTermFocused(key)) return
  // DOM 兜底：xterm 内部 textarea 类名固定，直接查到再聚焦
  const el = document.querySelector(`#term-${key} .xterm-helper-textarea`)
  if (el) {
    try { el.focus() } catch (e) { /* ignore */ }
  }
}

function isTermFocused(key) {
  const term = terms.get(key)
  const ta = term?.textarea || document.querySelector(`#term-${key} .xterm-helper-textarea`)
  return !!ta && document.activeElement === ta
}

// 焦点兜底：pane 内任何元素（终端 textarea、内边距、滚动条）获得焦点时，
// 都把激活态对齐到该 pane。焦点只可能落在一个 pane 里，因此不会递归。
function onPaneFocusIn(key) {
  if (activeKey.value !== key) {
    activeKey.value = key
    closeMenu()
  }
}

// 当前真正持有键盘焦点的终端 key（以 xterm 内部 textarea 的焦点为准）
function focusedKey() {
  for (const [key, term] of terms.entries()) {
    const ta = term.textarea
    if (ta && document.activeElement === ta) return key
  }
  return ''
}

// 「最近一次被用户作为输入目标的终端」。
// 点侧栏按钮时焦点会离开终端（落到按钮上），此时 focusedKey() 为空，
// 因此需要这个记录来保证快捷命令/路径仍然发给用户刚才操作的那个终端。
const lastFocusedKey = ref('')
watch(activeKey, (v) => { if (v) lastFocusedKey.value = v })

// 真实焦点终端的响应式副本：用于驱动"输入中"标识与光标样式，
// 让"哪个窗口正在接收键盘输入"一眼可见（不再只靠边框颜色暗示）。
const focusKey = ref('')
function syncFocusKey() {
  focusKey.value = focusedKey()
}
// focusout 之后 activeElement 才更新，延后一拍再同步
function onDocFocusOut() {
  setTimeout(syncFocusKey, 0)
}

// 全局监听只在页面「在场」时挂着：keep-alive 把本页停用（切到其他页面）后必须摘掉，
// 否则终端页的粘贴/焦点/ESC 处理会跨页面生效。
let globalBound = false
function bindGlobalListeners() {
  if (globalBound) return
  globalBound = true
  document.addEventListener('paste', onPasteEvent)
  document.addEventListener('keydown', onGlobalKeydown)
  document.addEventListener('focusin', syncFocusKey, true)
  document.addEventListener('focusout', onDocFocusOut, true)
}
function unbindGlobalListeners() {
  if (!globalBound) return
  globalBound = false
  document.removeEventListener('paste', onPasteEvent)
  document.removeEventListener('keydown', onGlobalKeydown)
  document.removeEventListener('focusin', syncFocusKey, true)
  document.removeEventListener('focusout', onDocFocusOut, true)
}

// 接管期间只提示一次，避免每次按键都弹一条
let takeoverHintShown = false
watch(inputLocked, (v) => { if (!v) takeoverHintShown = false })

// 弹出提示的辅助（多处用于"接管中禁止操作"）
function blockedByTakeover(what) {
  if (!takeoverFull.value) return false
  ElMessage.warning(`AI 接管中，无法${what}；请先点「停止」`)
  return true
}

// 快捷操作的目标集合：
// 同步开启 → 所有已连接终端；否则 → 真正持有焦点的那个终端（没有则回退到 activeKey）。
// 用真实焦点而不是 activeKey，才能避免"命令发给了没在接收输入的那个窗口"。
function targetTabIds() {
  const list = tabs.value.filter(t => t.termId && t.connected !== false)
  if (syncMode.value) return list.map(t => t.termId)
  const key = focusedKey() || lastFocusedKey.value || activeKey.value
  const cur = list.find(t => t.key === key)
  return cur ? [cur.termId] : []
}

// 同步网格里每个格子的标识色（带序号显示在右侧，不再用浮层角标避免遮挡/错位）
const CELL_COLORS = ['#5780A9', '#67947A', '#C79E4F', '#C58A98', '#9B7FB8', '#8F919B']
function cellAccent(i) {
  return CELL_COLORS[i % CELL_COLORS.length]
}

// 终端会话相关的调用统一做容错：
// 会话已退出（EOF / 连接断开）时，写入与改窗口大小必然失败，这属于正常情况，
// 不能让它变成未处理的 Promise 拒绝（那样会被全局兜底弹成红色错误条"点击关闭 | EOF"）。
function ignoreSessionError(p) {
  if (p && typeof p.catch === 'function') p.catch(() => {})
  return p
}

// ---- 尺寸自适应 ----
// 单一入口：任何会改变终端可视尺寸的操作（展开/收起侧栏、切换同步网格、
// 新建/关闭标签、窗口 resize）之后都要重新 fit 并上报，否则远端仍按旧宽度排版
// ——表现就是"旧终端内容变形、新开的正常"。
function nextFrame() {
  return new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))
}

async function refitAll() {
  await nextTick()
  await nextFrame()
  await nextTick()
  // keep-alive 停用期间本页 DOM 已整体移出文档：此时量不到尺寸（FitAddon 本身也会返回空），
  // 直接跳过，避免把错误的行列数上报给远端
  if (pageRoot.value && !pageRoot.value.isConnected) return
  tabs.value.forEach((t) => {
    const term = terms.get(t.key)
    const fit = fitAddons.get(t.key)
    if (!term || !fit || !t.termId) return
    try {
      fit.fit()
      // 会话已退出时 resize 会失败（EOF），静默忽略，避免弹全局错误条
      ignoreSessionError(api.terminalResize(t.termId, term.cols, term.rows))
      term.scrollToBottom()
    } catch (e) { /* 元素不可见时忽略 */ }
  })
}

// 侧栏展开/收起会改变终端可用宽度：等布局落定后再对所有终端重新 fit。
// flush: 'post' 确保在 DOM 更新之后执行。
watch(sidebarOpen, () => { refitAll() }, {flush: 'post'})

// ---- 多终端同步 ----
// 逐键同步：A 窗口的每一次按键（含退格、Tab、方向键产生的转义序列）都会广播给
// 其他所有终端，因此是一个字符一个字符地对齐，而不是等回车才同步。
// 只写给「其他」终端：发起者自身的显示由 xterm 本地回显 + SSH 回显保证，避免重复输入。
function broadcastInput(fromKey, data) {
  if (!data) return
  const others = tabs.value
    .filter(t => t.key !== fromKey && t.termId && t.connected !== false)
    .map(t => t.termId)
  if (!others.length) return
  api.terminalWriteMany(others, data).then((written) => {
    // 实际写入数少于目标数时给出提示（某个会话可能已断开/写入失败）
    if (typeof written === 'number' && written < others.length) {
      ElMessage.warning(`同步输入：${others.length} 个终端中仅 ${written} 个写入成功`)
    }
  }).catch(() => { /* 会话断开由标签状态提示 */ })
}

async function toggleSync() {
  if (takeover.value.busyKeys?.length) {
    ElMessage.warning('AI 接管期间不能开启同步操作')
    return
  }
  syncMode.value = !syncMode.value
  if (syncMode.value) {
    if (!tabs.value.length) {
      ElMessage.info('还没有打开的终端，同步视图会在新建终端后生效')
    } else {
      ElMessage.success(`同步操作已开启，共 ${tabs.value.length} 个终端`)
    }
  } else {
    ElMessage.info('同步操作已关闭')
  }
  await refitAll()
}

// ---- 侧栏：快捷命令 / 路径 ----
async function sendToTargets(text) {
  const ids = targetTabIds()
  if (!ids.length) {
    ElMessage.warning('请先打开一个终端')
    return false
  }
  try {
    if (ids.length === 1) {
      await api.terminalWrite(ids[0], text)
    } else {
      // 返回实际写入成功的会话数：数量对不上说明有会话已断开/写入失败，如实反馈
      const written = await api.terminalWriteMany(ids, text)
      if (typeof written === 'number' && written < ids.length) {
        ElMessage.warning(`目标 ${ids.length} 个终端，仅 ${written} 个写入成功（可能有会话已断开）`)
      }
    }
  } catch (e) {
    // 会话已退出（EOF）等情况：给出提示而不是抛未处理的拒绝
    ElMessage.warning('写入终端失败，会话可能已断开：' + e)
    return false
  }
  // 焦点保持在当前激活终端上，方便直接敲回车
  focusTerm(activeKey.value)
  return true
}

// 点击预设命令：键入但不回车（避免误执行）
async function onQuickInsert(command) {
  if (!command) return
  const ok = await sendToTargets(command)
  if (ok) {
    const n = targetTabIds().length
    ElMessage.success(n > 1 ? `已同步键入到 ${n} 个终端，按回车执行` : '已键入命令，按回车执行')
  }
}

// 点击预设路径：cd 并回车执行（跳转本身就是意图）。
// 关键：模拟回车必须发 \r（CR），不能发 \n —— SSH 的 PTY 会做 ICRNL 把 CR 转成 NL，
// 而直接写入的 NL 只会被行规程当作换行，命令不执行（表现为"只输入了 cd 没跳转"）。
async function onQuickJump(path) {
  if (!path) return
  const quoted = "'" + String(path).replace(/'/g, "'\\''") + "'"
  const ok = await sendToTargets(`cd ${quoted}\r`)
  if (ok) {
    const n = targetTabIds().length
    ElMessage.success(n > 1 ? `已同步跳转到 ${n} 个终端：${path}` : `已跳转到：${path}`)
  }
}

// ---- 复制 / 粘贴 ----
function activeTerm() {
  return terms.get(activeKey.value) || null
}

function writeToTerm(text) {
  // 接管中禁止粘贴会挡住"粘贴长密码"这种正常需求，所以只在真正运行时拦，
  // 暂停等输入时放行（粘贴走 bracketed paste，与手敲等价）
  if (inputLocked.value) {
    ElMessage.warning('AI 正在执行命令，暂时不能粘贴；等它停下来再操作')
    return
  }
  const tab = tabs.value.find(t => t.key === activeKey.value)
  const term = activeTerm()
  if (!tab || !tab.termId || !text) return
  // 走与键盘输入同一条通道，远端会按 bracketed paste 模式处理
  // xterm 根据远端启用的 bracketed paste 模式包装文本，再通过 onData 发送。
  term?.paste(text)
  term?.focus()
}

// 复制：优先 Clipboard API，失败回退到临时 textarea + execCommand
async function copySelection(term = activeTerm()) {
  const text = term ? term.getSelection() : ''
  if (!text) {
    ElMessage.warning('请先用鼠标选中要复制的内容')
    return false
  }
  if (await writeClipboard(text)) {
    ElMessage.success('已复制到剪贴板')
    return true
  }
  ElMessage.error('复制失败，请重试')
  return false
}

async function writeClipboard(text) {
  if (navigator.clipboard && navigator.clipboard.writeText) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch (e) { /* 继续回退 */ }
  }
  try {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.style.position = 'fixed'
    ta.style.top = '-1000px'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(ta)
    return ok
  } catch (e) {
    return false
  }
}

// 粘贴：优先 Clipboard API；不可用时退回到「窗口内粘贴」，仍支持 Ctrl+V 落到光标处
async function pasteClipboard() {
  closeMenu()
  if (navigator.clipboard && navigator.clipboard.readText) {
    try {
      const text = await navigator.clipboard.readText()
      if (text) {
        writeToTerm(text)
        return
      }
      ElMessage.warning('剪贴板为空')
      return
    } catch (e) {
      // 落到回退方案
    }
  }
  focusTerminalForPaste()
  ElMessage.info('当前环境无法直接读取系统剪贴板，请按 Ctrl+V 粘贴')
}

// 聚焦隐藏输入框，让 Ctrl+V 产生的粘贴事件能把内容写进终端
let pasteInput = null
function focusTerminalForPaste() {
  if (!pasteInput) {
    pasteInput = document.createElement('textarea')
    pasteInput.setAttribute('aria-hidden', 'true')
    pasteInput.style.position = 'fixed'
    pasteInput.style.top = '-1000px'
    pasteInput.style.opacity = '0'
    document.body.appendChild(pasteInput)
  }
  pasteInput.value = ''
  pasteInput.focus()
}

// 粘贴事件只接管「粘贴目标确实是终端」的那一种。
// 这里曾经是 document 级全量接管：无论焦点在哪儿都 preventDefault() 再把文本写进当前终端，
// 于是在对话框/侧栏的输入框里按 Ctrl+V 时，输入框里什么都没有、内容却跑进了 shell。
// 现在的判断顺序：
//   1) 普通输入框（对话框、侧栏、弹层里的 input / textarea / select、可编辑元素）→ 不干预；
//   2) 弹层内部（对话框 / 下拉 / 确认框）→ 不干预，交给它们自己处理粘贴；
//   3) 终端区域内的粘贴 → xterm 自己在 textarea/element 上处理（并 stopPropagation，
//      根本不会冒泡到这里），这里只作为"粘贴目标是终端面板本身"时的兜底；
//   4) 剪贴板 API 不可用时，右键「粘贴」把焦点放到隐藏输入框上，由这里把内容写进终端。
function isPlainEditable(el) {
  if (!el || !el.tagName) return false
  const tag = el.tagName.toLowerCase()
  if (tag === 'input' || tag === 'select') return true
  // xterm 自己的隐藏输入框不算普通输入框：它承载终端粘贴，放行到下面的终端分支
  if (tag === 'textarea') return !el.classList.contains('xterm-helper-textarea')
  return el.isContentEditable === true
}

function inTerminalPane(el) {
  return !!(el && el.closest && el.closest('.term-pane'))
}

const POPUP_SELECTOR = '.el-overlay, .el-popper, .el-message-box'

function onPasteEvent(ev) {
  const target = ev.target
  if (target !== pasteInput) {
    if (isPlainEditable(target)) return
    if (target.closest && target.closest(POPUP_SELECTOR)) return
    if (!inTerminalPane(target)) return
  }
  const text = (ev.clipboardData && ev.clipboardData.getData('text')) || ''
  if (!text) return
  ev.preventDefault()
  writeToTerm(text)
  if (pasteInput) pasteInput.blur()
}

// 右键菜单定位：默认出现在光标右下，但贴边时整体翻到光标另一侧。
// 之前直接把 clientX/clientY 当坐标，在终端最底下几行（视口底部）右键时，
// 菜单会有一大半落到窗口外面，用户根本点不到。
const MENU_MARGIN = 8

function openMenu(ev, term) {
  closeTabMenu()
  hasSelection.value = !!term.getSelection()
  menuReady.value = false
  menuPos.value = {x: ev.clientX, y: ev.clientY}
  menuVisible.value = true
  nextTick(() => {
    const el = menuEl.value
    if (!el) return
    const r = el.getBoundingClientRect()
    let x = ev.clientX
    let y = ev.clientY
    // 右/下放不下就翻到光标左侧/上方，再兜底夹到视口内（窗口很小时也不越界）
    if (x + r.width + MENU_MARGIN > window.innerWidth) x = ev.clientX - r.width
    if (y + r.height + MENU_MARGIN > window.innerHeight) y = ev.clientY - r.height
    menuPos.value = {
      x: Math.max(MENU_MARGIN, Math.min(x, window.innerWidth - r.width - MENU_MARGIN)),
      y: Math.max(MENU_MARGIN, Math.min(y, window.innerHeight - r.height - MENU_MARGIN))
    }
    menuReady.value = true
  })
}

function closeMenu() {
  menuVisible.value = false
  menuReady.value = false
  closeTabMenu()
}

function openTabMenu(ev, key) {
  menuVisible.value = false
  menuReady.value = false
  tabMenuKey.value = key
  tabMenuReady.value = false
  tabMenuPos.value = {x: ev.clientX, y: ev.clientY}
  tabMenuVisible.value = true
  nextTick(() => {
    const el = tabMenuEl.value
    if (!el) return
    const r = el.getBoundingClientRect()
    let x = ev.clientX
    let y = ev.clientY
    if (x + r.width + MENU_MARGIN > window.innerWidth) x = ev.clientX - r.width
    if (y + r.height + MENU_MARGIN > window.innerHeight) y = ev.clientY - r.height
    tabMenuPos.value = {
      x: Math.max(MENU_MARGIN, Math.min(x, window.innerWidth - r.width - MENU_MARGIN)),
      y: Math.max(MENU_MARGIN, Math.min(y, window.innerHeight - r.height - MENU_MARGIN))
    }
    tabMenuReady.value = true
  })
}

function closeTabMenu() {
  tabMenuVisible.value = false
  tabMenuReady.value = false
  tabMenuKey.value = ''
}

function onMenuCopy() {
  const term = activeTerm()
  closeMenu()
  if (!hasSelection.value) {
    ElMessage.warning('请先用鼠标选中要复制的内容')
    return
  }
  copySelection(term)
}

function onMenuPaste() {
  pasteClipboard()
}

function onMenuSelectAll() {
  const term = activeTerm()
  closeMenu()
  if (term && term.selectAll) {
    term.selectAll()
    ElMessage.success('已全选当前屏幕内容，可再次右键复制')
  } else {
    ElMessage.warning('当前终端不支持全选')
  }
}

let groupOpenToken = 0

function closeTabKeys(keys) {
  if (!keys.length) return
  groupOpenToken++ // 若正处于整组批量打开中，取消后续未建标签
  const busy = new Set(takeover.value.busyKeys || [])
  let skippedBusy = 0
  const toClose = new Set()
  for (const key of keys) {
    if (busy.has(key)) { skippedBusy++; continue }
    const tab = tabs.value.find(t => t.key === key)
    if (!tab) continue
    tab._offData?.()
    tab._offClose?.()
    ignoreSessionError(api.terminalClose(tab.termId))
    if (tab._resize) window.removeEventListener('resize', tab._resize)
    const term = terms.get(key)
    if (term) term.dispose()
    terms.delete(key)
    fitAddons.delete(key)
    toClose.add(key)
  }
  if (toClose.size) {
    tabs.value = tabs.value.filter(t => !toClose.has(t.key))
    if (!tabs.value.some(t => t.key === activeKey.value)) {
      activeKey.value = tabs.value.length ? tabs.value[tabs.value.length - 1].key : ''
    }
    refitAll()
    if (activeKey.value) nextTick(() => focusTerm(activeKey.value))
  }
  if (skippedBusy > 0) {
    ElMessage.warning(toClose.size ? `已跳过 ${skippedBusy} 个正在执行 AI 任务的终端` : '请先停止正在执行 AI 任务的终端')
  }
}

function closeTab(key) {
  if (takeover.value.busyKeys?.includes(key)) { ElMessage.warning('请先停止此终端的 AI 任务'); return }
  closeTabKeys([key])
}

function onTabMenuCloseSelf() {
  const key = tabMenuKey.value
  closeTabMenu()
  if (key) closeTab(key)
}
function onTabMenuCloseLeft() {
  const idx = tabMenuIndex.value
  closeTabMenu()
  if (idx <= 0) return
  closeTabKeys(tabs.value.slice(0, idx).map(t => t.key))
}
function onTabMenuCloseRight() {
  const idx = tabMenuIndex.value
  closeTabMenu()
  if (idx < 0 || idx >= tabs.value.length - 1) return
  closeTabKeys(tabs.value.slice(idx + 1).map(t => t.key))
}
function onTabMenuCloseAll() {
  closeTabMenu()
  closeTabKeys(tabs.value.map(t => t.key))
}

async function addTab() {
  await loadServers()
  if (!servers.value.length) { ElMessage.warning('请先在服务器列表添加服务器'); return }
  if (!servers.value.some(s => s.id === selectedServer.value)) selectedServer.value = ''
  if (!groupOptions.value.some(g => g.id === selectedGroup.value)) {
    selectedGroup.value = groupOptions.value[0]?.id || ''
  }
  dialogVisible.value = true
}

async function confirmAdd() {
  if (dialogMode.value === 'group') {
    const grp = currentGroupOption.value
    if (!grp || !grp.servers.length) { ElMessage.warning('请选择包含服务器的分组'); return }
    const batch = [...grp.servers]
    const groupName = grp.name
    dialogVisible.value = false
    const token = ++groupOpenToken
    let opened = 0
    for (const sv of batch) {
      if (token !== groupOpenToken) break
      await openNew(sv.id)
      opened++
    }
    if (token === groupOpenToken && opened > 0) {
      ElMessage.success(`已发起打开分组「${groupName}」的 ${opened} 台服务器终端`)
    }
    return
  }
  if (!selectedServer.value) { ElMessage.warning('请选择服务器'); return }
  dialogVisible.value = false
  openNew(selectedServer.value)
}

// 主题切换：对已打开的终端会话即时应用新配色
watch(() => themeState.name, () => {
  const t = getTerminalTheme(themeState.name)
  terms.forEach(term => {
    term.options.minimumContrastRatio = mascotTheme.value ? 4.5 : 1
    term.options.theme = t
  })
})

// 页面就绪探测：等路由过渡与布局都稳定后再创建终端。
// 之前直接在 onMounted 里 addTab()，此时页面切换过渡还没结束、终端容器尺寸不稳定，
// xterm 会按错误尺寸初始化再被 refit 纠正 —— 表现为进入页面时"闪一下"。
// 首次进入页面在等布局稳定，这期间不要显示"还没有打开终端"的空状态（会闪）
const initializing = ref(true)

async function waitForLayout() {
  await nextTick()
  await new Promise(r => requestAnimationFrame(r))
  await new Promise(r => requestAnimationFrame(r))
  // 页面切换过渡是 300ms：过渡进行中弹出的对话框/遮罩会被带 transform 的祖先
  // 当成包含块，出现"遮罩与弹窗错位"，所以要多留余量等它彻底结束
  await new Promise(r => setTimeout(r, 360))
}

onMounted(async () => {
  // 粘贴事件走「剪贴板 API 不可用」时的回退路径（隐藏输入框承载 Ctrl+V）
  bindGlobalListeners()
  await loadServers()
  await waitForLayout()
  await openRouteTerminal()
  await waitForLayout()
  initializing.value = false
  refitAll()
})

// keep-alive 保活：从其他页面切回来时组件并没有重新创建（onMounted 不会再跑），
// 所以"回到本页"要挂在这里。
onActivated(async () => {
  // 首次挂载后 Vue 也会触发一次 activated，此时 onMounted 的初始化还在进行中，
  // 交给它处理即可，否则会重复开一个终端
  if (initializing.value) return
  bindGlobalListeners()
  // 离开期间服务器列表可能在别处改了（新增/删除服务器），回来重新取一次
  await loadServers()
  // 从服务器列表点「打开终端」进来时路由带 serverId：本页不再重建，
  // onMounted 里的 addTab() 不会重跑，这里补上同样的处理（同一个服务器可以再开一个窗口）
  const sid = route.query.serverId
  if (sid && servers.value.some(s => s.id === sid)) {
    await openRouteTerminal()
  } else if (!tabs.value.length) {
    // 离开前把终端全关了再切回来：仍然给出和首次进入一致的引导
    addTab()
  }
  // 尺寸可能变了（窗口大小、侧栏状态），重新 fit 并把视口钉到底部
  await refitAll()
  // 把键盘焦点交回终端：切回来就能直接敲命令
  focusTerm(activeKey.value)
})

// 切到其他页面：本页只是被"停用"，终端会话与 xterm 实例都继续活着
// （输出仍在写入缓冲区，渲染由 xterm 的可见性暂停/恢复机制接管），
// 这里只摘掉不该跨页面生效的全局监听。
onDeactivated(() => {
  groupOpenToken++
  closePicker(false)
  unbindGlobalListeners()
  closeMenu()
  clearGeminiStars()
  geminiMotionState.takeoverActive = false
})

onBeforeUnmount(() => {
  clearCastTimers()
  unbindGlobalListeners()
  if (pasteInput && pasteInput.parentNode) pasteInput.parentNode.removeChild(pasteInput)
  pasteInput = null
  tabs.value.forEach(t => {
    ignoreSessionError(api.terminalClose(t.termId))
    if (t._resize) window.removeEventListener('resize', t._resize)
  })
  terms.forEach(t => t.dispose())
})

// Esc 收起右键菜单；接管中连按 3 次 Esc = 紧急停止
function onGlobalKeydown(ev) {
  if (ev.key === 'Escape') {
    closeMenu()
    if (takeoverFull.value) {
      escCount++
      if (escTimer) clearTimeout(escTimer)
      escTimer = setTimeout(() => { escCount = 0 }, 1500)
      if (escCount >= 3) {
        escCount = 0
        emergencyStop()
      } else {
        ElMessage.info(`再按 ${3 - escCount} 次 Esc 可紧急停止 AI 接管`)
      }
    }
  }
}
</script>

<template>
  <div ref="pageRoot" class="terminal-page">
    <DirectoryPicker v-if="picker" :session="picker.session" :x="picker.x" :y="picker.y" @close="closePicker" @choose="chooseDirectory" />
    <!-- 标签栏：新建按钮跟随在最后一个标签右侧，标签过多时贴着标签栏最右侧 -->
    <div class="term-tabbar">
      <div ref="tabsRef" class="term-tabs">
        <div
          v-for="t in tabs"
          :id="'tab-' + t.key"
          :key="t.key"
          class="term-tab"
          draggable="true"
          @dragstart="draggedTab = t.key; $event.dataTransfer.setData('text/plain', t.key)"
          @dragover.prevent
          @drop.prevent="reorderTab(t.key)"
          @dragend="draggedTab = ''"
          :class="{active: activeKey === t.key, locked: false}"
          @click="activateTab(t.key)"
          @contextmenu.prevent.stop="openTabMenu($event, t.key)"
        >
          <span class="tab-title">{{ t.title }}</span>
          <el-icon v-if="t.connected === false" class="tab-off" title="会话已断开"><WarningFilled /></el-icon>
          <span v-if="sakura && t.key !== activeKey && takeover.busyKeys?.includes(t.key)" title="AI 正在此终端工作">✦</span>
          <span v-else-if="gemini && t.key !== activeKey && takeover.busyKeys?.includes(t.key)" class="gm-bg-star" title="基米氖正在此后台终端执行" aria-label="后台终端执行中">✦</span>
          <el-icon class="tab-close" :class="{disabled: takeover.busyKeys?.includes(t.key)}" @click.stop="closeTab(t.key)"><Close /></el-icon>
        </div>
        <el-tooltip content="新建终端" placement="bottom">
          <button class="tab-add" @click="addTab">
            <el-icon><Plus /></el-icon>
          </button>
        </el-tooltip>
      </div>
          <div v-if="sakura && tabs.length && (overlayVisible || starResult)" class="star-duty" :class="{arriving:starEntry, paused:takeover.paused, active:takeoverFull}" :data-result="starResult">
            <span class="starling" :data-pose="starResult === 'done' ? 'done' : takeover.paused ? 'input' : takeoverFull ? 'work' : 'idle'" aria-hidden="true" />
            <span>{{ resultLabels[starResult] || (takeover.paused ? '等待介入' : takeoverFull ? 'AI 接管中' : '接管待命') }}</span>
            <small v-if="takeoverFull && takeover.maxRounds > 1">{{takeover.round}}/{{takeover.maxRounds}}</small>
            <button v-if="takeoverFull" @click="stopTakeover">停止</button>
          </div>
          <GeminiTakeoverPill
            v-else-if="gemini && tabs.length && (overlayVisible || geminiResult)"
            :active="takeoverFull"
            :paused="takeover.paused"
            :pause-kind="takeover.kind"
            :round="takeover.round"
            :max-rounds="takeover.maxRounds"
            :result="geminiResult"
            :arriving="geminiEntry"
            @stop="stopTakeover"
          />
    </div>

    <div class="term-main">
      <!-- 终端区域：单窗口叠层 或 同步网格（超过 4 个支持自定义几行几列） -->
      <div class="term-body" :class="{sync: syncMode, 'custom-grid': useCustomSyncGrid, takeover: takeoverFull}" :style="syncGridStyle">
        <div v-if="tabs.length" class="terminal-controls" @mousedown.stop @click.stop>
          <div v-if="useCustomSyncGrid" class="sync-grid-form" role="group" aria-label="同步网格行列" @keydown.stop>
            <label class="sync-dim">
              <input
                type="number"
                min="1"
                max="8"
                :value="syncRowsInput"
                aria-label="行数"
                @input="onSyncRowsInput"
                @blur="normalizeSyncGrid"
                @keydown.enter="normalizeSyncGrid"
              />
              <span>行</span>
            </label>
            <span class="sync-x">×</span>
            <label class="sync-dim">
              <input
                type="number"
                min="1"
                max="8"
                :value="syncColsInput"
                aria-label="列数"
                @input="onSyncColsInput"
                @blur="normalizeSyncGrid"
                @keydown.enter="normalizeSyncGrid"
              />
              <span>列</span>
            </label>
          </div>
          <div class="terminal-zoom" role="group" aria-label="终端缩放">
            <button type="button" aria-label="缩小终端字体" title="缩小终端字体" @click="zoomTerminal(-10)" :disabled="terminalZoom <= 50">−</button>
            <span aria-live="polite">{{ terminalZoom }}%</span>
            <button type="button" aria-label="放大终端字体" title="放大终端字体" @click="zoomTerminal(10)" :disabled="terminalZoom >= 200">+</button>
          </div>
        </div>
        <!-- AI 接管的视觉提示：纯覆盖层（pointer-events 默认穿透），
             不占布局、不改变终端尺寸，因此不需要重新 fit。 -->
        <div v-if="overlayVisible || (sakura && starResult) || (gemini && geminiResult)" class="tk-overlay" :class="{armed: tkArmed, active: takeoverFull, paused: takeover.paused}">
          <!-- 内发光层：靠四条线性渐变贴边发光（中间不遮内容），opacity 做呼吸。
               armed（已选中完全接管、还没开跑）时只有细细一圈；active 时是完整一圈。 -->
          <div v-if="sakura && overlayVisible" class="moe-veil" :style="{'--moe-cast-time': CAST_DURATION + 'ms'}" :class="{intro:starEntry && !takeover.paused, waiting:takeover.paused, standby:tkArmed, operating:takeoverFull && !starEntry && !takeover.paused}" aria-hidden="true">
            <svg v-if="takeoverFull && !takeover.paused" class="moe-comets" viewBox="0 0 1000 700" preserveAspectRatio="none" aria-hidden="true">
              <rect class="moe-trail rose" x="2" y="2" width="996" height="696" rx="8" pathLength="100" />
              <rect class="moe-trail gold" x="2" y="2" width="996" height="696" rx="8" pathLength="100" />
            </svg>
            <i v-for="corner in ['tl','tr','bl','br']" :key="corner" class="moe-corner" :class="corner">✦</i>
            <div v-if="starEntry && !takeover.paused" class="moe-cast-title"><span class="starling" data-pose="done"></span>✦ AI 接管启动 ✦</div>
          </div>
          <GeminiTakeoverEffect
            v-else-if="gemini && (overlayVisible || geminiResult)"
            :active="takeoverFull"
            :standby="tkArmed"
            :paused="takeover.paused"
            :pause-kind="takeover.kind"
            :intro="geminiEntry"
            :round="takeover.round"
            :result="geminiResult"
          />
          <template v-if="!mascotTheme">
          <div class="tk-glow" />
          <!-- 沿边框跑的光：只在真正执行时出现 -->
          <svg v-if="takeoverFull" class="tk-svg" aria-hidden="true">
            <rect class="tk-l0" />
            <rect class="tk-l1" />
            <rect class="tk-l2" />
          </svg>

          <!-- 常驻科技 HUD：四角括号 + 角部能量楔 + 边缘数据刻度 + 缓慢扫描线 + 角落读数 -->
          <div class="tk-hud">
            <i class="tk-corner tl" />
            <i class="tk-corner tr" />
            <i class="tk-corner bl" />
            <i class="tk-corner br" />
            <i class="tk-wedge tl" />
            <i class="tk-wedge br" />
            <i class="tk-ticks top" />
            <i class="tk-ticks bottom" />
            <i v-if="takeoverFull" class="tk-scanline" />
            <span class="tk-hud-text tl">AI&nbsp;CONTROL</span>
            <span class="tk-hud-text br">
              <i class="tk-pow" />
              <b>{{ takeover.paused ? 'STANDBY' : takeoverFull ? 'ACTIVE' : 'ARMED' }}</b>
              <i class="tk-cursor" />
            </span>
          </div>

          <!-- 开大动画：闪光 + 冲击环 + 能量带 + 故障条 + 中央打字机提示（约 3.6s 后摘除） -->
          <div v-if="castPlaying" class="tk-cast">
            <i class="tk-flash" />
            <i class="tk-ring r1" />
            <i class="tk-ring r2" />
            <i class="tk-sweep" />
            <i class="tk-glitch g1" />
            <i class="tk-glitch g2" />
            <i class="tk-glitch g3" />
            <div class="tk-announce">
              <div class="tk-announce-main">{{ castMain }}<i class="tk-announce-caret" /></div>
              <div class="tk-announce-sub">{{ castSub }}</div>
              <div class="tk-announce-bar"><i /></div>
            </div>
          </div>
          </template>
          <!-- 常驻：右上角小徽标，不挡内容 -->
          <div v-if="takeoverFull && !mascotTheme" class="tk-badge">
            <i class="tk-pulse" />
            <span>{{ takeover.maxRounds > 1 ? 'AI 接管中' : 'AI 正在执行' }}</span>
            <span v-if="takeover.round && takeover.maxRounds > 1" class="tk-round">
              {{ takeover.round }}/{{ takeover.maxRounds }}
            </span>
            <button class="tk-stop" @click="stopTakeover">停止</button>
          </div>
          <!-- 需要你处理时才展开成醒目的提示条（密码 / 确认 / 退出交互程序） -->
          <div v-if="takeover.paused" class="tk-alert" :class="takeover.kind">
            <span class="tk-alert-title">{{ takeover.kind === 'input' ? '需要你输入' : takeover.kind === 'altscreen' ? '需要你退出程序' : '可能卡住了' }}</span>
            <span class="tk-alert-msg">{{ takeover.message }}</span>
            <span class="tk-alert-actions">
              <el-button size="small" type="primary" @click="continueTakeover">
                {{ takeover.kind === 'stall' ? '继续等待' : '输入完成，继续' }}
              </el-button>
            </span>
          </div>
        </div>
        <div
          v-for="(t, i) in tabs"
          :key="t.key"
          class="term-pane"
          :class="{active: activeKey === t.key, focused: focusKey === t.key, 'grid-cell': syncMode}"
          :style="syncMode ? {'--cell-accent': cellAccent(i)} : null"
          @mousedown="activateTab(t.key)"
          @click="activateTab(t.key)"
          @focusin="onPaneFocusIn(t.key)"
        >
          <!-- 标题栏放在正常文档流里（不浮在终端上）：既不遮挡内容，也不会再错位 -->
          <div v-if="syncMode" class="pane-head">
            <span class="pane-no">{{ i + 1 }}</span>
            <span class="pane-name">{{ t.serverName }}</span>
            <span v-if="focusKey === t.key" class="pane-state on">
              <i class="pane-dot" />输入中
            </span>
            <span v-else-if="t.connected === false" class="pane-state off">已断开</span>
          </div>
          <div :id="'term-' + t.key" class="term-container" />
        </div>
        <div v-if="!tabs.length && !initializing" class="term-empty">
          <el-empty description="还没有打开终端，点击标签栏的 + 新建" :image-size="70" />
        </div>
      </div>

      <!-- 右侧：收起时是一排竖着的展开按钮（像编译器的侧边栏），
           展开时是带页签的面板；两块内容各占一个页签。 -->
      <div v-show="!sidebarOpen" class="sidebar-rail">
        <button class="rail-btn" title="预设操作：预设命令 / 预设路径" @click="openSidebarTab('presets')">
          <el-icon><DArrowLeft /></el-icon>
          <span class="rail-text">预设操作</span>
        </button>
        <button
          class="rail-btn"
          :class="{danger: takeoverFull}"
          title="AI 辅助：建议 / 直接执行 / 完全接管"
          @click="openSidebarTab('ai')"
        >
          <el-icon><MagicStick /></el-icon>
          <span class="rail-text">AI 辅助</span>
          <i v-if="takeoverFull" class="rail-dot" :class="{paused: takeover.paused}" />
        </button>
      </div>
      <QuickPanel
        v-show="sidebarOpen"
        class="sidebar"
        :active-terminal="activeTab"
        :terminals="tabs"
        :sync="syncMode"
        :tab="sidebarTab"
        @update:sync="toggleSync"
        @update:tab="v => sidebarTab = v"
        @insert="onQuickInsert"
        @jump="onQuickJump"
        @update:takeover="onTakeoverUpdate"
        @close="sidebarTab = ''"
      />
    </div>

    <!-- 右键菜单：复制 / 粘贴 / 全选 -->
    <div v-if="menuVisible" class="ctx-mask" @click="closeMenu" @contextmenu.prevent="closeMenu"></div>
    <div
      v-if="menuVisible"
      ref="menuEl"
      class="ctx-menu"
      :class="{ready: menuReady}"
      :style="{left: menuPos.x + 'px', top: menuPos.y + 'px'}"
    >
      <div class="ctx-item" :class="{disabled: !hasSelection}" @click="onMenuCopy">
        <el-icon><CopyDocument /></el-icon>复制
        <span class="ctx-hint">Ctrl+Shift+C</span>
      </div>
      <div class="ctx-item" @click="onMenuPaste">
        <el-icon><DocumentCopy /></el-icon>粘贴
        <span class="ctx-hint">Ctrl+V</span>
      </div>
      <div class="ctx-item" @click="onMenuSelectAll">
        <el-icon><Select /></el-icon>全选屏幕内容
      </div>
    </div>

    <!-- 标签页右键菜单：关闭当前 / 关闭左侧 / 关闭右侧 / 关闭全部 -->
    <div v-if="tabMenuVisible" class="ctx-mask" @click="closeTabMenu" @contextmenu.prevent="closeTabMenu"></div>
    <div
      v-if="tabMenuVisible"
      ref="tabMenuEl"
      class="ctx-menu"
      :class="{ready: tabMenuReady}"
      :style="{left: tabMenuPos.x + 'px', top: tabMenuPos.y + 'px'}"
    >
      <div class="ctx-item" :class="{disabled: tabMenuBusy}" @click="!tabMenuBusy && onTabMenuCloseSelf()">
        <el-icon><Close /></el-icon>关闭本窗口
      </div>
      <div class="ctx-item" :class="{disabled: tabMenuIndex <= 0}" @click="tabMenuIndex > 0 && onTabMenuCloseLeft()">
        <el-icon><DArrowLeft /></el-icon>关闭左侧窗口
      </div>
      <div class="ctx-item" :class="{disabled: tabMenuIndex < 0 || tabMenuIndex >= tabs.length - 1}" @click="tabMenuIndex >= 0 && tabMenuIndex < tabs.length - 1 && onTabMenuCloseRight()">
        <el-icon><DArrowRight /></el-icon>关闭右侧窗口
      </div>
      <div class="ctx-item" :class="{disabled: !tabs.length}" @click="tabs.length && onTabMenuCloseAll()">
        <el-icon><CircleClose /></el-icon>关闭全部窗口
      </div>
    </div>

    <el-dialog :close-on-click-modal="false" :close-on-press-escape="false"
      v-model="dialogVisible"
      title="新建终端"
      width="min(630px,95vw)"
      append-to-body
      @closed="closeMenu"
    >
      <el-radio-group v-model="dialogMode" size="small" class="dialog-mode-tabs">
        <el-radio-button value="single">连接单台服务器</el-radio-button>
        <el-radio-button value="group">打开整组服务器</el-radio-button>
      </el-radio-group>

      <div v-if="dialogMode === 'single'" class="dialog-body">
        <GroupedServerSelect v-model="selectedServer" placeholder="选择服务器" style="width: 100%" :servers="servers" />
      </div>

      <div v-else class="dialog-body">
        <el-select v-model="selectedGroup" placeholder="选择服务器分组" style="width: 100%">
          <el-option v-for="g in groupOptions" :key="g.id" :label="`${g.name} (${g.servers.length} 台)`" :value="g.id">
            <span class="grp-opt">
              <i class="grp-dot" :style="{background: g.color || 'var(--blue)'}" />
              <span>{{ g.name }}</span>
              <span class="grp-count">{{ g.servers.length }} 台</span>
            </span>
          </el-option>
        </el-select>
        <div v-if="currentGroupOption" class="grp-preview">
          <div class="grp-preview-tip">将一次性打开以下 {{ currentGroupOption.servers.length }} 台服务器终端：</div>
          <div class="grp-preview-tags">
            <el-tag v-for="sv in currentGroupOption.servers" :key="sv.id" size="small" effect="plain">
              {{ sv.name }} ({{ sv.host }})
            </el-tag>
          </div>
        </div>
      </div>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAdd">
          {{ dialogMode === 'group' && currentGroupOption ? `打开整组 (${currentGroupOption.servers.length} 台)` : '连接' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.terminal-page {
  /* 标签栏统一高度：标签、加号按钮、空态下都取同一个值 */
  --tabbar-h: 34px;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--terminal-bg);
  position: relative;
}
.term-tabbar {
  display: flex;
  align-items: stretch;
  background: var(--panel-2);
  border-bottom: 1px solid var(--line);
  /* 固定标签栏高度：没有标签时（.term-tabs 内容为空）也不会被压成只有 + 的高度 */
  height: var(--tabbar-h);
  flex: 0 0 auto;
}
.term-tabs {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: stretch;
  height: var(--tabbar-h);
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: thin;
}
.term-tabs::-webkit-scrollbar { height: 4px; }
.term-tabs::-webkit-scrollbar-thumb { background: var(--sel-thumb); border-radius: 999px; }
.term-tab {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 14px;
  height: var(--tabbar-h);
  box-sizing: border-box;
  cursor: pointer;
  color: var(--ink-2);
  border-right: 1px solid var(--line);
  user-select: none;
  flex: 0 0 auto;
  transition: background-color .2s ease, color .2s ease;
}
.term-tab:hover {
  color: var(--ink);
}
.term-tab.active {
  /* 与未选中标签保持同底色（不再用终端深色底），
     选中态只靠顶部的高亮色条区分，浅色主题下不再出现“黑底灰字” */
  background: var(--panel-2);
  color: var(--ink);
}
.term-tab.active::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: var(--blue);
}
.term-tab .tab-title { font-size: 13px; max-width: 160px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.term-tab .tab-close:hover { color: var(--red); }
.term-tab .tab-off { color: var(--red); }
/* 接管中：非当前标签与新建/关闭按钮都置灰，明确"现在不能切" */
.term-tab.locked {
  opacity: .45;
  cursor: not-allowed;
}
.term-tab .tab-close.disabled {
  opacity: .4;
  pointer-events: none;
}
.tab-add.disabled {
  opacity: .4;
  pointer-events: none;
}

/* 新建按钮不单独占行：紧跟在最后一个标签右侧；标签过多被挤出时自动贴在最右 */
.tab-add {
  flex: 0 0 auto;
  width: 34px;
  height: var(--tabbar-h);
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--ink-3);
  cursor: pointer;
  border-right: 1px solid var(--line);
  transition: background-color .2s ease, color .2s ease;
}
.tab-add:hover {
  background: var(--hover-bg);
  color: var(--blue);
}
/* 终端区 + 右侧快捷面板 */
.term-main {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  align-items: stretch;
}
.term-body {
  flex: 1 1 auto;
  position: relative;
  min-height: 0;
}
/* 悬浮在终端右上角：同步自定义行列栏（>4窗） + 缩放胶囊，不参与布局 */
.terminal-controls {
  position: absolute;
  top: 8px;
  right: 18px;
  z-index: 7;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  user-select: none;
}
.sync-grid-form {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 26px;
  padding: 2px 7px;
  border: 1px solid color-mix(in srgb, var(--terminal-fg) 24%, transparent);
  border-radius: 7px;
  background: var(--terminal-bg);
  color: var(--terminal-fg);
  box-shadow: 0 2px 8px #0003;
  font: 11px/1 Consolas, monospace;
}
.sync-dim {
  display: inline-flex;
  align-items: center;
  gap: 3px;
}
.sync-dim input {
  width: 30px;
  height: 19px;
  padding: 0 2px;
  border: 1px solid color-mix(in srgb, var(--terminal-fg) 28%, transparent);
  border-radius: 4px;
  background: color-mix(in srgb, var(--terminal-fg) 8%, var(--terminal-bg));
  color: var(--terminal-fg);
  font: 11px/1 Consolas, monospace;
  text-align: center;
  outline: none;
}
.sync-dim input:focus {
  border-color: var(--terminal-accent);
}
.sync-dim input::-webkit-inner-spin-button,
.sync-dim input::-webkit-outer-spin-button {
  -webkit-appearance: none;
  margin: 0;
}
.sync-x {
  opacity: 0.65;
}
.terminal-zoom {
  display: inline-flex;
  align-items: center;
  height: 26px;
  padding: 2px;
  border: 1px solid color-mix(in srgb, var(--terminal-fg) 24%, transparent);
  border-radius: 7px;
  background: var(--terminal-bg);
  color: var(--terminal-fg);
  box-shadow: 0 2px 8px #0003;
  font: 11px/1 Consolas, monospace;
  user-select: none;
}
.terminal-zoom span { min-width: 40px; text-align: center; font-variant-numeric: tabular-nums; }
.terminal-zoom button {
  display: grid;
  place-items: center;
  width: 22px;
  height: 20px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: inherit;
  font: 15px/1 Consolas, monospace;
  cursor: pointer;
}
.terminal-zoom button:hover:not(:disabled) {
  background: color-mix(in srgb, var(--terminal-accent) 22%, var(--terminal-bg));
  color: var(--terminal-fg);
}
.terminal-zoom button:focus-visible { outline: 2px solid var(--terminal-accent); outline-offset: 1px; }
.terminal-zoom button:disabled { opacity: .35; cursor: default; }
/* 接管状态与停止按钮留在缩放控件左侧，避免互相遮挡。 */
.term-body.takeover .tk-badge { right: 122px; }

/* AI 完全接管：贴边内发光（见 .tk-glow + .tk-svg），全部是覆盖层，
   不改终端尺寸、不影响页面结构。这一圈细边是"基准线"：即使动画被禁用也一眼能看出。 */
.term-body.takeover {
  box-shadow: inset 0 0 0 1px var(--blue);
}

/* ---- AI 接管的覆盖层 ---- */
.tk-overlay {
  position: absolute;
  inset: 0;
  z-index: 6;
  pointer-events: none; /* 默认穿透：终端照常可用（暂停时键盘是放行的） */
}
/* 内发光 + 呼吸：只做"周围一圈"，宽度用 --tk-ring-w / --tk-halo-w 控制。
   armed（已选中完全接管、还没开跑）：细圈 + 慢呼吸，安静地提示"随时会被接管"；
   active（AI 正在操控）：整圈加强。四条线性渐变拼出每边一条，宽度可控、转角自然。
   贴边那一档用**不透明霓虹色**（--tk-glow-edge）渐隐，所以颜色够深、够明显。 */
.tk-glow {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  --tk-ring-w: 14px;
  --tk-halo-w: 30px;
  background:
    linear-gradient(to bottom, var(--tk-glow-edge), transparent var(--tk-ring-w)) top left / 100% var(--tk-ring-w) no-repeat,
    linear-gradient(to top, var(--tk-glow-edge), transparent var(--tk-ring-w)) bottom left / 100% var(--tk-ring-w) no-repeat,
    linear-gradient(to right, var(--tk-glow-edge), transparent var(--tk-ring-w)) top left / var(--tk-ring-w) 100% no-repeat,
    linear-gradient(to left, var(--tk-glow-edge), transparent var(--tk-ring-w)) top right / var(--tk-ring-w) 100% no-repeat,
    linear-gradient(to bottom, var(--tk-glow-halo), transparent var(--tk-halo-w)) top left / 100% var(--tk-halo-w) no-repeat,
    linear-gradient(to top, var(--tk-glow-halo), transparent var(--tk-halo-w)) bottom left / 100% var(--tk-halo-w) no-repeat,
    linear-gradient(to right, var(--tk-glow-halo), transparent var(--tk-halo-w)) top left / var(--tk-halo-w) 100% no-repeat,
    linear-gradient(to left, var(--tk-glow-halo), transparent var(--tk-halo-w)) top right / var(--tk-halo-w) 100% no-repeat;
  animation: tk-breathe var(--tk-breathe, 2.2s) ease-in-out infinite;
}
/* armed：只有细细一圈，呼吸也放缓 */
.tk-overlay.armed .tk-glow {
  --tk-ring-w: 5px;
  --tk-halo-w: 12px;
  animation-duration: calc(var(--tk-breathe, 2.2s) * 1.6);
}
/* 呼吸幅度由各主题的 --tk-low 决定（浅色主题压得更低 → 闪得更明显） */
@keyframes tk-breathe {
  0%, 100% { opacity: var(--tk-low, .22); }
  50% { opacity: 1; }
}

/* ---- 常驻科技 HUD：四角括号 + 边缘刻度 + 扫描线 + 角落读数 ---- */
.tk-hud {
  position: absolute;
  inset: 0;
  z-index: 3;
  pointer-events: none;
  animation: tk-hud-in .45s ease-out both;
}
@keyframes tk-hud-in {
  from { opacity: 0; }
  to { opacity: 1; }
}
/* 四角 L 形括号：整个 HUD 的"骨架"，做得夸张一点（56px、3px 粗）
   —— 外圈粗线 + 内圈细线 + 角上菱形，三层叠出机械感 */
.tk-corner {
  position: absolute;
  width: 56px;
  height: 56px;
  border: 0 solid var(--tk-a1);
  filter: drop-shadow(0 0 10px var(--tk-glow-halo));
  animation: tk-hud-breathe var(--tk-breathe, 2.2s) ease-in-out infinite;
}
.tk-corner::before {
  content: '';
  position: absolute;
  width: 26px;
  height: 26px;
  border: 0 solid var(--tk-a2);
  opacity: .9;
}
.tk-corner::after {
  content: '';
  position: absolute;
  width: 8px;
  height: 8px;
  background: var(--tk-a1);
  box-shadow: 0 0 12px var(--tk-a1);
  transform: rotate(45deg);
}
.tk-corner.tl { top: 10px; left: 10px; border-top-width: 3px; border-left-width: 3px; }
.tk-corner.tl::before { top: 9px; left: 9px; border-top-width: 1px; border-left-width: 1px; }
.tk-corner.tl::after { top: -4px; left: -4px; }
.tk-corner.tr { top: 10px; right: 10px; border-top-width: 3px; border-right-width: 3px; }
.tk-corner.tr::before { top: 9px; right: 9px; border-top-width: 1px; border-right-width: 1px; }
.tk-corner.tr::after { top: -4px; right: -4px; }
.tk-corner.bl { bottom: 10px; left: 10px; border-bottom-width: 3px; border-left-width: 3px; }
.tk-corner.bl::before { bottom: 9px; left: 9px; border-bottom-width: 1px; border-left-width: 1px; }
.tk-corner.bl::after { bottom: -4px; left: -4px; }
.tk-corner.br { bottom: 10px; right: 10px; border-bottom-width: 3px; border-right-width: 3px; }
.tk-corner.br::before { bottom: 9px; right: 9px; border-bottom-width: 1px; border-right-width: 1px; }
.tk-corner.br::after { bottom: -4px; right: -4px; }
@keyframes tk-hud-breathe {
  0%, 100% { opacity: var(--tk-hud-low, .5); }
  50% { opacity: 1; }
}
/* 对角能量楔：左上 / 右下各一片，把"被包围"的感觉做大 */
.tk-wedge {
  position: absolute;
  width: 170px;
  height: 170px;
  pointer-events: none;
  opacity: .5;
  animation: tk-hud-breathe var(--tk-breathe, 2.2s) ease-in-out infinite;
}
.tk-wedge.tl {
  top: 0;
  left: 0;
  background: linear-gradient(135deg, var(--tk-glow-halo), transparent 66%);
  clip-path: polygon(0 0, 100% 0, 0 100%);
}
.tk-wedge.br {
  bottom: 0;
  right: 0;
  background: linear-gradient(315deg, var(--tk-glow-halo), transparent 66%);
  clip-path: polygon(100% 100%, 100% 0, 0 100%);
}
/* armed 状态安静一些：不要扫描线、不要能量楔、不要跑动的光 */
.tk-overlay.armed .tk-wedge { display: none; }
/* 上/下边缘的数据刻度，缓慢横向流动 */
.tk-ticks {
  position: absolute;
  left: 0;
  right: 0;
  height: 7px;
  opacity: .5;
  background-image: repeating-linear-gradient(90deg, var(--tk-a1) 0 2px, transparent 2px 14px);
  animation: tk-ticks-run 6s linear infinite;
}
.tk-ticks.top {
  top: 0;
  -webkit-mask-image: linear-gradient(to bottom, #000, transparent);
  mask-image: linear-gradient(to bottom, #000, transparent);
}
.tk-ticks.bottom {
  bottom: 0;
  -webkit-mask-image: linear-gradient(to top, #000, transparent);
  mask-image: linear-gradient(to top, #000, transparent);
}
@keyframes tk-ticks-run {
  to { background-position-x: 14px; }
}
/* 缓慢扫过整个终端的光带（像扫描仪） */
.tk-scanline {
  position: absolute;
  left: 0;
  right: 0;
  top: -30px;
  height: 30px;
  border-bottom: 2px solid var(--tk-a1);
  background: linear-gradient(to bottom, transparent, var(--tk-glow-halo) 70%, var(--tk-a1));
  animation: tk-scan 4.5s cubic-bezier(.45, 0, .55, 1) infinite;
}
@keyframes tk-scan {
  0% { top: -30px; opacity: 0; }
  12% { opacity: .9; }
  88% { opacity: .9; }
  100% { top: 100%; opacity: 0; }
}
/* 角落读数：放大加粗，做得像仪表面板上的状态字 */
.tk-hud-text {
  position: absolute;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-family: ui-monospace, Consolas, monospace;
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 3.5px;
  color: var(--tk-a1);
  opacity: .92;
  text-shadow: 0 0 10px var(--tk-glow-halo), 0 0 26px var(--tk-glow-halo);
  white-space: nowrap;
}
.tk-hud-text b {
  font-weight: 800;
  color: #fff;
  text-shadow: 0 0 10px var(--tk-a1), 0 0 30px var(--tk-glow-halo);
}
.tk-hud-text.tl { left: 78px; top: 22px; }
.tk-hud-text.br { right: 78px; bottom: 22px; }
/* 电量条：三格小刻度，呼吸式闪烁 */
.tk-pow {
  width: 18px;
  height: 12px;
  background-image: repeating-linear-gradient(90deg, var(--tk-a2) 0 4px, transparent 4px 7px);
  animation: tk-hud-breathe 1.1s ease-in-out infinite;
}
.tk-cursor {
  width: 7px;
  height: 13px;
  background: var(--tk-a2);
  box-shadow: 0 0 10px var(--tk-a2);
  animation: tk-blink .9s steps(1, end) infinite;
}
@keyframes tk-blink {
  50% { opacity: 0; }
}

/* ---- 开大动画：接管触发瞬间播一次（约 3.6s，比上一版慢，让人看清） ---- */
.tk-cast {
  position: absolute;
  inset: 0;
  z-index: 4;
  pointer-events: none;
  display: flex;
  align-items: center;
  justify-content: center;
}
/* 白青径向闪光 */
.tk-flash {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at 50% 50%,
    rgba(255, 255, 255, .95),
    var(--tk-glow-halo) 40%,
    transparent 76%);
  animation: tk-flash .6s ease-out both;
}
@keyframes tk-flash {
  from { opacity: 1; }
  to { opacity: 0; }
}
/* 冲击环：从略小扩到略大并消散，两枚错开（主色 + 副色） */
.tk-ring {
  position: absolute;
  inset: 0;
  border: 3px solid var(--tk-a1);
  border-radius: 14px;
  box-shadow: 0 0 40px var(--tk-glow-halo), inset 0 0 40px var(--tk-glow-halo);
  animation: tk-ring-out 1.6s cubic-bezier(.18, .72, .22, 1) both;
}
.tk-ring.r2 {
  border-color: var(--tk-a2);
  animation-delay: .3s;
}
@keyframes tk-ring-out {
  from { transform: scale(.84); opacity: 1; }
  to { transform: scale(1.08); opacity: 0; }
}
/* 从上到下扫过一道能量带 */
.tk-sweep {
  position: absolute;
  left: 0;
  right: 0;
  top: -40%;
  height: 40%;
  background: linear-gradient(to bottom, transparent, var(--tk-glow-halo) 76%, var(--tk-a1));
  animation: tk-sweep 1.5s cubic-bezier(.3, 0, .7, 1) both;
}
@keyframes tk-sweep {
  from { top: -40%; opacity: .3; }
  to { top: 110%; opacity: 1; }
}
/* 瞬时故障条：横向撕裂几下（老式 CRT / 开机自检的味道） */
.tk-glitch {
  position: absolute;
  left: 0;
  right: 0;
  height: 3px;
  background: var(--tk-a1);
  mix-blend-mode: screen;
  animation: tk-glitch .7s steps(2, end) both;
}
.tk-glitch.g1 { top: 22%; animation-delay: .35s; }
.tk-glitch.g2 { top: 55%; background: var(--tk-a2); animation-delay: .5s; }
.tk-glitch.g3 { top: 78%; animation-delay: .65s; }
@keyframes tk-glitch {
  0% { transform: translateX(-6%) scaleY(1); opacity: .9; }
  40% { transform: translateX(5%) scaleY(2.6); opacity: .65; }
  70% { transform: translateX(-2%) scaleY(1); opacity: .35; }
  100% { transform: translateX(0) scaleY(1); opacity: 0; }
}
.tk-svg {
  position: absolute;
  inset: 0;
  z-index: 2;
  width: 100%;
  height: 100%;
  display: block;
}
.tk-svg rect {
  fill: none;
  stroke-width: 2;
  rx: 10px;
  x: 1px;
  y: 1px;
  width: calc(100% - 2px);
  height: calc(100% - 2px);
  /* 亮段 + 长间隔 = 周期 2140；dashoffset 正好走一个周期，循环无跳变。
     光沿矩形路径跑（而不是旋转一层边框，那样会变成"方框在屏幕上转"）。 */
  stroke-dasharray: 130 2010;
  animation: tk-run 3.6s linear infinite;
}
.tk-l0 {
  /* 边框晕：比亮段更宽更淡，让"跑动的光"有发光感 */
  stroke: var(--tk-a1);
  stroke-width: 9;
  opacity: .28;
  animation: tk-run 3.6s linear infinite, tk-breathe var(--tk-breathe, 2.2s) ease-in-out infinite;
}
.tk-l1 { stroke: var(--tk-a1); }
.tk-l2 { stroke: var(--tk-a2); animation-delay: -1.8s; }
.tk-svg rect {
  filter: drop-shadow(0 0 6px var(--tk-glow-halo));
}
@keyframes tk-run {
  from { stroke-dashoffset: 2140; }
  to { stroke-dashoffset: 0; }
}

/* ---- 中央提示：打字机 + 副标题 + 扫描条 ---- */
.tk-announce {
  position: relative;
  padding: 22px 34px 16px;
  border-radius: 16px;
  text-align: center;
  max-width: min(760px, 86%);
  background: radial-gradient(ellipse at center,
    rgba(4, 8, 16, .9),
    rgba(4, 8, 16, .55) 72%,
    transparent);
  -webkit-backdrop-filter: blur(2px);
  backdrop-filter: blur(2px);
  animation: tk-announce 3.6s ease-out both;
}
@keyframes tk-announce {
  0% { opacity: 0; transform: translateY(10px) scale(.95); }
  9% { opacity: 1; transform: translateY(0) scale(1); }
  76% { opacity: 1; transform: translateY(0) scale(1); }
  100% { opacity: 0; transform: translateY(-8px) scale(1.02); }
}
.tk-announce-main {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: clamp(20px, 2.6vw, 34px);
  font-weight: 800;
  letter-spacing: 6px;
  color: #fff;
  min-height: 1.3em;
  text-shadow: 0 0 12px var(--tk-a1), 0 0 34px var(--tk-glow-halo), 0 0 70px var(--tk-glow-halo);
}
.tk-announce-caret {
  display: inline-block;
  width: .46em;
  height: 1em;
  margin-left: 8px;
  background: var(--tk-a1);
  box-shadow: 0 0 14px var(--tk-a1);
  animation: tk-blink .7s steps(1, end) infinite;
}
.tk-announce-sub {
  margin-top: 10px;
  min-height: 1.3em;
  font-family: ui-monospace, Consolas, monospace;
  font-size: clamp(10px, 1.05vw, 14px);
  letter-spacing: 3.5px;
  color: var(--tk-a2);
  text-shadow: 0 0 12px var(--tk-a2);
}
.tk-announce-bar {
  position: relative;
  height: 2px;
  width: min(440px, 72%);
  margin: 16px auto 0;
  overflow: hidden;
  background: rgba(255, 255, 255, .14);
}
.tk-announce-bar i {
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, transparent, var(--tk-a1), var(--tk-a2), transparent);
  animation: tk-bar-sweep 1.3s cubic-bezier(.4, 0, .6, 1) infinite;
}
@keyframes tk-bar-sweep {
  from { transform: translateX(-100%); }
  to { transform: translateX(100%); }
}

/* 常驻徽标：右上角，让开 HUD 的角括号 */
.tk-badge {
  position: absolute;
  top: 8px;
  right: 40px;
  pointer-events: auto;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 22px;
  padding: 0 7px;
  border-radius: 999px;
  background: var(--card);
  border: 1px solid var(--red);
  color: var(--ink);
  font-size: 11px;
  box-shadow: var(--card-shadow);
  opacity: .94;
}
.tk-pulse {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--red);
  animation: breathe 1.6s ease-in-out infinite;
}
.tk-round {
  color: var(--ink-3);
}
.tk-stop {
  border: none;
  background: transparent;
  color: var(--red);
  font-family: inherit;
  font-size: 11px;
  cursor: pointer;
  padding: 0 2px;
}
.tk-stop:hover {
  text-decoration: underline;
}

/* 需要用户处理时的提示条（暂停）：居中在顶部，覆盖一层薄底 */
.tk-alert {
  position: absolute;
  top: 6px;
  left: 50%;
  transform: translateX(-50%);
  pointer-events: auto;
  max-width: min(720px, 88%);
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: 10px;
  background: var(--yellow-soft);
  border: 1px solid var(--yellow);
  box-shadow: var(--card-shadow);
  flex-wrap: wrap;
}
.tk-alert.altscreen {
  background: var(--blue-soft);
  border-color: var(--blue);
}
.tk-alert-title {
  font-size: 12px;
  font-weight: 700;
  color: var(--ink);
  flex: 0 0 auto;
}
.tk-alert-msg {
  flex: 1 1 200px;
  min-width: 0;
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--ink-2);
}
.tk-alert-actions {
  flex: 0 0 auto;
  margin-left: auto;
  display: flex;
  gap: 4px;
}

/* 尊重"减少动效"：关掉流动、呼吸、扫描与开大动画，
   但内发光、四角括号与读数仍保留（照样一眼看得出被接管） */
@media (prefers-reduced-motion: reduce) {
  .tk-svg rect { animation: none; }
  .tk-glow { animation: none; opacity: .85; }
  .tk-pulse { animation: none; }
  .tk-hud { animation: none; }
  .tk-corner,
  .tk-ticks,
  .tk-scanline,
  .tk-cursor { animation: none; }
  .tk-cast { display: none; }
}

/* 折叠时右侧的竖排展开按钮（多个，像编译器的侧边面板） */
.sidebar-rail {
  flex: 0 0 auto;
  width: 28px;
  display: flex;
  flex-direction: column;
  border-left: 1px solid var(--line);
  background: var(--panel-2);
}
.rail-btn {
  position: relative;
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: none;
  border-bottom: 1px solid var(--line);
  background: transparent;
  color: var(--ink-3);
  font-family: inherit;
  font-size: 11px;
  cursor: pointer;
  transition: background-color .2s ease, color .2s ease;
}
.rail-btn:last-child {
  border-bottom: none;
}
.rail-btn:hover {
  background: var(--hover-bg);
  color: var(--blue-deep);
}
.rail-btn.danger {
  color: var(--red);
}
.rail-text {
  writing-mode: vertical-rl;
  letter-spacing: 2px;
  user-select: none;
}
.rail-dot {
  position: absolute;
  top: 8px;
  right: 6px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--red);
  animation: breathe 1.6s ease-in-out infinite;
}
.rail-dot.paused {
  background: var(--yellow);
}

/* ---- AI 接管时的旧横幅样式已由 .tk-* 覆盖层取代 ---- */
/* 单窗口模式：叠层，只显示激活的那个。
   用 opacity + pointer-events 而不是 display:none / visibility:hidden ——
   后两者会让「未激活」终端的 textarea 无法获得焦点（浏览器不允许聚焦不可见元素），
   于是点击切换时焦点会停在旧窗口上，表现为"高亮切了但输入还在旧窗口"。
   opacity: 0 的元素仍可聚焦，同时保留了布局尺寸，fit() 也能测到正确宽高。 */
.term-pane {
  position: absolute;
  inset: 0;
  opacity: 0;
  pointer-events: none;
}
.term-pane.active {
  opacity: 1;
  pointer-events: auto;
}

/* 同步模式：默认 2×2 网格；超过 4 个终端时可由右上角悬浮控件自定义行列，
   超出可视区时外层出现滚动条，而不是把格子压小 */
.term-body.sync {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-auto-rows: calc(50% - 4px);
  gap: 8px;
  padding: 8px;
  overflow-y: auto;
  overflow-x: hidden;
}
.term-body.sync.custom-grid {
  grid-template-columns: repeat(var(--sync-cols, 2), minmax(0, 1fr));
  grid-auto-rows: calc((100% - (var(--sync-rows, 2) - 1) * 8px) / var(--sync-rows, 2));
}
.term-body.sync .term-pane {
  position: relative;
  inset: auto;
  display: flex;
  flex-direction: column;
  opacity: 1;
  pointer-events: auto;
  min-width: 0;
  min-height: 0;
  border: 1px solid var(--line);
  border-top: 3px solid var(--cell-accent, var(--line));
  border-radius: 10px;
  overflow: hidden;
  background: var(--terminal-bg);
}
/* 激活格：加粗描边并使用主题主色（浅色/深色/赛博三套主题自动适配） */
.term-body.sync .term-pane.active {
  border-color: var(--blue);
  border-left-width: 3px;
  border-right-width: 3px;
  border-bottom-width: 3px;
}
/* 真正持有键盘焦点的格子：颜色加深一档 + 标题栏文字加重，不做发光 */
.term-body.sync .term-pane.focused {
  border-color: var(--blue-deep);
}
.term-body.sync .term-pane.focused .pane-head {
  color: var(--blue-deep);
}

/* 格子标题栏：标题 + 序号 + 状态，占固定高度（终端高度由 flex 自动扣除） */
.pane-head {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 0 0 auto;
  height: 22px;
  padding: 0 8px;
  font-size: 11px;
  color: var(--ink-3);
  background: var(--panel-2);
  border-bottom: 1px solid var(--line);
  overflow: hidden;
  white-space: nowrap;
}
.pane-no {
  flex: 0 0 auto;
  min-width: 14px;
  height: 14px;
  line-height: 14px;
  text-align: center;
  border-radius: 4px;
  font-weight: 700;
  color: var(--card);
  background: var(--cell-accent, var(--ink-3));
}
.pane-name {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--ink-2);
}
.pane-state { flex: 0 0 auto; display: inline-flex; align-items: center; gap: 4px; }
.pane-state.on { color: var(--green); font-weight: 600; }
.pane-state.off { color: var(--red); }
.pane-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  animation: breathe 2.4s ease-in-out infinite;
}
/* 终端容器：同步模式下由 flex 占据标题栏之外的全部高度（fit 依据它的尺寸计算行列） */
.term-body.sync .term-container {
  flex: 1 1 auto;
  min-height: 0;
}
.term-container {
  width: 100%;
  height: 100%;
  padding: 4px;
}
.term-empty {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 侧栏展开后的宽度（收起时显示的是 .sidebar-rail） */
.sidebar {
  flex: 0 0 auto;
  width: 320px;
}
@media (min-width: 1400px) {
  .sidebar { width: 360px; }
}

/* 右键菜单 */
.ctx-mask {
  position: fixed;
  inset: 0;
  z-index: 2000;
}
.ctx-menu {
  position: fixed;
  z-index: 2001;
  min-width: 190px;
  padding: 4px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 10px;
  box-shadow: var(--el-box-shadow, 0 8px 24px rgba(0, 0, 0, .18));
  /* 定位测量完成前先不可见：避免菜单先在光标处出现、再跳到边界内 */
  visibility: hidden;
}
.ctx-menu.ready { visibility: visible; }
.ctx-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  font-size: 13px;
  color: var(--ink);
  border-radius: 7px;
  cursor: pointer;
  transition: background-color .15s ease;
}
.ctx-item:hover { background: var(--hover-bg); }
.ctx-item.disabled {
  color: var(--ink-3);
  cursor: not-allowed;
}
.ctx-item.disabled:hover { background: transparent; }
.ctx-hint {
  margin-left: auto;
  font-size: 11px;
  color: var(--ink-3);
}
.dialog-mode-tabs {
  margin-bottom: 14px;
}
.dialog-body {
  min-height: 44px;
}
.grp-opt {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
.grp-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}
.grp-count {
  margin-left: auto;
  font-size: 12px;
  color: var(--ink-3);
}
.grp-preview {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--panel-2);
  border: 1px solid var(--line);
}
.grp-preview-tip {
  font-size: 12px;
  color: var(--ink-2);
  margin-bottom: 8px;
}
.grp-preview-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 150px;
  overflow-y: auto;
}
</style>
