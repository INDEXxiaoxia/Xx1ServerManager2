<script setup>
import {computed, ref, watch} from 'vue'
import headIdle from '@/assets/gemini/head-idle.webp'
import headWork from '@/assets/gemini/head-work.webp'
import headDone from '@/assets/gemini/head-done.webp'
import headAlarm from '@/assets/gemini/head-alarm.webp'

const props = defineProps({
  active: {type: Boolean, default: false},
  paused: {type: Boolean, default: false},
  pauseKind: {type: String, default: ''},
  round: {type: Number, default: 0},
  maxRounds: {type: Number, default: 0},
  result: {type: String, default: ''},
  arriving: {type: Boolean, default: false}
})

const emit = defineEmits(['stop'])

const RESULT_LABELS = {
  done: '已完成',
  stopped: '已停止',
  error: '执行失败',
  maxrounds: '已达轮次上限'
}

const PAUSE_LABELS = {
  input: '需要你输入',
  altscreen: '需退出交互程序',
  stall: '等待介入'
}

const avatarSrc = computed(() => {
  if (props.result === 'done') return headDone
  if (props.result === 'error') return headAlarm
  if (props.paused) return props.pauseKind === 'stall' ? headAlarm : headIdle
  if (props.active) return headWork
  return headIdle
})

const statusLabel = computed(() => {
  if (props.result && RESULT_LABELS[props.result]) return RESULT_LABELS[props.result]
  if (props.paused) return PAUSE_LABELS[props.pauseKind] || '等待介入'
  if (props.active) return '基米氖接管中'
  return '接管待命'
})

// Astrolabe dial arc fraction for real round count (never labelled as percentage progress)
const CIRC = 2 * Math.PI * 9 // r=9 -> ~56.55
const dialDash = computed(() => {
  if (!props.active || props.maxRounds <= 1) return `0 ${CIRC}`
  const ratio = Math.max(0, Math.min(1, props.round / props.maxRounds))
  const lit = ratio * CIRC
  return `${lit.toFixed(1)} ${(CIRC - lit).toFixed(1)}`
})

const roundPulse = ref(false)
let pulseTimer = null
watch(() => props.round, (next, prev) => {
  if (props.active && next > 0 && next !== prev) {
    roundPulse.value = false
    requestAnimationFrame(() => {
      roundPulse.value = true
      clearTimeout(pulseTimer)
      pulseTimer = setTimeout(() => { roundPulse.value = false }, 480)
    })
  }
})
</script>

<template>
  <div
    class="gm-duty"
    :class="{
      'is-active': active && !paused,
      'is-paused': paused,
      'is-altscreen': paused && pauseKind === 'altscreen',
      'is-arriving': arriving,
      'is-pulse': roundPulse
    }"
    :data-result="result || undefined"
  >
    <img :src="avatarSrc" alt="" class="gm-duty-avatar" aria-hidden="true" draggable="false" />

    <!-- Mini Astrolabe Dial (active) or Status Star Icon -->
    <svg
      v-if="active && !paused && maxRounds > 1"
      class="gm-dial"
      viewBox="0 0 24 24"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="9" class="gm-dial-track" />
      <circle
        cx="12" cy="12" r="9"
        class="gm-dial-arc"
        :stroke-dasharray="dialDash"
        transform="rotate(-90 12 12)"
      />
      <path d="M12 7.5 L13.1 10.9 L16.5 12 L13.1 13.1 L12 16.5 L10.9 13.1 L7.5 12 L10.9 10.9 Z" class="gm-dial-star" />
    </svg>
    <span v-else-if="result === 'done'" class="gm-icon gm-icon--done" aria-hidden="true">✦</span>
    <span v-else-if="result === 'error'" class="gm-icon gm-icon--err" aria-hidden="true">!</span>
    <span v-else-if="result === 'maxrounds'" class="gm-icon gm-icon--amber" aria-hidden="true">◔</span>
    <span v-else-if="paused" class="gm-icon" :class="pauseKind === 'altscreen' ? 'gm-icon--cyan' : 'gm-icon--amber'" aria-hidden="true">✦</span>
    <span v-else class="gm-icon gm-icon--standby" aria-hidden="true">✧</span>

    <span class="gm-duty-label">{{ statusLabel }}</span>
    <small v-if="active && maxRounds > 1" class="gm-duty-round">{{ round }}/{{ maxRounds }}</small>
    <button v-if="active" type="button" class="gm-duty-stop" @click="emit('stop')">停止</button>
  </div>
