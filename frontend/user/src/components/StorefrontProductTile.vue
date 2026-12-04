<template>
  <article
    class="group relative flex overflow-hidden"
    :class="variant === 'hero'
      ? 'min-h-[600px] flex-col md:min-h-[680px] md:flex-row'
      : 'min-h-[540px] flex-col text-center md:min-h-[560px]'"
    :style="tileStyle"
  >
    <div
      class="relative z-10 flex w-full flex-col justify-center md:justify-start"
      :class="variant === 'hero'
        ? 'px-6 pb-3 pt-12 md:w-[46%] md:items-start md:px-14 md:py-16 md:text-left lg:px-20'
        : 'px-6 pb-0 pt-10 md:px-10 md:pt-12'"
    >
      <div
        class="flex flex-col"
        :class="variant === 'hero'
          ? 'items-center text-center md:max-w-[640px] md:items-start md:text-left'
          : 'mx-auto max-w-[600px] items-center text-center'"
      >
        <div class="flex flex-wrap items-center justify-center gap-2 text-[12px] font-semibold tracking-[0.08em] text-muted-foreground" :class="variant === 'hero' ? 'md:justify-start' : ''">
          <span v-if="variant === 'hero'" class="rounded-full bg-primary/10 px-3 py-1 text-primary">
            {{ t('home.featured.title') }}
          </span>
          <span class="uppercase">{{ fulfillmentLabel }}</span>
          <span class="h-3 w-px bg-border" aria-hidden="true"></span>
          <span>{{ stockLabel }}</span>
        </div>

        <h3
          class="mt-4 text-balance font-semibold tracking-[-0.035em] text-foreground"
          :class="variant === 'hero'
            ? 'line-clamp-3 text-[38px] leading-[1.04] sm:text-[46px] md:text-[56px]'
            : 'line-clamp-2 text-[30px] leading-[1.06] sm:text-[36px] md:text-[40px]'"
        >
          {{ title }}
        </h3>

        <p
          v-if="description"
          class="mt-3 line-clamp-2 leading-snug text-muted-foreground"
          :class="variant === 'hero'
            ? 'max-w-[620px] text-[18px] sm:text-[22px] md:text-[28px]'
            : 'max-w-[560px] text-[17px] sm:text-[19px] md:text-[21px]'"
        >
          {{ description }}
        </p>

        <div class="mt-5 flex items-end justify-center gap-2.5" :class="variant === 'hero' ? 'md:justify-start' : ''">
          <span
            class="font-semibold tracking-[-0.02em] text-foreground tabular-nums"
            :class="variant === 'hero' ? 'text-[23px] md:text-[26px]' : 'text-[18px] md:text-[20px]'"
            :aria-label="t('products.priceAria', { price: priceAmountLabel })"
          >
            {{ priceAmountLabel }}
          </span>
          <span v-if="hasPromotionPrice(product)" class="pb-1 text-xs text-muted-foreground line-through">
            {{ formatPrice(product.price_amount, siteCurrency) }}
          </span>
        </div>
        <span v-if="priceSignal" class="mt-1.5 text-xs font-semibold text-primary">
          {{ priceSignal }}
        </span>

        <div class="mt-6 flex flex-wrap justify-center gap-3" :class="variant === 'hero' ? 'md:justify-start' : ''">
          <RouterLink
            :to="`/products/${product.slug}`"
            class="inline-flex items-center justify-center rounded-full bg-primary px-5 font-medium text-primary-foreground transition hover:bg-primary-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ui-focus-ring)]"
            :class="variant === 'hero' ? 'h-11 min-w-[112px] text-[16px]' : 'h-9 min-w-[92px] text-[14px]'"
          >
            {{ t('products.viewDetails') }}
          </RouterLink>
          <button
            type="button"
            class="inline-flex items-center justify-center rounded-full border border-primary/55 px-5 font-medium text-primary transition hover:bg-primary/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ui-focus-ring)] disabled:cursor-not-allowed disabled:opacity-50"
            :class="variant === 'hero' ? 'h-11 min-w-[96px] text-[16px]' : 'h-9 min-w-[82px] text-[14px]'"
            :disabled="soldOut"
            @click="$emit('quickBuy', product)"
          >
            {{ soldOut ? t('products.stockStatus.outOfStock') : t('products.quickBuy') }}
          </button>
        </div>
      </div>
    </div>

    <RouterLink
      :to="`/products/${product.slug}`"
      class="relative block min-h-[300px] flex-1 overflow-hidden focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[var(--ui-focus-ring)]"
      :class="variant === 'hero' ? 'md:min-h-0' : 'mt-4'"
      :aria-label="title"
    >
      <img
        v-if="displayImageSrc && !imageErrored"
        :src="displayImageSrc"
        :alt="title"
        loading="lazy"
        decoding="async"
        class="absolute inset-0 h-full w-full object-contain mix-blend-multiply transition-transform duration-700 ease-out group-hover:scale-[1.02] dark:mix-blend-normal"
        :class="variant === 'hero'
          ? 'p-8 sm:p-12 md:p-10 lg:p-16'
          : 'px-8 pb-4 pt-1 sm:px-12 md:px-14'"
        @error="handleImageError"
      />
      <div v-else class="absolute inset-0 grid place-items-center text-muted-foreground" role="img" :aria-label="title">
        <ImageIcon class="h-12 w-12" :stroke-width="1.4" aria-hidden="true" />
      </div>
      <span
        v-if="soldOut"
        class="absolute left-4 top-4 rounded-full bg-[var(--ui-danger)] px-3 py-1 text-[11px] font-semibold text-white shadow-sm"
      >
        {{ t('products.stockStatus.outOfStock') }}
      </span>
    </RouterLink>
  </article>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Image as ImageIcon } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl } from '../utils/image'
