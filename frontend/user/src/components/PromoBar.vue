<template>
  <aside
    v-if="visible"
    class="promo-bar fixed inset-x-0 top-0 z-[55] h-[36px] overflow-hidden text-white"
    role="link"
    tabindex="0"
    :aria-label="text || t('promoBar.cta')"
    @click="go"
    @keydown.enter.prevent="go"
  >
    <div class="relative flex h-full min-w-0 items-center justify-center gap-2 px-3 pr-12 sm:gap-5 sm:px-12">
      <div v-if="hasCountdown" class="flex h-5 shrink-0 items-center gap-[2px] tabular-nums" aria-hidden="true">
        <template v-for="(unit, index) in units" :key="index">
          <span class="promo-digit">{{ unit }}</span>
          <span v-if="index < units.length - 1" class="promo-colon">:</span>
        </template>
      </div>

      <span
        class="min-w-0 truncate text-[11px] font-semibold leading-[18px] drop-shadow-[0_1px_2px_rgba(0,0,0,0.55)] sm:text-[12px]"
        :class="hasCountdown ? 'hidden sm:block' : 'block'"
      >
        {{ text }}
      </span>

      <span class="promo-cta">{{ t('promoBar.cta') }}</span>
    </div>

    <button
      type="button"
      class="absolute right-2 top-1/2 flex h-6 w-6 -translate-y-1/2 items-center justify-center rounded-full bg-transparent p-1 text-white/90 transition-colors hover:bg-white/10 hover:text-white sm:right-4"
      :aria-label="t('announcement.close')"
      @click.stop="close"
    >
      <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 17.19 17.19" aria-hidden="true">
        <path
          d="M15.8.12a.4.4 0 0 1 .56 0l.7.7a.4.4 0 0 1 0 .57l-7.2 7.2 7.2 7.2a.4.4 0 0 1 0 .57l-.7.7a.4.4 0 0 1-.56 0l-7.2-7.2-7.2 7.2a.4.4 0 0 1-.57 0l-.71-.7a.4.4 0 0 1 0-.57l7.2-7.2-7.2-7.2a.4.4 0 0 1 0-.57l.7-.7a.4.4 0 0 1 .57 0l7.2 7.2z"
          fill="currentColor"
        />
      </svg>
    </button>
  </aside>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import type { HomeAnnouncement } from '../composables/useAnnouncement'
import { useAppStore } from '../stores/app'

const props = defineProps<{
  announcement: HomeAnnouncement
}>()

const emit = defineEmits<{
  close: []
  'update:visible': [visible: boolean]
}>()

const { t, locale } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const now = ref(appStore.getServerTime())
let timer: number | undefined

const storageKey = computed(() => `promo_bar_closed:${props.announcement.version || 'default'}`)
const closed = ref(readClosed())

function readClosed(): boolean {
  try {
    return sessionStorage.getItem(storageKey.value) === '1'
  } catch {
    return false
  }
}

const text = computed(() => {
  const title = props.announcement.title || {}
  const raw = title[locale.value] || title['zh-CN'] || title['en-US'] || Object.values(title).find(Boolean) || ''
  return String(raw).replace(/<[^>]*>/g, '').trim()
})

const target = computed(() => {
  const raw = props.announcement.end_at
  if (!raw) return 0
  const value = Date.parse(raw)
  return Number.isFinite(value) ? value : 0
})

const remaining = computed(() => (target.value > 0 ? Math.max(0, target.value - now.value) : 0))
const hasCountdown = computed(() => target.value > 0)

const units = computed(() => {
  const total = Math.floor(remaining.value / 1000)
  const days = Math.min(99, Math.floor(total / 86400))
  const hours = Math.floor((total % 86400) / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const seconds = total % 60
  return [days, hours, minutes, seconds].map((value) => String(value).padStart(2, '0'))
})

const visible = computed(() => !closed.value && text.value !== '' && (!hasCountdown.value || remaining.value > 0))

watch(visible, (value) => {
  emit('update:visible', value)
  if (!value && timer) {
    window.clearInterval(timer)
    timer = undefined
  }
}, { immediate: true })

const go = () => {
  const link = props.announcement.link || '/products'
  if (/^https?:\/\//i.test(link)) {
    window.open(link, '_blank', 'noopener,noreferrer')
    return
  }
  void router.push(link.startsWith('/') ? link : `/${link}`)
}

const close = () => {
  closed.value = true
  try {
    sessionStorage.setItem(storageKey.value, '1')
  } catch {
    // 浏览器禁用存储时仅在当前组件生命周期内关闭
  }
  emit('close')
}

onMounted(() => {
  if (!visible.value) return
  timer = window.setInterval(() => {
    now.value = appStore.getServerTime()
  }, 1000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<style scoped>
.promo-bar {
  background:
    radial-gradient(640px 90px at 64% 120%, rgba(255, 92, 48, 0.58), transparent 72%),
    radial-gradient(900px 110px at 82% 115%, rgba(255, 171, 92, 0.25), transparent 70%),
    radial-gradient(900px 130px at 76% -40%, rgba(45, 103, 255, 0.42), transparent 72%),
    linear-gradient(90deg, #08090c 0%, #0a0b0f 55%, #07101d 78%, #08090c 100%);
  box-shadow: inset 0 -1px 0 rgba(255, 255, 255, 0.06);
}

.promo-bar::after {
  position: absolute;
  inset: 0;
  content: '';
  pointer-events: none;
  background-image: repeating-linear-gradient(90deg, rgba(255, 255, 255, 0.035) 0 1px, transparent 1px 6px);
  opacity: 0.35;
}

.promo-digit {
  display: flex;
  height: 20px;
  min-width: 20px;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 5px;
  background: rgba(255, 255, 255, 0.75);
  padding: 0 3px;
  color: #04202f;
  font-size: 10px;
  font-weight: 700;
  line-height: 10px;
}

.promo-colon {
  display: flex;
  width: 5px;
  height: 100%;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 11px;
  font-weight: 500;
  line-height: 11px;
  opacity: 0.4;
}

.promo-cta {
  display: inline-flex;
  height: 22px;
  flex-shrink: 0;
  align-items: center;
  border-radius: 6px;
  background: #fff;
  padding: 3px 7px;
  color: #000;
  font-size: 10px;
  font-weight: 600;
  line-height: 14px;
  white-space: nowrap;
}
</style>
