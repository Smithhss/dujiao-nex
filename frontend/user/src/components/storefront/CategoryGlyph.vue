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
    <svg
      v-else-if="brandPath"
      class="relative z-10"
      :class="iconClass"
      viewBox="0 0 24 24"
      fill="currentColor"
      fill-rule="evenodd"
      clip-rule="evenodd"
      aria-hidden="true"
    >
      <path :d="brandPath" />
    </svg>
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
import { Apple, Gem, Grid2X2, Image, Layers3, MousePointer2, Music4, SquareTerminal } from 'lucide-vue-next'

const BRAND_PATHS = {
  openai: 'M9.205 8.658v-2.26c0-.19.072-.333.238-.428l4.543-2.616c.619-.357 1.356-.523 2.117-.523 2.854 0 4.662 2.212 4.662 4.566 0 .167 0 .357-.024.547l-4.71-2.759a.797.797 0 00-.856 0l-5.97 3.473zm10.609 8.8V12.06c0-.333-.143-.57-.429-.737l-5.97-3.473 1.95-1.118a.433.433 0 01.476 0l4.543 2.617c1.309.76 2.189 2.378 2.189 3.948 0 1.808-1.07 3.473-2.76 4.163zM7.802 12.703l-1.95-1.142c-.167-.095-.239-.238-.239-.428V5.899c0-2.545 1.95-4.472 4.591-4.472 1 0 1.927.333 2.712.928L8.23 5.067c-.285.166-.428.404-.428.737v6.898zM12 15.128l-2.795-1.57v-3.33L12 8.658l2.795 1.57v3.33L12 15.128zm1.796 7.23c-1 0-1.927-.332-2.712-.927l4.686-2.712c.285-.166.428-.404.428-.737v-6.898l1.974 1.142c.167.095.238.238.238.428v5.233c0 2.545-1.974 4.472-4.614 4.472zm-5.637-5.303l-4.544-2.617c-1.308-.761-2.188-2.378-2.188-3.948A4.482 4.482 0 014.21 6.327v5.423c0 .333.143.571.428.738l5.947 3.449-1.95 1.118a.432.432 0 01-.476 0zm-.262 3.9c-2.688 0-4.662-2.021-4.662-4.519 0-.19.024-.38.047-.57l4.686 2.71c.286.167.571.167.856 0l5.97-3.448v2.26c0 .19-.07.333-.237.428l-4.543 2.616c-.619.357-1.356.523-2.117.523zm5.899 2.83a5.947 5.947 0 005.827-4.756C22.287 18.339 24 15.84 24 13.296c0-1.665-.713-3.282-1.998-4.448.119-.5.19-.999.19-1.498 0-3.401-2.759-5.947-5.946-5.947-.642 0-1.26.095-1.88.31A5.962 5.962 0 0010.205 0a5.947 5.947 0 00-5.827 4.757C1.713 5.447 0 7.945 0 10.49c0 1.666.713 3.283 1.998 4.448-.119.5-.19 1-.19 1.499 0 3.401 2.759 5.946 5.946 5.946.642 0 1.26-.095 1.88-.309a5.96 5.96 0 004.162 1.713z',
  claude: 'M4.709 15.955l4.72-2.647.08-.23-.08-.128H9.2l-.79-.048-2.698-.073-2.339-.097-2.266-.122-.571-.121L0 11.784l.055-.352.48-.321.686.06 1.52.103 2.278.158 1.652.097 2.449.255h.389l.055-.157-.134-.098-.103-.097-2.358-1.596-2.552-1.688-1.336-.972-.724-.491-.364-.462-.158-1.008.656-.722.881.06.225.061.893.686 1.908 1.476 2.491 1.833.365.304.145-.103.019-.073-.164-.274-1.355-2.446-1.446-2.49-.644-1.032-.17-.619a2.97 2.97 0 01-.104-.729L6.283.134 6.696 0l.996.134.42.364.62 1.414 1.002 2.229 1.555 3.03.456.898.243.832.091.255h.158V9.01l.128-1.706.237-2.095.23-2.695.08-.76.376-.91.747-.492.584.28.48.685-.067.444-.286 1.851-.559 2.903-.364 1.942h.212l.243-.242.985-1.306 1.652-2.064.73-.82.85-.904.547-.431h1.033l.76 1.129-.34 1.166-1.064 1.347-.881 1.142-1.264 1.7-.79 1.36.073.11.188-.02 2.856-.606 1.543-.28 1.841-.315.833.388.091.395-.328.807-1.969.486-2.309.462-3.439.813-.042.03.049.061 1.549.146.662.036h1.622l3.02.225.79.522.474.638-.079.485-1.215.62-1.64-.389-3.829-.91-1.312-.329h-.182v.11l1.093 1.068 2.006 1.81 2.509 2.33.127.578-.322.455-.34-.049-2.205-1.657-.851-.747-1.926-1.62h-.128v.17l.444.649 2.345 3.521.122 1.08-.17.353-.608.213-.668-.122-1.374-1.925-1.415-2.167-1.143-1.943-.14.08-.674 7.254-.316.37-.729.28-.607-.461-.322-.747.322-1.476.389-1.924.315-1.53.286-1.9.17-.632-.012-.042-.14.018-1.434 1.967-2.18 2.945-1.726 1.845-.414.164-.717-.37.067-.662.401-.589 2.388-3.036 1.44-1.882.93-1.086-.006-.158h-.055L4.132 18.56l-1.13.146-.487-.456.061-.746.231-.243 1.908-1.312-.006.006z',
  grok: 'M9.27 15.29l7.978-5.897c.391-.29.95-.177 1.137.272.98 2.369.542 5.215-1.41 7.169-1.951 1.954-4.667 2.382-7.149 1.406l-2.711 1.257c3.889 2.661 8.611 2.003 11.562-.953 2.341-2.344 3.066-5.539 2.388-8.42l.006.007c-.983-4.232.242-5.924 2.75-9.383.06-.082.12-.164.179-.248l-3.301 3.305v-.01L9.267 15.292M7.623 16.723c-2.792-2.67-2.31-6.801.071-9.184 1.761-1.763 4.647-2.483 7.166-1.425l2.705-1.25a7.808 7.808 0 00-1.829-1A8.975 8.975 0 005.984 5.83c-2.533 2.536-3.33 6.436-1.962 9.764 1.022 2.487-.653 4.246-2.34 6.022-.599.63-1.199 1.259-1.682 1.925l7.62-6.815',
  codex: 'M8.086.457a6.105 6.105 0 013.046-.415c1.333.153 2.521.72 3.564 1.7a.117.117 0 00.107.029c1.408-.346 2.762-.224 4.061.366l.063.03.154.076c1.357.703 2.33 1.77 2.918 3.198.278.679.418 1.388.421 2.126a5.655 5.655 0 01-.18 1.631.167.167 0 00.04.155 5.982 5.982 0 011.578 2.891c.385 1.901-.01 3.615-1.183 5.14l-.182.22a6.063 6.063 0 01-2.934 1.851.162.162 0 00-.108.102c-.255.736-.511 1.364-.987 1.992-1.199 1.582-2.962 2.462-4.948 2.451-1.583-.008-2.986-.587-4.21-1.736a.145.145 0 00-.14-.032c-.518.167-1.04.191-1.604.185a5.924 5.924 0 01-2.595-.622 6.058 6.058 0 01-2.146-1.781c-.203-.269-.404-.522-.551-.821a7.74 7.74 0 01-.495-1.283 6.11 6.11 0 01-.017-3.064.166.166 0 00.008-.074.115.115 0 00-.037-.064 5.958 5.958 0 01-1.38-2.202 5.196 5.196 0 01-.333-1.589 6.915 6.915 0 01.188-2.132c.45-1.484 1.309-2.648 2.577-3.493.282-.188.55-.334.802-.438.286-.12.573-.22.861-.304a.129.129 0 00.087-.087A6.016 6.016 0 015.635 2.31C6.315 1.464 7.132.846 8.086.457zm-.804 7.85a.848.848 0 00-1.473.842l1.694 2.965-1.688 2.848a.849.849 0 001.46.864l1.94-3.272a.849.849 0 00.007-.854l-1.94-3.393zm5.446 6.24a.849.849 0 000 1.695h4.848a.849.849 0 000-1.696h-4.848z',
} as const

