<template>
  <article
    class="group relative flex flex-col overflow-hidden text-center"
    :class="variant === 'hero'
      ? 'min-h-[620px] md:min-h-[700px]'
      : 'min-h-[520px] md:min-h-[580px]'"
    :style="tileStyle"
  >
    <div
      class="relative z-10 mx-auto flex w-full max-w-[820px] flex-col items-center px-6"
      :class="variant === 'hero' ? 'pt-16 md:pt-20' : 'pt-12 md:pt-14'"
    >
      <div class="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-[12px] font-medium text-muted-foreground">
        <span v-if="variant === 'hero'" class="text-foreground">{{ t('home.featured.title') }}</span>
        <span v-if="variant === 'hero'" class="h-0.5 w-0.5 rounded-full bg-current opacity-50"></span>
        <span>{{ fulfillmentLabel }}</span>
        <span class="h-0.5 w-0.5 rounded-full bg-current opacity-50"></span>
        <span>{{ stockLabel }}</span>
      </div>

      <h3
        class="mt-4 text-balance font-semibold tracking-[-0.045em] text-foreground"
        :class="variant === 'hero'
          ? 'line-clamp-3 text-[40px] leading-[1.02] sm:text-[48px] md:text-[56px]'
          : 'line-clamp-2 text-[32px] leading-[1.05] sm:text-[38px] md:text-[40px]'"
      >
        {{ title }}
      </h3>

      <p
        v-if="description"
        class="mt-4 line-clamp-2 max-w-[650px] text-[17px] leading-[1.45] text-muted-foreground md:text-[21px]"
      >
        {{ description }}
      </p>

      <div class="mt-5 flex items-end justify-center gap-2.5">
        <span
          class="font-semibold tabular-nums tracking-[-0.02em] text-foreground"
          :class="variant === 'hero' ? 'text-[23px] md:text-[26px]' : 'text-[18px] md:text-[20px]'"
          :aria-label="t('products.priceAria', { price: priceAmountLabel })"
        >
          {{ priceAmountLabel }}
        </span>
        <span v-if="hasPromotionPrice(product)" class="pb-1 text-[12px] text-muted-foreground line-through">
          {{ formatPrice(product.price_amount, siteCurrency) }}
        </span>
      </div>
      <span v-if="priceSignal" class="mt-1 text-[12px] font-medium text-primary">
        {{ priceSignal }}
      </span>

      <div class="mt-6 flex flex-wrap justify-center gap-3">
        <RouterLink
          :to="`/products/${product.slug}`"
          class="inline-flex h-11 min-w-[112px] items-center justify-center rounded-full bg-primary px-5 text-[16px] font-medium text-primary-foreground transition hover:bg-primary-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ui-focus-ring)]"
        >
          {{ t('products.viewDetails') }}
        </RouterLink>
        <button
          type="button"
          class="inline-flex h-11 min-w-[96px] items-center justify-center rounded-full border border-primary px-5 text-[16px] font-medium text-primary transition hover:bg-primary/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ui-focus-ring)] disabled:cursor-not-allowed disabled:opacity-50"
          :disabled="soldOut"
          @click="$emit('quickBuy', product)"
        >
          {{ soldOut ? t('products.stockStatus.outOfStock') : t('products.quickBuy') }}
        </button>
      </div>
    </div>

    <RouterLink
      :to="`/products/${product.slug}`"
      class="relative mt-7 block min-h-[250px] flex-1 overflow-hidden focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[var(--ui-focus-ring)] md:mt-9 md:min-h-[300px]"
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
          ? 'px-8 pb-10 pt-2 sm:px-16 md:px-24'
          : 'px-8 pb-8 pt-1 sm:px-16 md:px-20'"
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
  const base = props.variant === 'hero'
    ? 'var(--ui-bg-elevated)'
    : (props.index ?? 0) % 2 === 0
      ? 'var(--ui-bg-soft)'
      : 'var(--ui-bg-elevated)'
  return { backgroundColor: base }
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
