<template>
  <span :class="shellClass" aria-hidden="true">
    <span class="pointer-events-none absolute inset-0 bg-[linear-gradient(145deg,rgba(255,255,255,0.92),rgba(255,255,255,0)_56%)]"></span>
    <span class="pointer-events-none absolute inset-0 rounded-[inherit] ring-1 ring-inset ring-white/60 dark:ring-white/[0.04]"></span>
    <img
      v-if="image && !imageFailed"
      :src="image"
      :alt="label"
      loading="lazy"
      class="relative z-10 h-full w-full object-contain"
      :class="imagePaddingClass"
      @error="imageFailed = true"
    />
    <component
      :is="iconComponent"
      v-else
      class="relative z-10"
      :class="iconClass"
      :stroke-width="1.75"
    />
  </span>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Apple, Asterisk, Bot, Gem, Grid2X2, Image, Layers3, MousePointer2, Music4, SquareTerminal, WandSparkles } from 'lucide-vue-next'

const props = withDefaults(defineProps<{
  label?: string
  image?: string
  size?: 'xs' | 'sm' | 'md' | 'lg'
  variant?: 'tile' | 'plain'
}>(), {
  label: '',
  image: '',
  size: 'md',
  variant: 'tile',
})

const imageFailed = ref(false)
watch(() => props.image, () => {
  imageFailed.value = false
})

const normalizedLabel = computed(() => props.label.trim().toLowerCase())
const tone = computed(() => {
  const label = normalizedLabel.value
  if (!label || label.includes('全部') || label.includes('all')) return 'neutral'
  if (label.includes('gpt') || label.includes('chat') || label.includes('openai')) return 'green'
  if (label.includes('grok')) return 'slate'
  if (label.includes('claude')) return 'amber'
  if (label.includes('gemini')) return 'blue'
  if (label.includes('api') || label.includes('codex')) return 'teal'
  if (label.includes('midjourney') || label.includes('suno')) return 'red'
  if (label.includes('apple')) return 'neutral'
  if (label.includes('cursor')) return 'violet'
  return 'neutral'
})

const iconComponent = computed(() => {
  const label = normalizedLabel.value
  if (!label || label.includes('全部') || label.includes('all')) return Grid2X2
  if (label.includes('gpt') || label.includes('chat') || label.includes('openai')) return Bot
  if (label.includes('grok')) return WandSparkles
  if (label.includes('claude')) return Asterisk
  if (label.includes('gemini')) return Gem
  if (label.includes('api') || label.includes('codex')) return SquareTerminal
  if (label.includes('midjourney')) return Image
  if (label.includes('suno')) return Music4
  if (label.includes('cursor')) return MousePointer2
  if (label.includes('apple')) return Apple
  return Layers3
})

const shellClass = computed(() => {
  const sizes = {
    xs: 'h-6 w-6 rounded-[7px]',
    sm: 'h-10 w-10 rounded-[11px]',
    md: 'h-[56px] w-[56px] rounded-[16px]',
    lg: 'h-20 w-20 rounded-[21px]',
  }
  const tones: Record<string, string> = {
    neutral: 'bg-[linear-gradient(150deg,#f7f8fa,#eceff3)] text-[#2a2d31] ring-black/[0.06] dark:bg-[linear-gradient(150deg,#2b2d31,#202226)] dark:text-white/85 dark:ring-white/10',
    blue: 'bg-[linear-gradient(150deg,#f0f8ff,#e3f1ff)] text-[#1677c8] ring-[#1677c8]/10 dark:bg-[linear-gradient(150deg,#12344d,#0f293d)] dark:text-[#7cc7ff] dark:ring-[#7cc7ff]/15',
    red: 'bg-[linear-gradient(150deg,#fff5f3,#ffe9e5)] text-[#df3328] ring-[#df3328]/10 dark:bg-[linear-gradient(150deg,#46201d,#351918)] dark:text-[#ff8981] dark:ring-[#ff8981]/15',
    amber: 'bg-[linear-gradient(150deg,#fffaf0,#fff0cf)] text-[#b77900] ring-[#b77900]/10 dark:bg-[linear-gradient(150deg,#3a2d14,#2d230f)] dark:text-[#f4c967] dark:ring-[#f4c967]/15',
    teal: 'bg-[linear-gradient(150deg,#f1fcf7,#def7ea)] text-[#128a57] ring-[#128a57]/10 dark:bg-[linear-gradient(150deg,#123b2a,#0e2d21)] dark:text-[#72dfa8] dark:ring-[#72dfa8]/15',
    green: 'bg-[linear-gradient(150deg,#f0fbf5,#dcf6e7)] text-[#0f8f5f] ring-[#0f8f5f]/10 dark:bg-[linear-gradient(150deg,#123b2a,#0e2d21)] dark:text-[#72dfa8] dark:ring-[#72dfa8]/15',
    slate: 'bg-[linear-gradient(150deg,#f6f7f9,#e8eaee)] text-[#33373d] ring-black/[0.06] dark:bg-[linear-gradient(150deg,#2a2c30,#1f2125)] dark:text-white/80 dark:ring-white/10',
    violet: 'bg-[linear-gradient(150deg,#f7f4ff,#eae4ff)] text-[#6d53d3] ring-[#6d53d3]/10 dark:bg-[linear-gradient(150deg,#2a2342,#211c34)] dark:text-[#c4b5fd] dark:ring-[#c4b5fd]/15',
  }
  const variantClass = props.variant === 'tile'
    ? 'shadow-[0_10px_22px_-16px_rgba(0,0,0,0.42)] ring-1'
    : 'ring-0'
  return ['relative inline-grid flex-none place-items-center overflow-hidden', sizes[props.size], tones[tone.value], variantClass].join(' ')
})

const iconClass = computed(() => ({
  xs: 'h-3.5 w-3.5',
  sm: 'h-5 w-5',
  md: 'h-[25px] w-[25px]',
  lg: 'h-8 w-8',
}[props.size]))

const imagePaddingClass = computed(() => ({
  xs: 'p-1',
  sm: 'p-1.5',
  md: 'p-2.5',
  lg: 'p-3.5',
}[props.size]))
</script>