const props = withDefaults(defineProps<{
  label?: string
  image?: string
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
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
  if (label.includes('gemini')) return Gem
  if (label.includes('api')) return SquareTerminal
  if (label.includes('midjourney')) return Image
  if (label.includes('suno')) return Music4
  if (label.includes('cursor')) return MousePointer2
  if (label.includes('apple')) return Apple
  return Layers3
})

const brandPath = computed(() => {
  const label = normalizedLabel.value
  if (label.includes('codex')) return BRAND_PATHS.codex
  if (label.includes('claude') || label.includes('anthropic')) return BRAND_PATHS.claude
  if (label.includes('grok') || label.includes('xai')) return BRAND_PATHS.grok
  if (label.includes('gpt') || label.includes('chat') || label.includes('openai')) return BRAND_PATHS.openai
  return ''
})

const shellClass = computed(() => {
  const sizes = {
    xs: 'h-6 w-6 rounded-[7px]',
    sm: 'h-10 w-10 rounded-[11px]',
    md: 'h-[56px] w-[56px] rounded-[16px]',
    lg: 'h-20 w-20 rounded-[21px]',
    xl: 'h-28 w-28 rounded-[28px] sm:h-36 sm:w-36 sm:rounded-[34px]',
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
  xl: 'h-14 w-14 sm:h-[72px] sm:w-[72px]',
}[props.size]))

const imagePaddingClass = computed(() => ({
  xs: 'p-1',
  sm: 'p-1.5',
  md: 'p-2.5',
  lg: 'p-3.5',
  xl: 'p-4',
}[props.size]))
</script>
