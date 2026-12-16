import {computed, reactive} from 'vue'
import {themeState} from '@/theme'

const media = typeof window !== 'undefined' && window.matchMedia
  ? window.matchMedia('(prefers-reduced-motion: reduce)')
  : null

export const geminiMotionState = reactive({
  reducedMotion: !!media?.matches,
  pageHidden: typeof document !== 'undefined' ? document.hidden : false,
  takeoverActive: false
})

if (media) {
  const onChange = (e) => { geminiMotionState.reducedMotion = !!e.matches }
  if (media.addEventListener) media.addEventListener('change', onChange)
  else if (media.addListener) media.addListener(onChange)
}

if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', () => {
    geminiMotionState.pageHidden = document.hidden
  })
}

export const isGeminiTheme = computed(() => themeState.name === 'gemini')
export const canGeminiAnimate = computed(() =>
  isGeminiTheme.value && !geminiMotionState.reducedMotion && !geminiMotionState.pageHidden
)
// Single primary motion budget: ambient stars & meteors rest while AI takeover magic runs
export const canGeminiAmbientAnimate = computed(() =>
  canGeminiAnimate.value && !geminiMotionState.takeoverActive
)
