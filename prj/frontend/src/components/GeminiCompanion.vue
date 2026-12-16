<script setup>
import {computed, nextTick, onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {useRoute} from 'vue-router'
import {canGeminiAmbientAnimate, canGeminiAnimate, isGeminiTheme} from '@/utils/gemini-motion'
import idleAnim from '@/assets/gemini/idle.webp'
import idleStatic from '@/assets/gemini/idle-static.webp'
import workAnim from '@/assets/gemini/work.webp'
import workStatic from '@/assets/gemini/work-static.webp'
import doneAnim from '@/assets/gemini/done.webp'
import doneStatic from '@/assets/gemini/done-static.webp'

const props = defineProps({
  asideCollapsed: {type: Boolean, default: false}
})

const route = useRoute()

const STORAGE_KEY = 'xx1.gemini.companion.collapsed'
const userCollapsed = ref(localStorage.getItem(STORAGE_KEY) === 'true')
watch(userCollapsed, v => {
  try { localStorage.setItem(STORAGE_KEY, String(v)) } catch (e) { /* ignore */ }
})

const windowHeight = ref(typeof window !== 'undefined' ? window.innerHeight : 900)
const windowWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)
const autoCompact = computed(() => props.asideCollapsed || windowHeight.value < 520)
const isOrb = computed(() => userCollapsed.value || autoCompact.value)

const poses = ['idle', 'work', 'done']
const poseIndex = ref(0)
const currentPose = computed(() => poses[poseIndex.value])

const SPRITES = {
  idle: {anim: idleAnim, static: idleStatic},
  work: {anim: workAnim, static: workStatic},
  done: {anim: doneAnim, static: doneStatic}
}
const spriteSrc = computed(() => {
  const pair = SPRITES[currentPose.value] || SPRITES.idle
  return canGeminiAnimate.value ? pair.anim : pair.static
})

// Honest, charming companion quips — never fabricate server health status
const ROUTE_QUIPS = {
  '/dashboard': '今天想巡视哪颗星呀？✦',
  '/servers':   '选好目标，本小姐来领航✦',
  '/monitor':   '让我看看这些星轨的变化…',
  '/terminal':  '星盘就绪，等你下令喵✦',
  '/files':     '小心点，别把星星拖错地方啦',
  '/containers':'容器星舱整整齐齐的呢✦',
  '/batch':     '批量魔法准备完毕，随时出发',
  '/forwards':  '星桥通道已就位，安全第一喵',
  '/alerts':    '哨兵星灯亮着呢，放心交给本小姐',
  '/ops':       '运维星盘展开，要检查哪一项？',
  '/groups':    '给星星们分好星座更清爽哦✦',
  '/presets':   '常用咒语都收进星典里啦',
  '/settings':  '欢迎来到基米氖的观星台✦'
}
const INTERACT_QUIPS = {
  idle: ['欸？是在叫本小姐吗？✦', '趴在星枕上巡星也很惬意喵~'],
  work: ['敲星盘键盘中…别打扰本小姐施法！', '算力集中！有什么指令交给我吧✦'],
  done: ['哼哼，快夸夸本小姐嘛~ ✦', '今天也元气满满地出发吧✦']
}

const bubbleVisible = ref(false)
const bubbleText = ref(ROUTE_QUIPS['/dashboard'])
const bubbleHovered = ref(false)
let hideTimer = null
let interactCount = 0

function scheduleBubbleHide(ms = 5600) {
  clearTimeout(hideTimer)
  hideTimer = setTimeout(() => {
    if (!bubbleHovered.value) bubbleVisible.value = false
  }, ms)
}

function showBubble(text, ms = 5600) {
  if (isOrb.value || !isGeminiTheme.value) return
  bubbleText.value = text
  bubbleVisible.value = true
  nextTick(updateBubbleRect)
  scheduleBubbleHide(ms)
}

function onMascotClick() {
  poseIndex.value = (poseIndex.value + 1) % poses.length
  const pool = INTERACT_QUIPS[poses[poseIndex.value]]
  const line = pool[interactCount++ % pool.length]
  showBubble(line, 5200)
}

function collapseToOrb() {
  userCollapsed.value = true
  bubbleVisible.value = false
  clearTimeout(hideTimer)
}

