<script setup>
import {backgroundStyle} from '@/utils/background'
import {themeState} from '@/theme'
import ForwardCenter from "@/components/ForwardCenter.vue"
import TransferCenter from "@/components/TransferCenter.vue"
import GeminiBackdrop from "@/components/GeminiBackdrop.vue"
import GeminiCompanion from "@/components/GeminiCompanion.vue"
import {computed, ref, watch, onMounted, onBeforeUnmount} from 'vue'
import {scheduleUpdateChecks} from '@/utils/updates'
import {useRoute,useRouter} from 'vue-router'
import {ElMessage, ElNotification} from 'element-plus'
import {modal} from '@/utils/modal'
import {useBatchStore} from '@/store/batch'
import {useAppStore} from '@/store'

const route = useRoute()
const router = useRouter()
let stopUpdates, updateNotice
const collapsed = ref(false)
watch(() => themeState.name, name => window.go?.main?.App?.SetAlertTheme(name), {immediate:true})
const batchStore = useBatchStore()
const appStore = useAppStore()

// 需要保活的页面（按组件名匹配，名字由页面里的 defineOptions 声明）
// 只有 SSH 终端页需要：切走后会话与窗口状态继续保留，切回来即原样恢复。
const KEEP_ALIVE = ['TerminalPage', 'OpsPage']

// 批量任务的进度事件在这里统一监听：即使用户切到其他页面，
// 上传/执行进度也会持续记录，回到批量操作页不会出现状态断档
onMounted(() => {
  batchStore.bindEvents()
  stopUpdates = scheduleUpdateChecks(tag => {
    updateNotice = ElNotification({
      title: '发现新版本 ' + tag,
      message: '请前往「设置 → 版本与更新」下载。点击此处打开。',
      position: 'bottom-right', duration: 8000, type: 'info',
      onClick: () => {
        router.push({path:'/settings', query:{tab:'updates', version:tag}})
        updateNotice?.close()
      }
    })
  })
})
onBeforeUnmount(() => {
  stopUpdates?.()
  updateNotice?.close()
  batchStore.unbindEvents()
})

// 服务管理页暂未定型，先隐藏菜单入口（路由与页面保留，想清楚后把这一行加回来即可）
const menus = [
  {path: '/dashboard', title: '总览', icon: 'Odometer'},
  {path: '/servers', title: '服务器列表', icon: 'Connection'},
  {path: '/monitor', title: '实时监控', icon: 'DataLine'},
  {path: '/terminal', title: 'SSH 终端', icon: 'Monitor'},
  {path: '/files', title: '文件管理', icon: 'Folder'},
  {path: '/containers', title: '容器管理', icon: 'Box'},
  {path: '/batch', title: '批量操作', icon: 'Upload'},
  {path: '/forwards', title: 'SSH 隧道', icon: 'Connection'},
  {path: '/alerts', title: '监测报警', icon: 'Bell'},
  {path: '/ops', title: '运维工具', icon: 'DataAnalysis'},
  {path: '/groups', title: '分组管理', icon: 'FolderOpened'},
  {path: '/presets', title: '预设管理', icon: 'Collection'},
  {path: '/settings', title: '设置', icon: 'Tools'}
]

// 子路由（如 /batch/upload）也要高亮对应的父级菜单
const activeMenu = computed(() => route.path)
const currentTitle = computed(() => route.meta.title || 'Xx1ServerManager2')
const asideWidth = computed(() => (
  collapsed.value ? '64px'
    : themeState.name === 'gemini' ? 'clamp(192px, 18.5vw, 240px)'
      : themeState.name === 'sakura' ? 'clamp(158px, 18vw, 234px)'
        : '200px'
))

const poses = ['idle', 'work', 'done']
const pose = ref(0)
watch(() => themeState.name === 'sakura' && !collapsed.value, (visible, _, cleanup) => {
  if (!visible) return
  const timer = setInterval(() => {
    pose.value = (pose.value + 1 + Math.floor(Math.random() * (poses.length - 1))) % poses.length
  }, 7000)
  cleanup(() => clearInterval(timer))
}, {immediate:true})

