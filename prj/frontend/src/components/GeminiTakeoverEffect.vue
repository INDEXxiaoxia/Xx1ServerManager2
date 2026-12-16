<script setup>
import {onBeforeUnmount, ref, watch} from 'vue'
import {canGeminiAnimate, geminiMotionState} from '@/utils/gemini-motion'
import workAnim from '@/assets/gemini/work.webp'
import workStatic from '@/assets/gemini/work-static.webp'

const props = defineProps({
  active: {type: Boolean, default: false},
  standby: {type: Boolean, default: false},
  paused: {type: Boolean, default: false},
  pauseKind: {type: String, default: ''},
  intro: {type: Boolean, default: false},
  round: {type: Number, default: 0},
  result: {type: String, default: ''}
})

// Single primary motion budget: ambient backdrop meteors pause while AI takeover magic runs
watch(() => props.active && !props.paused, (running) => {
  geminiMotionState.takeoverActive = running
}, {immediate: true})
onBeforeUnmount(() => {
  geminiMotionState.takeoverActive = false
})

// Extra bright flash when each new round ticks
const roundPulse = ref(false)
let pulseTimer = null
watch(() => props.round, (next, prev) => {
  if (props.active && !props.paused && next > 0 && next !== prev && canGeminiAnimate.value) {
    roundPulse.value = false
    requestAnimationFrame(() => {
      roundPulse.value = true
      clearTimeout(pulseTimer)
      pulseTimer = setTimeout(() => { roundPulse.value = false }, 520)
    })
  }
})
onBeforeUnmount(() => clearTimeout(pulseTimer))
</script>

<template>
  <!-- Strictly perimeter-only magical frame (z-index: 3 inside .tk-overlay):
       unmistakably vivid & animated, while keeping center terminal text 100% readable -->
  <div
    class="gm-veil"
    :class="{
      'is-standby': standby && !active && !paused && !result,
      'is-intro': intro && active && !paused && canGeminiAnimate,
      'is-active': active && !paused,
      'is-pulse': roundPulse,
      'is-paused': paused,
      'is-altscreen': paused && pauseKind === 'altscreen',
      'is-done': result === 'done',
      'is-error': result === 'error',
      'is-maxrounds': result === 'maxrounds',
      'is-stopped': result === 'stopped'
    }"
    aria-hidden="true"
  >
    <!-- Soft perimeter inner glow (left ruby, right amber, top/bottom starlight-gold) -->
    <div class="gm-inner-glow" />

    <!-- Dual-Star Orbiting Comets along perimeter (vector-effect keeps stroke crisp at any ratio) -->
    <svg
      v-if="active && !paused && canGeminiAnimate"
      class="gm-comet-svg"
      viewBox="0 0 1000 600"
      preserveAspectRatio="none"
    >
      <rect class="gm-comet gm-comet--ruby" x="2" y="2" width="996" height="596" rx="8" pathLength="100" vector-effect="non-scaling-stroke" />
      <rect class="gm-comet gm-comet--amber" x="2" y="2" width="996" height="596" rx="8" pathLength="100" vector-effect="non-scaling-stroke" />
    </svg>

    <!-- Four-corner partial astrolabe double-arcs (implies grand magic circle without covering text) -->
    <i v-for="c in ['tl','tr','bl','br']" :key="'a1-'+c" class="gm-arc gm-arc--outer" :class="c" />
    <i v-for="c in ['tl','tr','bl','br']" :key="'a2-'+c" class="gm-arc gm-arc--inner" :class="c" />
    <i v-for="c in ['tl','tr','bl','br']" :key="'s-'+c" class="gm-corner-star" :class="c">✦</i>

    <!-- Bottom 3px flowing Prism Computing Strip + Dual-Star Convergence Star -->
    <template v-if="active && !paused">
      <div class="gm-bottom-prism" />
      <span class="gm-convergence-star" />
      <span v-if="intro && canGeminiAnimate" class="gm-convergence-ring" />
    </template>

    <!-- Intro-only (2600ms) Dual-Star Astral Banner with animated coding chibi -->
    <div v-if="intro && active && !paused" class="gm-intro-banner">
      <img :src="canGeminiAnimate ? workAnim : workStatic" alt="" class="gm-intro-chibi" draggable="false" />
      <div class="gm-intro-text">
        <span class="gm-intro-main">✦ 双星合契 · 基米氖星穹接管启动 ✦</span>
        <span class="gm-intro-bar"><i /></span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.gm-veil {
  position: absolute;
  inset: 2px;
  z-index: 3;
  pointer-events: none;
  border-radius: 9px;
  border: 1.5px solid rgba(232, 197, 123, 0.45);
  overflow: hidden;
  transition: border-color 0.24s ease, box-shadow 0.24s ease;
}