</template>

<style scoped>
.gm-duty {
  position: relative;
  flex: none;
  height: 32px;
  align-self: center;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0 8px 0 3px;
  margin-right: 6px;
  border-radius: 999px;
  border: 1px solid rgba(232, 197, 123, 0.42);
  background: linear-gradient(100deg, rgba(22, 24, 58, 0.94), rgba(40, 28, 76, 0.94));
  color: #FFF4D6;
  font-size: 12px;
  white-space: nowrap;
  box-shadow: 0 2px 12px rgba(5, 6, 20, 0.45);
  transition: border-color 0.2s ease, background 0.2s ease;
}
.gm-duty.is-active {
  border-color: rgba(232, 197, 123, 0.72);
  box-shadow: 0 0 14px rgba(142, 155, 255, 0.28);
}
.gm-duty.is-pulse {
  box-shadow: 0 0 18px rgba(245, 183, 49, 0.46), 0 0 10px rgba(242, 92, 142, 0.35);
}
.gm-duty.is-paused {
  border-color: rgba(245, 183, 49, 0.75);
  background: linear-gradient(100deg, rgba(48, 34, 34, 0.95), rgba(34, 24, 52, 0.95));
}
.gm-duty.is-altscreen {
  border-color: rgba(116, 216, 255, 0.72);
  background: linear-gradient(100deg, rgba(20, 38, 62, 0.95), rgba(26, 26, 60, 0.95));
}
.gm-duty[data-result="done"] {
  border-color: rgba(79, 227, 181, 0.72);
  background: linear-gradient(100deg, rgba(16, 54, 50, 0.95), rgba(22, 34, 64, 0.95));
}
.gm-duty[data-result="error"] {
  border-color: rgba(242, 92, 142, 0.80);
  background: linear-gradient(100deg, rgba(72, 20, 42, 0.95), rgba(38, 18, 48, 0.95));
}
.gm-duty[data-result="maxrounds"] {
  border-color: rgba(245, 183, 49, 0.72);
}
.gm-duty[data-result="stopped"] {
  border-color: rgba(148, 142, 184, 0.48);
  opacity: 0.88;
}

.gm-duty-avatar {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  object-fit: contain;
  margin-top: -2px;
  filter: drop-shadow(0 2px 5px rgba(5, 6, 20, 0.55));
}

.gm-dial {
  width: 18px;
  height: 18px;
  flex: none;
  transition: transform 0.42s cubic-bezier(0.22, 1, 0.36, 1);
}
.gm-duty.is-pulse .gm-dial {
  transform: rotate(36deg);
}
.gm-dial-track {
  fill: none;
  stroke: rgba(232, 197, 123, 0.28);
  stroke-width: 1.6;
}
.gm-dial-arc {
  fill: none;
  stroke: #F5B731;
  stroke-width: 2.2;
  stroke-linecap: round;
  transition: stroke-dasharray 0.35s ease;
}
.gm-dial-star {
  fill: #9EE8FF;
}

.gm-icon {
  font-size: 13px;
  line-height: 1;
}
.gm-icon--standby { color: #E8C57B; }
.gm-icon--done { color: #4FE3B5; text-shadow: 0 0 8px rgba(79, 227, 181, 0.75); }
.gm-icon--amber { color: #F5B731; }
.gm-icon--cyan { color: #74D8FF; }
.gm-icon--err {
  display: inline-grid;
  place-items: center;
  width: 15px;
  height: 15px;
  border-radius: 50%;
  background: #B82958;
  color: #FFFFFF;
  font-size: 11px;
  font-weight: 700;
}

.gm-duty-label {
  font-weight: 600;
  letter-spacing: 0.02em;
}
.gm-duty-round {
  font-variant-numeric: tabular-nums;
  color: #FFE49E;
  font-size: 11px;
}

.gm-duty-stop {
  flex: none;
  border: 1px solid rgba(255, 184, 210, 0.50);
  border-radius: 999px;
  padding: 2px 9px;
  background: #B82958;
  color: #FFFFFF;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.16s ease, transform 0.16s ease;
}
.gm-duty-stop:hover {
  background: #D13368;
  transform: translateY(-0.5px);
}

/* Narrow terminal protection: keep round & STOP button always accessible */
@media (max-width: 980px) {
  .gm-duty-label {
    max-width: 72px;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}
@media (max-width: 820px) {
  .gm-duty-avatar,
  .gm-duty-label {
    display: none;
  }
}
</style>