function toggleCollapse() {
  collapsed.value = !collapsed.value
}

// lock 锁定：清掉内存密钥、关闭监控与所有 SSH 会话。
// 已设置主密码时解锁要重新输密码，值得先确认一次；未设置主密码时锁定只是遮挡，直接执行。
async function lock() {
  if (appStore.masterPasswordSet) {
    try {
      await modal.confirm(
        '锁定后需要重新输入主密码才能解锁，监控、终端与文件管理会话会一并关闭（未保存的表单内容会丢失）。',
        '锁定应用',
        {type: 'warning', confirmButtonText: '锁定', cancelButtonText: '取消'}
      )
    } catch (e) {
      return
    }
  }
  try {
    await appStore.lock()
    if (!appStore.masterPasswordSet) ElMessage.success('已锁定，点击一次即可解锁')
  } catch (e) {
    ElMessage.error('锁定失败：' + e)
  }
}
</script>

<template>
  <GeminiBackdrop />
  <el-container class="layout">
    <el-aside :width="asideWidth" class="aside">
      <div class="logo">
        <span v-if="themeState.name === 'sakura'" class="moe-brand-bell" aria-hidden="true" />
        <span v-else-if="themeState.name === 'gemini'" class="gemini-brand-emblem" aria-hidden="true" />
        <h2 v-show="!collapsed">Xx1ServerManager2</h2>
        <span v-show="collapsed && themeState.name !== 'sakura' && themeState.name !== 'gemini'" class="logo-mini" title="Xx1ServerManager2">X2</span>
      </div>
      <el-menu :default-active="activeMenu" router class="menu" :collapse="collapsed" :collapse-transition="false">
        <el-menu-item v-for="m in menus" :key="m.path" :index="m.path" :title="m.title">
          <el-icon><component :is="m.icon" /></el-icon>
          <span>{{ m.title }}</span>
        </el-menu-item>
      </el-menu>
      <div v-if="themeState.name === 'sakura' && !collapsed" class="starling-station"><Transition name="moe-postcard"><span :key="pose" class="moe-postcard" :data-pose="poses[pose]" aria-hidden="true"></span></Transition></div>
      <GeminiCompanion v-else-if="themeState.name === 'gemini'" :aside-collapsed="collapsed" />
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-button text class="collapse-btn" @click="toggleCollapse" :title="collapsed ? '展开菜单' : '折叠菜单'">
            <el-icon><component :is="collapsed ? 'Expand' : 'Fold'" /></el-icon>
          </el-button>
          <div class="header-title">{{ currentTitle }}</div>
        </div>
        <div class="header-right">
          <el-button text @click="lock"
                     :title="appStore.masterPasswordSet ? '锁定：解锁需要重新输入主密码' : '锁定：未设置主密码，点击一次即可解锁'">
            <el-icon><Lock /></el-icon> 锁定
          </el-button>
        </div>
      </el-header>
      <el-main class="main" :style="backgroundStyle">
        <!-- 常驻外壳：给页面根元素提供高度上下文（页面根用 height:100% 撑满可视区），
             它本身不参与过渡，也永远不携带 transform。 -->
        <div class="page-shell">
          <!-- keep-alive 只保活 SSH 终端页：切到其他页面时终端组件不销毁，
               会话、标签、输出、侧栏状态都留在原处，切回来即原样恢复。
               它必须放在 router-view 动态组件的外层、且自身常驻 —— 一旦让它跟着路由
               一起重建（例如塞进带 :key 的包裹 div 里），缓存会随之被销毁，页面照样被卸载。
               过渡只做 opacity：transform（哪怕 translateY(0)）会让元素成为后代
               position:fixed 元素的包含块，弹窗遮罩与终端右键菜单就会按"页面"而不是
               "视口"定位 —— 这正是右键菜单跑到窗口外面的成因，所以这里不再用位移动画。 -->
          <router-view v-slot="{ Component }">
            <transition name="page" mode="out-in">
              <keep-alive :include="KEEP_ALIVE">
                <component :is="Component" />
              </keep-alive>
            </transition>
          </router-view>
        </div>
      </el-main>
      <div class="task-floats">
        <ForwardCenter />
        <TransferCenter v-if="route.path === '/files' || (route.path === '/batch' && batchStore.tab === 'upload')" />
      </div>
    </el-container>
  </el-container>