/* Soft perimeter glow: only hugs the outer 12-22px edge so terminal text stays razor sharp */
.gm-inner-glow {
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0;
  transition: opacity 0.28s ease;
}

/* Moment 1: Standby (Armed) — immediately visible champagne-gold & periwinkle breathing aura */
.gm-veil.is-standby {
  border-color: rgba(232, 197, 123, 0.58);
  box-shadow: inset 0 0 14px rgba(142, 155, 255, 0.22);
}
.gm-veil.is-standby .gm-inner-glow {
  opacity: 1;
  background:
    linear-gradient(to bottom, rgba(232, 197, 123, 0.28), transparent 14px) top / 100% 14px no-repeat,
    linear-gradient(to top, rgba(142, 155, 255, 0.26), transparent 14px) bottom / 100% 14px no-repeat,
    linear-gradient(to right, rgba(242, 92, 142, 0.24), transparent 14px) left / 14px 100% no-repeat,
    linear-gradient(to left, rgba(245, 183, 49, 0.24), transparent 14px) right / 14px 100% no-repeat;
  animation: gm-glow-breathe 3.0s ease-in-out infinite;
}

/* Moment 3: Active — vivid heterochromia (left ruby, right amber) perimeter glow + orbiting comets */
.gm-veil.is-active {
  border-color: rgba(232, 197, 123, 0.72);
  box-shadow: inset 0 0 16px rgba(142, 155, 255, 0.18);
}
.gm-veil.is-active .gm-inner-glow {
  opacity: 1;
  background:
    linear-gradient(to bottom, rgba(232, 197, 123, 0.40), transparent 18px) top / 100% 18px no-repeat,
    linear-gradient(to top, rgba(142, 155, 255, 0.42), transparent 18px) bottom / 100% 18px no-repeat,
    linear-gradient(to right, rgba(242, 92, 142, 0.52), transparent 20px) left / 20px 100% no-repeat,
    linear-gradient(to left, rgba(245, 183, 49, 0.52), transparent 20px) right / 20px 100% no-repeat;
  animation: gm-glow-breathe 2.2s ease-in-out infinite;
}
.gm-veil.is-pulse .gm-inner-glow {
  filter: brightness(1.45);
}

/* Moment 4: Paused — calm dashed amber (or prism-cyan for altscreen) */
.gm-veil.is-paused {
  border-style: dashed;
  border-width: 2px;
  border-color: rgba(245, 183, 49, 0.88);
  box-shadow: inset 0 0 18px rgba(245, 183, 49, 0.22);
}
.gm-veil.is-altscreen {
  border-color: rgba(116, 216, 255, 0.88);
  box-shadow: inset 0 0 18px rgba(116, 216, 255, 0.22);
}

/* Moment 5 & 6: Distinct result waves */
.gm-veil.is-done {
  border-width: 2px;
  border-color: rgba(79, 227, 181, 0.92);
  box-shadow: inset 0 0 28px rgba(79, 227, 181, 0.34);
  animation: gm-done-wave 0.45s ease-out both;
}
.gm-veil.is-error {
  border-width: 2px;
  border-color: rgba(242, 92, 142, 0.92);
  box-shadow: inset 0 0 26px rgba(242, 92, 142, 0.32);
}
.gm-veil.is-maxrounds {
  border-color: rgba(245, 183, 49, 0.85);
}
.gm-veil.is-stopped {
  border-color: rgba(148, 142, 184, 0.45);
}