import { useLocalized, useProductLabels } from '../composables/useProduct'

const props = withDefaults(defineProps<{
  product: any
  index?: number
  variant?: 'hero' | 'promo'
}>(), {
  index: 0,
  variant: 'promo',
})

defineEmits<{
  quickBuy: [product: any]
}>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getFulfillmentTypeLabel,
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasPromotionRules,
  hasWholesalePrices,
} = useProductLabels()

const title = computed(() => getLocalizedText(props.product?.title))
const description = computed(() => getLocalizedText(props.product?.description))
const soldOut = computed(() => isSoldOut(props.product))
const fulfillmentLabel = computed(() => getFulfillmentTypeLabel(props.product?.fulfillment_type))
const stockLabel = computed(() => getStockStatusLabel(props.product))
const priceAmountLabel = computed(() => {
  const amount = hasPromotionPrice(props.product)
    ? getPromotionPriceAmount(props.product)
    : props.product?.price_amount
  return formatPrice(amount, siteCurrency.value)
})
const priceSignal = computed(() => {
  if (hasPromotionPrice(props.product)) return t('products.promotionTag')
  if (hasWholesalePrices(props.product)) return t('products.wholesaleTag')
  if (hasPromotionRules(props.product)) return t('products.promotionBadge')
  return ''
})

const tileStyle = computed(() => {
  const accents = ['var(--ui-accent)', 'var(--ui-success)', 'var(--ui-accent-warm)', 'var(--ui-info)']
  const accent = accents[(props.index ?? 0) % accents.length]
  const base = props.variant === 'hero'
    ? 'var(--ui-bg-elevated)'
    : (props.index ?? 0) % 2 === 0
      ? 'var(--ui-bg-soft)'
      : 'var(--ui-bg-elevated)'
  const percent = props.variant === 'hero' ? 4 : 7
  return { backgroundColor: `color-mix(in oklab, ${accent} ${percent}%, ${base})` }
})

const imageErrored = ref(false)
const attemptIdx = ref(0)
const imageCandidates = computed<string[]>(() => {
  const candidates: string[] = []
  const primary = getFirstImageUrl(props.product?.images)
  if (primary) candidates.push(primary)
  const categoryIcon = props.product?.category?.icon
  if (categoryIcon) {
    const resolved = getImageUrl(categoryIcon)
    if (resolved && resolved !== primary) candidates.push(resolved)
  }
  return candidates
})
const displayImageSrc = computed(() => imageCandidates.value[attemptIdx.value] ?? '')

watch(imageCandidates, () => {
  attemptIdx.value = 0
  imageErrored.value = false
}, { deep: true })

const handleImageError = () => {
  if (attemptIdx.value < imageCandidates.value.length - 1) {
    attemptIdx.value++
  } else {
    imageErrored.value = true
  }
}
</script>