function expandFromOrb() {
  if (autoCompact.value && !userCollapsed.value) return
  userCollapsed.value = false
  nextTick(() => {
    updateBubbleRect()
    showBubble(ROUTE_QUIPS[route.path] || '基米氖星穹值守中✦', 4600)
  })
}

// Track anchor rect inside .aside so the Teleported bubble NEVER gets clipped by .aside overflow:hidden
// and NEVER escapes the viewport edges (even at 760x480 or during sidebar 250ms transition)
const slotRef = ref(null)
const bubblePos = ref({left: 12, bottom: 148, maxWidth: 236})

function updateBubbleRect() {
  const el = slotRef.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const vw = window.innerWidth
  const vh = window.innerHeight
  const safeMaxW = Math.max(150, Math.min(244, vw - 24))
  // Anchor above-right of the mascot, strictly clamped inside [10px, vw - safeMaxW - 12px]
  const rawLeft = r.left + 4
  const clampedLeft = Math.max(10, Math.min(rawLeft, vw - safeMaxW - 12))
  const rawBottom = vh - r.top + 8
  const clampedBottom = Math.max(16, Math.min(rawBottom, vh - 96))
  bubblePos.value = {left: clampedLeft, bottom: clampedBottom, maxWidth: safeMaxW}
}

watch(() => route.path, (p) => {
  if (!isGeminiTheme.value || isOrb.value) return
  if (p === '/terminal' || p === '/ops') poseIndex.value = 1
  else if (p === '/dashboard') poseIndex.value = 0
  const line = ROUTE_QUIPS[p]
  if (line) showBubble(line, 4800)
})

watch(() => props.asideCollapsed, () => {
  if (props.asideCollapsed) bubbleVisible.value = false
  setTimeout(updateBubbleRect, 270)
})

watch(isGeminiTheme, (active) => {
  if (active && !isOrb.value) {
    nextTick(() => {
      updateBubbleRect()
      showBubble(ROUTE_QUIPS[route.path] || '欢迎来到基米氖的观星台✦', 5200)
    })
  } else {
    bubbleVisible.value = false
    clearTimeout(hideTimer)
  }
}, {immediate: true})

// Quiet retreat when user starts typing in terminal/inputs or dragging files
function onGlobalKeydown(e) {
  if (!bubbleVisible.value) return
  if (e.key === 'Escape') return // Never intercept Esc (reserved for terminal 3x Esc emergency stop)
  if (e.target && (e.target.closest('.xterm') || e.target.tagName === 'TEXTAREA')) {
    bubbleVisible.value = false
  }
}
function onGlobalDragEnter() {
  if (bubbleVisible.value) bubbleVisible.value = false
}
function onResize() {
  windowWidth.value = window.innerWidth
  windowHeight.value = window.innerHeight
  updateBubbleRect()
}

let ro = null
onMounted(() => {
  window.addEventListener('resize', onResize)
  window.addEventListener('keydown', onGlobalKeydown, true)
  window.addEventListener('dragenter', onGlobalDragEnter, true)
  if (slotRef.value && typeof ResizeObserver !== 'undefined') {
    ro = new ResizeObserver(updateBubbleRect)
    ro.observe(slotRef.value)
  }
  nextTick(updateBubbleRect)
})
onBeforeUnmount(() => {
  clearTimeout(hideTimer)
  window.removeEventListener('resize', onResize)
  window.removeEventListener('keydown', onGlobalKeydown, true)
  window.removeEventListener('dragenter', onGlobalDragEnter, true)
  ro?.disconnect()
})
</script>

