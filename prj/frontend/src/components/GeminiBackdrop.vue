<script setup>
import {computed} from 'vue'
import {enabled as customBgEnabled, imageUrl as customBgUrl, opacity as customBgOpacity, applyOpacityToPreset} from '@/utils/background'
import {canGeminiAmbientAnimate, isGeminiTheme} from '@/utils/gemini-motion'

// Single background decision table for Gemini theme:
// - Custom bg ON & restoring -> plain deep indigo (no flash of default character)
// - Custom bg ON & image ready -> user wallpaper takes full priority (hide default character & meteors)
// - Custom bg OFF (or failed/empty) -> showcase rescaled observatory wallpaper + serene upper-sky meteors
const customBgActive = computed(() => customBgEnabled.value && !!customBgUrl.value)
const customBgRestoring = computed(() => customBgEnabled.value && !customBgUrl.value)
const showDefaultWallpaper = computed(() => isGeminiTheme.value && !customBgActive.value && !customBgRestoring.value)
const showAmbientSky = computed(() => showDefaultWallpaper.value && canGeminiAmbientAnimate.value)
const presetWallpaperStyle = computed(() => (
  applyOpacityToPreset.value ? {opacity: Math.max(0, Math.min(1, customBgOpacity.value / 100))} : undefined
))

const stars = [
  {x: '11%', y: '13%', size: 12, delay: '0s',    dur: '5.8s', kind: 'gold'},
  {x: '27%', y: '22%', size: 9,  delay: '-2.1s', dur: '6.6s', kind: 'prism'},
  {x: '44%', y: '10%', size: 11, delay: '-1.2s', dur: '6.2s', kind: 'gold'},
  {x: '58%', y: '18%', size: 9,  delay: '-3.6s', dur: '7.0s', kind: 'prism'},
  {x: '18%', y: '44%', size: 8,  delay: '-4.4s', dur: '6.4s', kind: 'ruby'},
  {x: '36%', y: '34%', size: 10, delay: '-0.8s', dur: '5.6s', kind: 'prism'}
]
</script>

<template>
  <div v-if="isGeminiTheme" class="gemini-backdrop" aria-hidden="true">
    <!-- Default rescaled observatory wallpaper (anchored bottom-right so Gemini-chan never clips) -->
    <div v-if="showDefaultWallpaper" class="gb-wallpaper" :style="presetWallpaperStyle" />
    <!-- Subtle left readability vignette to keep cards, tables & sidebar crisp -->
    <div v-if="showDefaultWallpaper" class="gb-vignette" />
    <!-- Gentle shooting stars & sparse starlight in the vast upper/left sky -->
    <template v-if="showAmbientSky">
      <div class="gb-meteor gb-meteor--1" />
      <div class="gb-meteor gb-meteor--2" />
      <div class="gb-meteor gb-meteor--3" />
      <span
        v-for="(s, idx) in stars"
        :key="idx"
        class="gb-star"
        :class="'gb-star--' + s.kind"
        :style="{
          left: s.x,
          top: s.y,
          '--star-size': s.size + 'px',
          '--star-delay': s.delay,
          '--star-dur': s.dur
        }"
      >✦</span>
    </template>
  </div>
</template>

<style scoped>
.gemini-backdrop {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
  background-color: #0E1026;
}
.gb-wallpaper {
  position: absolute;
  inset: 0;
  background-image: url('../assets/gemini/astral-bg.webp');
  background-size: cover;
  background-position: right bottom;
  background-repeat: no-repeat;
}
.gb-vignette {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(90deg, rgba(11, 13, 32, 0.56) 0%, rgba(11, 13, 32, 0.24) 48%, transparent 74%),
    linear-gradient(180deg, rgba(11, 13, 32, 0.28) 0%, transparent 24%);
}
.gb-star {
  position: absolute;
  font-size: var(--star-size, 10px);
  line-height: 1;
  user-select: none;
  animation: gb-twinkle var(--star-dur, 6s) ease-in-out var(--star-delay, 0s) infinite;
}
.gb-star--prism {
  color: #9EE8FF;
  text-shadow: 0 0 8px rgba(124, 140, 255, 0.85), 0 0 14px rgba(192, 132, 252, 0.6);
}
.gb-star--gold {
  color: #FFE49E;
  text-shadow: 0 0 8px rgba(245, 183, 49, 0.85);
}
.gb-star--ruby {
  color: #FF8AB8;
  text-shadow: 0 0 8px rgba(242, 92, 142, 0.80);
}
.gb-meteor {
  position: absolute;
  height: 1.5px;
  border-radius: 999px;
  opacity: 0;
  transform: rotate(-26deg);
  will-change: transform, opacity;
}
.gb-meteor--1 {
  width: 150px;
  top: 11%;
  left: 62%;
  background: linear-gradient(90deg, rgba(255, 244, 212, 0.95), rgba(142, 155, 255, 0.55) 42%, transparent);
  filter: drop-shadow(0 0 4px rgba(245, 183, 49, 0.8));
  animation: gb-shoot 12s linear 1.5s infinite;
}
.gb-meteor--2 {
  width: 115px;
  top: 24%;
  left: 34%;
  background: linear-gradient(90deg, rgba(164, 232, 255, 0.92), rgba(192, 132, 252, 0.48) 45%, transparent);
  filter: drop-shadow(0 0 4px rgba(116, 216, 255, 0.75));
  animation: gb-shoot 17s linear 6.5s infinite;
}
.gb-meteor--3 {
  width: 130px;
  top: 7%;
  left: 82%;
  background: linear-gradient(90deg, rgba(255, 216, 232, 0.90), rgba(245, 183, 49, 0.48) 42%, transparent);
  filter: drop-shadow(0 0 4px rgba(242, 92, 142, 0.7));
  animation: gb-shoot 21s linear 13s infinite;
}

@keyframes gb-twinkle {
  0%, 100% { opacity: 0.22; transform: scale(0.8) rotate(0deg); }
  50%      { opacity: 0.90; transform: scale(1.16) rotate(16deg); }
}
@keyframes gb-shoot {
  0%   { opacity: 0; transform: translate3d(70px, -36px, 0) rotate(-26deg); }
  4%   { opacity: 0.9; }
  13%  { opacity: 0; transform: translate3d(-260px, 128px, 0) rotate(-26deg); }
  100% { opacity: 0; transform: translate3d(-260px, 128px, 0) rotate(-26deg); }
}
</style>
