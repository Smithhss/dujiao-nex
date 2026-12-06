<template>
  <article
    class="group relative flex h-full flex-col overflow-hidden rounded-[18px] bg-card text-left ring-1 ring-black/[0.04] transition duration-500 hover:-translate-y-1.5 hover:shadow-[0_28px_56px_-34px_rgba(0,0,0,0.42)] hover:ring-black/[0.08] dark:ring-white/[0.06] dark:hover:ring-white/[0.12] theme-slide-up sm:rounded-[24px]"
    :class="isSoldOut(product)
      ? 'cursor-default opacity-70'
      : 'cursor-pointer'"
    :style="{ animationDelay: `${index * animationStep}ms` }"
    @click="$emit('click', product.slug)"
  >
    <div class="relative aspect-[1.06/1] shrink-0 overflow-hidden bg-[linear-gradient(180deg,#fafafc_0%,#f3f3f6_100%)] dark:bg-[linear-gradient(180deg,#25272b_0%,#1d1f23_100%)] sm:aspect-[1.14/1]">
      <div class="absolute inset-0 flex items-center justify-center p-4 sm:p-8">
        <div
          v-if="brandGlyphLabel"
          class="relative flex items-center justify-center"
          role="img"
          :aria-label="getLocalizedText(product.title)"
        >
          <span class="pointer-events-none absolute h-28 w-28 rounded-full bg-white/75 blur-2xl dark:bg-white/[0.05] sm:h-40 sm:w-40"></span>
          <CategoryGlyph
            :label="brandGlyphLabel"
            size="xl"
            class="relative transition-transform duration-700 ease-out group-hover:-translate-y-1 group-hover:scale-[1.045]"
          />
        </div>
        <img v-else-if="displayImageSrc && !imageErrored" :src="displayImageSrc"
          :alt="getLocalizedText(product.title)" loading="lazy" decoding="async"
          class="h-full w-full max-h-[84%] max-w-[84%] object-contain transition-transform duration-700 ease-out sm:max-h-[82%] sm:max-w-[82%]"
          :class="isSoldOut(product) ? 'grayscale' : 'group-hover:scale-[1.045] group-hover:-translate-y-0.5'"
          @error="handleImageError" />
        <div v-else class="flex h-full w-full items-center justify-center text-[#a1a7ae]" role="img"
          :aria-label="getLocalizedText(product.title)">
          <ImageIcon class="h-12 w-12 md:h-14 md:w-14" :stroke-width="1.15" aria-hidden="true" />
        </div>
      </div>

      <span
        v-if="isSoldOut(product)"
        class="absolute right-3 top-3 rounded-full bg-[#1d1d1f]/85 px-2 py-1 text-[9px] font-semibold text-white backdrop-blur-md sm:right-4 sm:top-4 sm:px-2.5 sm:text-[10px]"
      >
        {{ t('products.stockStatus.outOfStock') }}
      </span>
    </div>

    <div class="flex flex-1 flex-col px-3 pb-4 pt-3 sm:px-6 sm:pb-6 sm:pt-4">
      <div v-if="product.category?.name || (product.tags && product.tags.length)" class="mb-1.5 flex items-center justify-between gap-2 sm:mb-2 sm:gap-3">
        <span v-if="product.category?.name" class="min-w-0 truncate text-[9px] font-semibold uppercase tracking-[0.08em] text-muted-foreground sm:text-[10px]">
          {{ getLocalizedText(product.category.name) }}
        </span>
        <span v-if="product.tags && product.tags.length" class="hidden min-w-0 truncate text-[10px] font-medium text-muted-foreground/80 sm:block">
          {{ product.tags[0] }}
        </span>
      </div>

      <h3 class="line-clamp-3 text-[13px] font-semibold leading-[1.4] tracking-[-0.02em] text-foreground sm:line-clamp-2 sm:text-[18px] sm:leading-[1.38] sm:tracking-[-0.025em]">
        {{ getLocalizedText(product.title) }}
      </h3>

      <div class="mt-2 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[10px] text-muted-foreground sm:mt-2.5 sm:gap-x-2 sm:gap-y-1 sm:text-[11px]">
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
        <span class="h-0.5 w-0.5 rounded-full bg-current opacity-50"></span>
        <span>{{ getPurchaseTypeLabel(product.purchase_type) }}</span>
      </div>

      <div class="mt-auto flex items-end justify-between gap-2 pt-4 sm:gap-3 sm:pt-5">
        <div class="min-w-0">
          <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
            <span
              v-if="hasPromotionPrice(product)"
              class="text-[15px] font-semibold tracking-[-0.04em] text-[#df3328] dark:text-[#ff8981] sm:text-[19px]"
              :aria-label="t('products.promotionPriceAria', { price: formatPrice(getPromotionPriceAmount(product), siteCurrency) })"
            >
              {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
            </span>
            <span
              v-else
              class="text-[15px] font-semibold tracking-[-0.04em] text-foreground sm:text-[19px]"
              :aria-label="t('products.priceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
            >
              {{ formatPrice(product.price_amount, siteCurrency) }}
            </span>
            <span
              v-if="hasPromotionPrice(product)"
              class="text-[11px] text-muted-foreground line-through"
              :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
            >{{ formatPrice(product.price_amount, siteCurrency) }}</span>
          </div>

          <div v-if="hasPromotionPrice(product)" class="mt-1 flex flex-wrap items-center gap-1.5">
            <span class="text-[10px] font-semibold text-[#df3328] dark:text-[#ff8981]">
              {{ t('products.promotionTag') }}
            </span>
          </div>
          <div v-else-if="hasWholesalePrices(product)" class="mt-1 flex flex-wrap items-center gap-1.5">
            <span class="text-[10px] font-medium text-muted-foreground">{{ t('products.wholesaleTag') }}</span>
          </div>
          <div v-else-if="hasPromotionRules(product)" class="mt-1 flex flex-wrap items-center gap-1.5">
            <span class="text-[10px] font-medium text-muted-foreground">{{ t('products.promotionBadge') }}</span>
          </div>
        </div>

        <button
          type="button"
          class="inline-flex h-8 flex-none items-center gap-1 rounded-full bg-foreground px-2.5 text-[10px] font-semibold text-background transition duration-300 hover:-translate-y-px hover:opacity-85 active:scale-[0.97] disabled:cursor-not-allowed disabled:opacity-40 sm:h-9 sm:gap-1.5 sm:px-3.5 sm:text-[11px]"
          :aria-label="t('products.quickBuyAria')"
          :disabled="isSoldOut(product)"
          @click.stop="$emit('quickBuy', product)"
        >
          <ShoppingBag class="hidden h-3 w-3 sm:block" aria-hidden="true" />
          {{ t('products.quickBuy') }}
        </button>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Image as ImageIcon, ShoppingBag } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl } from '../utils/image'