<template>
  <!-- Fixed anchor slot at bottom of left sidebar (.aside).
       Expanded mascot & collapsed prism star orb share the EXACT same anchor frame:
       the orb sits permanently centered horizontally (50%) and slightly low vertically (76%) -> 0px jump! -->
  <div
    v-if="isGeminiTheme"
    ref="slotRef"
    class="gc-slot"
    :class="{'gc-slot--orb': isOrb, 'gc-slot--narrow': asideCollapsed}"
  >
    <!-- Expanded Chibi Mascot (clicks directly to cycle pose & show quip) -->
    <div
      class="gc-mascot-wrap"
      :class="{'is-hidden': isOrb}"
      :aria-hidden="isOrb"
    >
      <span class="gc-astrolabe" :class="{'is-spinning': canGeminiAmbientAnimate}" aria-hidden="true" />
      <button
        type="button"
        class="gc-hit-btn"
        :tabindex="isOrb ? -1 : 0"
        title="点击与基米氖互动"
        aria-label="点击与基米氖互动"
        @click="onMascotClick"
      >
        <Transition name="gc-pose" mode="out-in">
          <img
            :key="spriteSrc"
            :src="spriteSrc"
            alt="基米氖桌宠"
            class="gc-img"
            draggable="false"
          />
        </Transition>
      </button>
    </div>

    <!-- Collapsed Prism Four-Pointed Star Orb anchored at (50%, 76%) of original mascot slot -->
    <button
      type="button"
      class="gc-orb"
      :class="{'is-visible': isOrb}"
      :tabindex="isOrb ? 0 : -1"
      :title="autoCompact && !userCollapsed ? '展开左侧菜单即可唤出基米氖' : '展开基米氖 Q 版桌宠'"
      aria-label="展开基米氖桌宠"
      @click="expandFromOrb"
    >
      <span class="gc-orb-ring" aria-hidden="true" />
      <span class="gc-orb-star" aria-hidden="true" />
    </button>

    <!-- Teleported Speech Bubble: escapes .aside overflow:hidden & strictly clamped inside viewport -->
    <Teleport to="body">
      <Transition name="gc-bubble-fade">
        <div
          v-if="isGeminiTheme && !isOrb && bubbleVisible"
          class="gc-bubble"
          role="status"
          aria-live="polite"
          :style="{
            left: bubblePos.left + 'px',
            bottom: bubblePos.bottom + 'px',
            maxWidth: bubblePos.maxWidth + 'px'
          }"
          @mouseenter="bubbleHovered = true"
          @mouseleave="bubbleHovered = false; scheduleBubbleHide(2800)"
        >
          <span class="gc-bubble-text">{{ bubbleText }}</span>
          <button
            type="button"
            class="gc-min-btn"
            title="缩小为棱镜星徽"
            aria-label="缩小桌宠"
            @click.stop="collapseToOrb"
          >−</button>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<style scoped>
/* Permanent anchor container inside widened left .aside bottom */
.gc-slot {
  position: relative;
  flex: none;
  width: clamp(168px, 17vw, 212px);
  height: clamp(156px, 22vh, 196px);
  margin: 2px auto 10px;
  user-select: none;
  pointer-events: none;
  transition: width 0.25s ease, height 0.25s ease;
}
.gc-slot--narrow {
  width: 52px;
  height: 60px;
}

.gc-mascot-wrap {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  transform-origin: 50% 76%;
  transition: opacity 0.24s ease, transform 0.26s cubic-bezier(0.22, 1, 0.36, 1);
  pointer-events: none;
}
.gc-mascot-wrap.is-hidden {
  opacity: 0;
  transform: scale(0.18);
  pointer-events: none;
}

.gc-astrolabe {
  position: absolute;
  width: clamp(144px, 15.5vw, 178px);
  height: clamp(144px, 15.5vw, 178px);
  bottom: 4px;
  background: url('../assets/gemini/astrolabe.svg') center / contain no-repeat;
  opacity: 0.44;
  filter: drop-shadow(0 0 10px rgba(232, 197, 123, 0.30));
  pointer-events: none;
}
.gc-astrolabe.is-spinning {
  animation: gc-spin 42s linear infinite;
}

.gc-hit-btn {
  pointer-events: auto;
  position: relative;
  width: clamp(156px, 16.5vw, 194px);
  height: clamp(150px, 21vh, 188px);
  padding: 0;
  border: 0;
  background: transparent;
  cursor: pointer;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  border-radius: 50%;
  outline: none;
}
.gc-mascot-wrap.is-hidden .gc-hit-btn {
  pointer-events: none;
}
.gc-hit-btn:focus-visible {
  box-shadow: 0 0 0 2px #8E9BFF, -3px 0 8px rgba(242, 92, 142, 0.55), 3px 0 8px rgba(245, 183, 49, 0.55);
}

.gc-img {
  width: clamp(148px, 16vw, 186px);
  height: clamp(148px, 20.5vh, 186px);
  object-fit: contain;
  filter: drop-shadow(0 8px 16px rgba(6, 8, 24, 0.68));
  transition: transform 0.2s ease;
}
.gc-hit-btn:hover .gc-img {
  transform: translateY(-3px) scale(1.03);
}

