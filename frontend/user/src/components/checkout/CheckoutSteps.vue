<template>
  <ol
    class="flex list-none items-center gap-2"
    :aria-label="t('checkoutSteps.label')"
  >
    <template v-for="(step, idx) in steps" :key="step.key">
      <li
        class="flex min-w-0 items-center gap-2.5"
        :class="idx === 0 ? '' : 'flex-1'"
        :aria-current="step.status === 'current' ? 'step' : undefined"
      >
        <div class="flex min-w-0 flex-1 items-center gap-2.5">
          <div
            v-if="idx > 0"
            aria-hidden="true"
            class="h-px flex-1 rounded-full transition-colors"
            :class="step.status !== 'upcoming' ? 'bg-foreground/55' : 'bg-black/10 dark:bg-white/10'"
          ></div>
          <span
            class="grid h-6 w-6 flex-none place-items-center rounded-full border text-[11px] font-semibold transition-colors"
            :class="step.status === 'current'
              ? 'border-foreground bg-foreground text-background'
              : step.status === 'done'
                ? 'border-foreground/20 bg-foreground/10 text-foreground'
                : 'border-black/10 text-muted-foreground dark:border-white/15'"
          >
            <Check v-if="step.status === 'done'" class="h-3 w-3" :stroke-width="2.4" />
            <span v-else>{{ idx + 1 }}</span>
          </span>
          <span
            class="inline truncate text-[11.5px] font-medium sm:text-[12.5px]"
            :class="step.status === 'current'
              ? 'text-foreground'
              : step.status === 'done'
                ? 'text-foreground/70'
                : 'text-muted-foreground'"
          >
            {{ step.label }}
          </span>
        </div>
      </li>
    </template>
  </ol>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'

type StepKey = 'cart' | 'checkout' | 'payment'
type StepStatus = 'done' | 'current' | 'upcoming'

const props = withDefaults(
  defineProps<{
    currentStep: StepKey
    stepKeys?: StepKey[]
  }>(),
  {
    stepKeys: () => ['cart', 'checkout', 'payment'],
  },
)

const { t } = useI18n()

const steps = computed(() => {
  const activeIdx = props.stepKeys.indexOf(props.currentStep)
  if (activeIdx < 0 && import.meta.env.DEV) {
    const brandWarn = (globalThis as any).console?.warn?.bind(console)
    brandWarn?.(`[CheckoutSteps] currentStep "${props.currentStep}" not found in stepKeys`, props.stepKeys)
  }
  return props.stepKeys.map((key, idx) => {
    const status: StepStatus = activeIdx < 0
      ? 'upcoming'
      : idx < activeIdx
        ? 'done'
        : idx === activeIdx
          ? 'current'
          : 'upcoming'
    return { key, label: t(`${key}.title`), status }
  })
})
</script>
