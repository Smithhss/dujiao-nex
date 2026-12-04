<template>
  <span :class="shellClass" aria-hidden="true">
    <span class="pointer-events-none absolute inset-0 bg-[linear-gradient(150deg,rgba(255,255,255,0.34),rgba(255,255,255,0)_48%)]"></span>
    <svg class="relative z-10" viewBox="0 0 24 24" fill="none" :class="iconClass">
      <rect
        x="5.6"
        y="7.2"
        width="9.4"
        height="12.2"
        rx="2.6"
        transform="rotate(-14 10.3 13.3)"
        stroke="white"
        stroke-opacity=".38"
        stroke-width="1.3"
      />
      <rect
        x="9.1"
        y="5.3"
        width="9.6"
        height="13.2"
        rx="2.6"
        fill="white"
        fill-opacity=".13"
        stroke="white"
        stroke-width="1.45"
      />
      <path d="M12.1 9.6h4.2M12.1 12.4h2.9" stroke="white" stroke-width="1.45" stroke-linecap="round" />
      <circle cx="17.4" cy="6.4" r="1.15" fill="#ffd8d4" />
    </svg>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  size?: 'sm' | 'md' | 'lg'
}>(), {
  size: 'sm',
})

const shellClass = computed(() => {
  const sizes = {
    sm: 'h-7 w-7 rounded-[8px]',
    md: 'h-8 w-8 rounded-[9px]',
    lg: 'h-10 w-10 rounded-[12px]',
  }
  return [
    'relative inline-grid flex-none place-items-center overflow-hidden',
    sizes[props.size],
    'bg-[linear-gradient(145deg,#f2665a_0%,#e2382f_48%,#c72920_100%)]',
    'shadow-[0_8px_18px_-10px_rgba(226,56,47,0.85),0_1px_1px_rgba(255,255,255,0.28)_inset]',
    'ring-1 ring-black/[0.06]',
  ].join(' ')
})

const iconClass = computed(() => ({
  sm: 'h-[21px] w-[21px]',
  md: 'h-6 w-6',
  lg: 'h-[30px] w-[30px]',
}[props.size]))
</script>