/* Dual-Star Orbiting Comets SVG */
.gm-comet-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}
.gm-comet {
  fill: none;
  stroke-linecap: round;
  stroke-width: 3.5;
  animation: gm-comet-orbit 3.6s linear infinite;
}
.gm-comet--ruby {
  stroke: #F25C8E;
  stroke-dasharray: 14 2 2 82;
  filter: drop-shadow(0 0 6px #F25C8E) drop-shadow(0 0 12px rgba(242, 92, 142, 0.75));
}
.gm-comet--amber {
  stroke: #F5B731;
  stroke-dasharray: 14 2 2 82;
  animation-delay: -1.8s;
  filter: drop-shadow(0 0 6px #F5B731) drop-shadow(0 0 12px rgba(245, 183, 49, 0.75));
}
.gm-veil.is-intro .gm-comet {
  stroke-width: 5;
  animation-duration: 1.7s;
}
.gm-veil.is-intro .gm-comet--amber {
  animation-delay: -0.85s;
}

/* Four-corner partial astrolabe arcs */
.gm-arc {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
  opacity: 0.45;
  transition: opacity 0.25s ease;
}
.gm-arc--outer {
  width: 84px;
  height: 84px;
  border: 1.5px solid rgba(232, 197, 123, 0.50);
}
.gm-arc--inner {
  width: 58px;
  height: 58px;
  border: 1px dashed rgba(142, 155, 255, 0.55);
}
.gm-veil.is-active .gm-arc,
.gm-veil.is-intro .gm-arc {
  opacity: 0.90;
}
.gm-arc--outer.tl { top: -44px; left: -44px; }
.gm-arc--outer.tr { top: -44px; right: -44px; }
.gm-arc--outer.bl { bottom: -44px; left: -44px; }
.gm-arc--outer.br { bottom: -44px; right: -44px; }
.gm-arc--inner.tl { top: -31px; left: -31px; }
.gm-arc--inner.tr { top: -31px; right: -31px; }
.gm-arc--inner.bl { bottom: -31px; left: -31px; }
.gm-arc--inner.br { bottom: -31px; right: -31px; }

.gm-corner-star {
  position: absolute;
  font-style: normal;
  font-size: 18px;
  line-height: 1;
  opacity: 0.92;
  animation: gm-corner-twinkle 2.4s ease-in-out infinite;
}
.gm-corner-star.tl { top: 4px; left: 6px; color: #FF87B0; text-shadow: 0 0 10px #F25C8E; }
.gm-corner-star.tr { top: 4px; right: 6px; color: #FFE49E; text-shadow: 0 0 10px #F5B731; animation-delay: -0.6s; }
.gm-corner-star.bl { bottom: 4px; left: 6px; color: #FF87B0; text-shadow: 0 0 10px #F25C8E; animation-delay: -1.2s; }
.gm-corner-star.br { bottom: 4px; right: 6px; color: #FFE49E; text-shadow: 0 0 10px #F5B731; animation-delay: -1.8s; }

/* Bottom 3px flowing Prism Computing Bar */
.gm-bottom-prism {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 3px;
  background: linear-gradient(90deg, #F25C8E, #8E9BFF, #74D8FF, #F5B731, #F25C8E);
  background-size: 200% 100%;
  animation: gm-prism-flow 2.8s linear infinite;
  box-shadow: 0 0 10px rgba(142, 155, 255, 0.75);
}

/* Bottom-center Prism Convergence Four-Pointed Star */
.gm-convergence-star {
  position: absolute;
  left: 50%;
  bottom: -4px;
  width: 24px;
  height: 24px;
  transform: translateX(-50%);
  background: url('../assets/gemini/prism-star.svg') center / contain no-repeat;
  filter: drop-shadow(0 0 8px rgba(142, 155, 255, 0.95)) drop-shadow(0 0 14px rgba(245, 183, 49, 0.85));
  animation: gm-star-idle-pulse 2.2s ease-in-out infinite;
}
.gm-veil.is-intro .gm-convergence-star {
  width: 34px;
  height: 34px;
  bottom: -8px;
  animation: gm-star-bloom 1.2s cubic-bezier(0.22, 1, 0.36, 1) 0.25s both;
}
.gm-convergence-ring {
  position: absolute;
  left: 50%;
  bottom: -14px;
  width: 44px;
  height: 44px;
  border-radius: 50%;
  border: 2px solid #FFE49E;
  box-shadow: 0 0 16px #F5B731, inset 0 0 12px #F25C8E;
  transform: translateX(-50%) scale(0.2);
  animation: gm-ring-shockwave 1.1s ease-out 0.35s both;
}

/* Intro Banner (2600ms): vivid chibi-pop magic announcement */
.gm-intro-banner {
  position: absolute;
  top: clamp(36px, 12%, 82px);
  left: 50%;
  transform: translateX(-50%);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 8px 24px 8px 14px;
  border-radius: 999px;
  border: 1.5px solid rgba(232, 197, 123, 0.85);
  background: linear-gradient(100deg, rgba(18, 20, 54, 0.96), rgba(62, 30, 98, 0.96), rgba(18, 20, 54, 0.96));
  color: #FFF6DC;
  box-shadow:
    0 10px 32px rgba(4, 5, 18, 0.72),
    0 0 28px rgba(192, 132, 252, 0.55),
    0 0 16px rgba(245, 183, 49, 0.42);
  animation: gm-banner-2600 2.6s cubic-bezier(0.22, 1, 0.36, 1) both;
}
.gm-intro-chibi {
  width: 58px;
  height: 58px;
  margin: -14px 0 -10px -4px;
  object-fit: contain;
  filter: drop-shadow(0 4px 12px rgba(245, 183, 49, 0.45));
}
.gm-intro-text {
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.gm-intro-main {
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.1em;
  white-space: nowrap;
  text-shadow: 0 0 12px rgba(245, 183, 49, 0.55);
}
.gm-intro-bar {
  display: block;
  height: 2.5px;
  width: 100%;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.14);
  overflow: hidden;
}
.gm-intro-bar i {
  display: block;
  height: 100%;
  width: 100%;
  background: linear-gradient(90deg, #F25C8E, #8E9BFF, #74D8FF, #F5B731);
  transform-origin: left center;
  animation: gm-bar-fill 2.2s cubic-bezier(0.22, 1, 0.36, 1) 0.15s both;
}

@keyframes gm-glow-breathe {
  0%, 100% { opacity: 0.52; }
  50%      { opacity: 1; }
}
@keyframes gm-comet-orbit {
  to { stroke-dashoffset: -100; }
}
@keyframes gm-prism-flow {
  from { background-position: 0% 0; }
  to   { background-position: 200% 0; }
}
@keyframes gm-corner-twinkle {
  0%, 100% { opacity: 0.65; transform: scale(0.92); }
  50%      { opacity: 1; transform: scale(1.18); }
}
@keyframes gm-star-idle-pulse {
  0%, 100% { transform: translateX(-50%) scale(0.95); }
  50%      { transform: translateX(-50%) scale(1.15); }
}
@keyframes gm-star-bloom {
  0%   { opacity: 0; transform: translateX(-50%) scale(0.2) rotate(-60deg); }
  50%  { opacity: 1; transform: translateX(-50%) scale(1.55) rotate(18deg); }
  100% { opacity: 1; transform: translateX(-50%) scale(1) rotate(0deg); }
}
@keyframes gm-ring-shockwave {
  0%   { opacity: 0.95; transform: translateX(-50%) scale(0.25); }
  100% { opacity: 0; transform: translateX(-50%) scale(3.2); }
}
@keyframes gm-banner-2600 {
  0%   { opacity: 0; transform: translate(-50%, 12px) scale(0.92); }
  14%  { opacity: 1; transform: translate(-50%, 0) scale(1); }
  82%  { opacity: 1; transform: translate(-50%, 0) scale(1); }
  100% { opacity: 0; transform: translate(-50%, -8px) scale(0.96); }
}
@keyframes gm-bar-fill {
  from { transform: scaleX(0); }
  to   { transform: scaleX(1); }
}
@keyframes gm-done-wave {
  0%   { box-shadow: inset 0 0 46px rgba(79, 227, 181, 0.55); }
  100% { box-shadow: inset 0 0 18px rgba(79, 227, 181, 0.24); }
}
</style>