/* Collapsed Prism Star Orb: permanently anchored at X=50%, Y=76% (center-horizontal, slightly low!) */
.gc-orb {
  position: absolute;
  left: 50%;
  top: 76%;
  width: 44px;
  height: 44px;
  padding: 0;
  border-radius: 50%;
  border: 1.5px solid rgba(232, 197, 123, 0.72);
  background: radial-gradient(circle at 35% 30%, rgba(44, 46, 108, 0.96), rgba(16, 18, 44, 0.96));
  box-shadow:
    0 6px 18px rgba(5, 6, 20, 0.65),
    0 0 14px rgba(142, 155, 255, 0.45),
    inset 0 1px 0 rgba(255, 242, 204, 0.32);
  display: grid;
  place-items: center;
  cursor: pointer;
  opacity: 0;
  pointer-events: none;
  transform: translate(-50%, -50%) scale(0.45) rotate(-35deg);
  transition: opacity 0.24s ease, transform 0.26s cubic-bezier(0.22, 1, 0.36, 1), box-shadow 0.2s ease;
}
.gc-slot--narrow .gc-orb {
  top: 56%;
  width: 36px;
  height: 36px;
}
.gc-orb.is-visible {
  opacity: 1;
  pointer-events: auto;
  transform: translate(-50%, -50%) scale(1) rotate(0deg);
}
.gc-orb.is-visible:hover {
  transform: translate(-50%, -50%) scale(1.1) rotate(8deg);
  box-shadow:
    0 8px 22px rgba(5, 6, 20, 0.72),
    0 0 18px rgba(242, 92, 142, 0.48),
    0 0 10px rgba(245, 183, 49, 0.45);
}
.gc-orb-ring {
  position: absolute;
  inset: -5px;
  border-radius: 50%;
  border: 1px dashed rgba(232, 197, 123, 0.52);
  animation: gc-spin 18s linear infinite;
  pointer-events: none;
}
.gc-orb-star {
  width: 24px;
  height: 24px;
  background: url('../assets/gemini/prism-star.svg') center / contain no-repeat;
  filter: drop-shadow(0 0 6px rgba(142, 155, 255, 0.72));
}

.gc-pose-enter-active,
.gc-pose-leave-active {
  transition: opacity 0.22s ease, transform 0.22s ease;
}
.gc-pose-enter-from { opacity: 0; transform: scale(0.92) translateY(4px); }
.gc-pose-leave-to   { opacity: 0; transform: scale(1.03) translateY(-2px); }

@keyframes gc-spin {
  to { transform: rotate(360deg); }
}
</style>

<style>
/* Teleported bubble sits in body below Element Plus modal overlays (z-index 2000+) */
.gc-bubble {
  position: fixed;
  z-index: 1850;
  box-sizing: border-box;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 7px 9px 7px 12px;
  border-radius: 13px 13px 13px 4px;
  background: linear-gradient(135deg, rgba(24, 27, 64, 0.94), rgba(38, 28, 76, 0.93));
  border: 1px solid rgba(232, 197, 123, 0.52);
  box-shadow:
    0 10px 26px rgba(5, 6, 20, 0.62),
    0 0 16px -4px rgba(142, 155, 255, 0.42),
    inset 0 1px 0 rgba(255, 244, 214, 0.16);
  color: #F5F2FF;
  font-size: 12px;
  line-height: 1.48;
  pointer-events: auto;
}
.gc-bubble-text {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
  word-break: break-word;
}
/* Single compact minimize button (click mascot itself to interact) */
.gc-min-btn {
  flex: none;
  width: 20px;
  height: 20px;
  margin-top: 1px;
  border-radius: 50%;
  border: 1px solid rgba(232, 197, 123, 0.40);
  background: rgba(142, 155, 255, 0.18);
  color: #FFF0C2;
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
  display: grid;
  place-items: center;
  transition: background 0.16s ease, border-color 0.16s ease, transform 0.16s ease;
}
.gc-min-btn:hover {
  background: rgba(242, 92, 142, 0.34);
  border-color: rgba(255, 232, 176, 0.80);
  transform: scale(1.08);
}

.gc-bubble-fade-enter-active,
.gc-bubble-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s cubic-bezier(0.22, 1, 0.36, 1);
}
.gc-bubble-fade-enter-from,
.gc-bubble-fade-leave-to {
  opacity: 0;
  transform: translateY(6px) scale(0.96);
}
</style>
