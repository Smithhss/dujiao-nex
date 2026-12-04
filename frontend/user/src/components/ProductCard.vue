<template>
  <article
    class="group relative flex h-full flex-col overflow-hidden rounded-[15px] border border-black/[0.055] bg-card text-left shadow-[0_16px_38px_-30px_rgba(15,18,22,0.25)] transition duration-300 hover:-translate-y-1 hover:border-black/[0.09] hover:shadow-[0_26px_52px_-32px_rgba(15,18,22,0.42)] dark:border-white/10 theme-slide-up"
    :class="isSoldOut(product)
      ? 'cursor-default opacity-70'
      : 'cursor-pointer'"
    :style="{ animationDelay: `${index * animationStep}ms` }"
    @click="$emit('click', product.slug)"
  >
    <div class="relative aspect-[4/3] shrink-0 overflow-hidden bg-[radial-gradient(circle_at_50%_32%,#ffffff_0%,#f7f8fa_58%,#edf0f3_100%)] dark:bg-[radial-gradient(circle_at_50%_32%,#303338_0%,#24262b_58%,#1c1e22_100%)]">
      <div class="absolute inset-0 flex items-center justify-center">
        <div class="product-image-plate flex h-[74%] w-[74%] max-w-[238px] items-center justify-center overflow-hidden rounded-[18px] bg-white shadow-[0_18px_34px_-24px_rgba(15,18,22,0.45),0_1px_0_rgba(255,255,255,0.9)_inset] ring-1 ring-black/[0.045]" style="background: #ffffff !important">
          <img v-if="displayImageSrc && !imageErrored" :src="displayImageSrc"
            :alt="getLocalizedText(product.title)" loading="lazy" decoding="async"
            class="h-full w-full object-contain p-4 transition-transform duration-700 ease-out md:p-5"
            :class="isSoldOut(product) ? 'grayscale' : 'group-hover:scale-[1.045]'"
            @error="handleImageError" />
          <div v-else class="flex h-full w-full items-center justify-center text-[#a1a7ae]" role="img"
            :aria-label="getLocalizedText(product.title)">
            <ImageIcon class="h-9 w-9 md:h-12 md:w-12" :stroke-width="1.2" aria-hidden="true" />
          </div>
        </div>
      </div>

      <span
        v-if="product.category?.name"
        class="absolute left-3 top-3 inline-flex max-w-[70%] items-center gap-1.5 truncate rounded-full bg-white/80 px-2.5 py-1 text-[10px] font-semibold text-[#4c5056] shadow-[0_6px_16px_-12px_rgba(0,0,0,0.45)] ring-1 ring-black/[0.05] backdrop-blur-xl dark:bg-black/35 dark:text-white/75 dark:ring-white/10"
      >
        <span class="h-1.5 w-1.5 flex-none rounded-full bg-[#df3328] dark:bg-[#ff8981]"></span>
        {{ getLocalizedText(product.category.name) }}
      </span>

      <span
        v-if="isSoldOut(product)"
        class="absolute right-3 top-3 rounded-full bg-[#1a1a1a]/85 px-3 py-1 text-[11px] font-semibold text-white backdrop-blur-md"
      >
        {{ t('products.stockStatus.outOfStock') }}
      </span>

      <div v-if="!isSoldOut(product) && product.tags && product.tags.length > 0"
        class="absolute right-3 top-3 flex max-w-[55%] flex-wrap justify-end gap-1">
        <span v-for="(tag, tagIndex) in product.tags.slice(0, maxTags)" :key="tagIndex"
          class="inline-flex items-center truncate rounded-full bg-white/90 px-2 py-1 text-[10px] font-medium text-[#4a4a4a] shadow-sm backdrop-blur-md dark:bg-black/55 dark:text-white">
          {{ tag }}
        </span>
      </div>
    </div>

    <div class="flex flex-1 flex-col p-4 md:p-[18px]">
      <h3 class="line-clamp-2 text-[16px] font-semibold leading-[1.4] tracking-[-0.01em] text-foreground md:text-[17px]">
        {{ getLocalizedText(product.title) }}
      </h3>

      <p class="mt-2 line-clamp-2 min-h-[2.7em] text-[12px] leading-[1.45] text-muted-foreground">
        {{ getLocalizedText(product.description) }}
      </p>

      <div class="mt-3 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-muted-foreground">
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
        <span class="h-0.5 w-0.5 rounded-full bg-current opacity-50"></span>
        <span>{{ getPurchaseTypeLabel(product.purchase_type) }}</span>
        <span class="h-0.5 w-0.5 rounded-full bg-current opacity-50"></span>
        <span>{{ getStockStatusLabel(product) }}</span>
      </div>

      <div class="mt-auto pt-4">
        <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
          <span
            v-if="hasPromotionPrice(product)"
            class="text-[22px] font-bold tracking-[-0.03em] text-[#df3328] dark:text-[#ff8981]"
            :aria-label="t('products.promotionPriceAria', { price: formatPrice(getPromotionPriceAmount(product), siteCurrency) })"
          >
            {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
          </span>
          <span
            v-else
            class="text-[22px] font-bold tracking-[-0.03em] text-[#df3328] dark:text-[#ff8981]"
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
          <span class="rounded-[4px] bg-[#fff0ed] px-1.5 py-0.5 text-[10px] font-semibold text-[#df3328] dark:bg-[#46201d] dark:text-[#ff8981]">
            {{ t('products.promotionTag') }}
          </span>
        </div>
        <div v-else-if="hasWholesalePrices(product)" class="mt-1 flex flex-wrap items-center gap-1.5">
          <span class="text-[10px] font-medium text-muted-foreground">{{ t('products.wholesaleTag') }}</span>
        </div>
        <div v-else-if="hasPromotionRules(product)" class="mt-1 flex flex-wrap items-center gap-1.5">
          <span class="text-[10px] font-medium text-muted-foreground">{{ t('products.promotionBadge') }}</span>
        </div>

        <button
          type="button"
          class="mt-3.5 flex h-10 w-full items-center justify-center rounded-[10px] border border-[#17181a] bg-[#17181a] text-[13px] font-semibold text-white shadow-[0_10px_20px_-14px_rgba(0,0,0,0.55)] transition duration-300 hover:-translate-y-px hover:bg-[#2b2d32] hover:shadow-[0_14px_24px_-14px_rgba(0,0,0,0.5)] disabled:cursor-not-allowed disabled:opacity-45 dark:border-white dark:bg-white dark:text-[#111] dark:hover:bg-white/90"
          :aria-label="t('products.quickBuyAria')"
          :disabled="isSoldOut(product)"
          @click.stop="$emit('quickBuy', product)"
        >
          <ShoppingBag class="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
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
  getStockStatusLabel,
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
