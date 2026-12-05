<template>
  <article
    class="group relative flex h-full flex-col overflow-hidden rounded-[28px] bg-card text-left shadow-[0_2px_12px_rgba(0,0,0,0.08)] transition duration-300 hover:-translate-y-1 hover:shadow-[0_20px_48px_-28px_rgba(0,0,0,0.32)] dark:shadow-[0_2px_12px_rgba(0,0,0,0.35)] theme-slide-up"
    :class="isSoldOut(product)
      ? 'cursor-default opacity-70'
      : 'cursor-pointer'"
    :style="{ animationDelay: `${index * animationStep}ms` }"
    @click="$emit('click', product.slug)"
  >
    <div class="relative aspect-[1.06/1] shrink-0 overflow-hidden bg-[radial-gradient(circle_at_50%_28%,#ffffff_0%,#f7f7f9_62%,#f0f1f3_100%)] dark:bg-[radial-gradient(circle_at_50%_28%,#2d2f34_0%,#24262b_60%,#1c1e22_100%)]">
      <div class="absolute inset-0 flex items-center justify-center p-6 sm:p-7">
        <img v-if="displayImageSrc && !imageErrored" :src="displayImageSrc"
          :alt="getLocalizedText(product.title)" loading="lazy" decoding="async"
          class="h-full w-full object-contain transition-transform duration-700 ease-out"
          :class="isSoldOut(product) ? 'grayscale' : 'group-hover:scale-[1.035]'"
          @error="handleImageError" />
        <div v-else class="flex h-full w-full items-center justify-center text-[#a1a7ae]" role="img"
          :aria-label="getLocalizedText(product.title)">
          <ImageIcon class="h-12 w-12 md:h-14 md:w-14" :stroke-width="1.15" aria-hidden="true" />
        </div>
      </div>

      <span
        v-if="isSoldOut(product)"
        class="absolute right-5 top-5 rounded-full bg-[#1a1a1a]/85 px-3 py-1 text-[11px] font-semibold text-white backdrop-blur-md"
      >
        {{ t('products.stockStatus.outOfStock') }}
      </span>
    </div>

    <div class="flex flex-1 flex-col px-6 pb-6 pt-5">
      <div v-if="product.category?.name || (product.tags && product.tags.length)" class="mb-2 flex items-center justify-between gap-3">
        <span v-if="product.category?.name" class="min-w-0 truncate text-[11px] font-semibold tracking-[0.01em] text-[#bf4800] dark:text-[#ffb27a]">
          {{ getLocalizedText(product.category.name) }}
        </span>
        <span v-if="product.tags && product.tags.length" class="min-w-0 truncate text-[11px] text-muted-foreground">
          {{ product.tags[0] }}
        </span>
      </div>

      <h3 class="line-clamp-2 text-[19px] font-semibold leading-[1.28] tracking-[-0.025em] text-foreground md:text-[20px]">
        {{ getLocalizedText(product.title) }}
      </h3>

      <div class="mt-3 flex flex-wrap items-center gap-x-2 gap-y-1 text-[12px] text-muted-foreground">
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
        <span class="h-0.5 w-0.5 rounded-full bg-current opacity-50"></span>
        <span>{{ getPurchaseTypeLabel(product.purchase_type) }}</span>
      </div>

      <div class="mt-auto flex items-end justify-between gap-4 pt-6">
        <div class="min-w-0">
          <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
            <span
              v-if="hasPromotionPrice(product)"
              class="text-[20px] font-semibold tracking-[-0.035em] text-[#df3328] dark:text-[#ff8981]"
              :aria-label="t('products.promotionPriceAria', { price: formatPrice(getPromotionPriceAmount(product), siteCurrency) })"
            >
              {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
            </span>
            <span
              v-else
              class="text-[20px] font-semibold tracking-[-0.035em] text-foreground"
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
          class="inline-flex h-10 flex-none items-center gap-1 rounded-full bg-foreground px-4 text-[12px] font-semibold text-background transition duration-300 hover:-translate-y-px hover:opacity-85 disabled:cursor-not-allowed disabled:opacity-40"
          :aria-label="t('products.quickBuyAria')"
          :disabled="isSoldOut(product)"
          @click.stop="$emit('quickBuy', product)"
        >
          <ShoppingBag class="h-3.5 w-3.5" aria-hidden="true" />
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