</template>

<style scoped>
.task-floats {
  position: fixed;
  bottom: 20px;
  right: 24px;
  z-index: 1900;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
  pointer-events: none;
}
.task-floats :deep(.task-float) {
  pointer-events: auto;
  background: var(--card);
  color: var(--blue);
  border: 1px solid var(--line);
  border-radius: 24px;
  padding: 10px 16px;
  box-shadow: var(--card-shadow);
  cursor: pointer;
}
.layout {
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}
.aside {
  background: var(--aside-bg);
  border-right: 1px solid var(--line);
  display: flex;
  flex-direction: column;
  transition: width .25s ease;
  overflow: hidden;
}
.logo {
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.logo h2 {
  font-size: 15px;
  font-weight: 700;
  letter-spacing: .6px;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.logo-mini {
  font-size: 15px;
  font-weight: 700;
  color: var(--blue-deep);
  letter-spacing: .5px;
}
.menu {
  border: none;
  flex: 1;
  overflow-y: auto;
  background: transparent;
  padding: 4px 0;
}
.menu :deep(.el-menu-item) {
  position: relative;
  margin: 3px 8px;
  padding-left: 16px !important;
  border-radius: 10px;
  color: var(--ink-2);
  transition: background-color .25s ease, color .25s ease;
}
.menu :deep(.el-menu-item:hover) {
  background: var(--hover-bg);
  color: var(--ink);
}
.menu :deep(.el-menu-item.is-active) {
  background: var(--blue-soft);
  color: var(--blue-deep);
  font-weight: 600;
}
.menu :deep(.el-menu-item.is-active::before) {
  content: '';
  position: absolute;
  left: 5px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 16px;
  border-radius: 999px;
  background: var(--blue);
}
/* 折叠态：菜单项居中显示图标 */
.menu :deep(.el-menu--collapse .el-menu-item) {
  margin: 3px 8px;
  padding: 0 !important;
  justify-content: center;
}
.header {
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;
  background: var(--header-bg);
  border-bottom: 1px solid var(--line);
}
@supports (backdrop-filter: blur(12px)) {
  .header {
    background: var(--header-bg);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
  }
}
.header-left {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.collapse-btn {
  width: 32px;
  height: 32px;
  padding: 0;
  border-radius: 8px;
}
.collapse-btn :deep(.el-icon) {
  font-size: 17px;
}
.collapse-btn:hover {
  background: var(--pink-soft);
}
.header-title {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
  letter-spacing: .3px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.header-title::before {
  content: '';
  width: 3px;
  height: 14px;
  border-radius: 999px;
  background: linear-gradient(180deg, var(--blue), var(--pink));
}
.header-right {
  display: flex;
  align-items: center;
  flex-shrink: 0;
}
.header-right :deep(.el-button:hover) {
  background: var(--pink-soft);
}
.main {
  background: transparent;
  padding: 0;
  overflow-y: auto;
  /* 固定滚动条槽位：页面切换时内容宽度不跳动 */
  scrollbar-gutter: stable;
}

/* 页面过渡：如微风拂过 */
/* 只用 opacity：transform / filter 之类会让元素成为后代 position:fixed 元素的包含块，
   页面内的弹窗遮罩、下拉浮层、终端右键菜单都会改按"页面"定位而错位；
   opacity 只创建层叠上下文，不会改变 fixed 的定位基准，是这里唯一安全的选择。 */
.page-shell {
  /* 让页面根元素（height: 100%）仍能撑满可视区，不因多包一层而塌陷 */
  height: 100%;
}
.page-enter-active,
.page-leave-active {
  transition: opacity .3s ease;
}
.page-enter-from,
.page-leave-to {
  opacity: 0;
}
</style>