import { useLocalized, useProductLabels } from '../composables/useProduct'
import CategoryGlyph from './storefront/CategoryGlyph.vue'

const props = withDefaults(defineProps<{
  product: any
  index?: number
  maxTags?: number
  animationStep?: number
}>(), {
  index: 0,
  maxTags: 2,
  animationStep: 50,
})

defineEmits<{
  click: [slug: string]
  quickBuy: [product: any]
}>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getPurchaseTypeLabel,
  getFulfillmentTypeLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasPromotionRules,
  hasWholesalePrices,
} = useProductLabels()

const imageErrored = ref(false)
const attemptIdx = ref(0)

const brandGlyphLabel = computed(() => {
  const category = getLocalizedText(props.product?.category?.name)
  const title = getLocalizedText(props.product?.title)
  const source = `${category} ${title}`
  if (!/(chatgpt|chat\s*gpt|\bgpt\b|openai|codex|claude|anthropic|grok|xai)/i.test(source)) {
    return ''
  }
  return category || title
})

const imageCandidates = computed<string[]>(() => {
  const arr: string[] = []
  const primary = getFirstImageUrl(props.product?.images)
  if (primary) arr.push(primary)
  const categoryIcon = props.product?.category?.icon
  if (categoryIcon) {
    const resolved = getImageUrl(categoryIcon)
    if (resolved && resolved !== primary) arr.push(resolved)
  }
  return arr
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
