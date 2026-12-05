<template>
  <Transition
    enter-active-class="transition duration-300 ease-out"
    enter-from-class="translate-y-full opacity-0"
    enter-to-class="translate-y-0 opacity-100"
    leave-active-class="transition duration-200 ease-in"
    leave-from-class="translate-y-0 opacity-100"
    leave-to-class="translate-y-full opacity-0">
    <div v-if="visible"
      class="product-mobile-bar lg:hidden fixed left-0 right-0 z-50 border-t border-black/[0.08] bg-card/95 shadow-[0_-12px_30px_-24px_rgba(0,0,0,0.35)] backdrop-blur-xl dark:border-white/10">
      <div class="flex items-center gap-2 px-3 py-3 sm:gap-3 sm:px-4">
        <!-- Price -->
        <div class="flex-1 min-w-0">
          <span v-if="showMemberPrice" class="theme-price-sm block truncate text-amber-600 dark:text-amber-300">
            {{ memberPriceDisplay }}
          </span>
          <span v-else-if="showSkuPromotionPrice" class="theme-price-sm block truncate text-[#df3328] dark:text-[#ff8981]">
            {{ skuPromotionPriceDisplay }}
          </span>
          <span v-else-if="showSkuPrice" class="theme-price-sm block truncate text-[#df3328] dark:text-[#ff8981]">
            {{ skuPriceDisplay }}
          </span>
          <span v-else-if="showProductPromotionPrice" class="theme-price-sm block truncate text-[#df3328] dark:text-[#ff8981]">
            {{ productPromotionPriceDisplay }}
          </span>
          <span v-else class="theme-price-sm block truncate text-foreground">
            {{ productPriceDisplay }}
          </span>
        </div>
        <!-- Actions -->
        <Button v-if="requiresLogin" size="lg" class="rounded-[12px] bg-[#1a1a1a] font-bold text-white hover:bg-[#333] dark:bg-white dark:text-[#111]" @click="$emit('goLogin')">
          {{ t('productDetail.loginToBuy') }}
        </Button>
        <template v-else>
          <Button variant="outline" size="lg" class="flex-none whitespace-nowrap rounded-[12px] border-black/15 px-3 text-[13px] font-bold dark:border-white/20 sm:px-4 sm:text-sm" :disabled="!canPurchase" @click="$emit('addToCart')">
            {{ t('productDetail.addToCart') }}
          </Button>
          <Button size="lg" class="flex-none whitespace-nowrap rounded-[12px] bg-[#1a1a1a] px-3 text-[13px] font-bold text-white hover:bg-[#333] dark:bg-white dark:text-[#111] sm:px-4 sm:text-sm" :disabled="!canPurchase" @click="$emit('buyNow')">
            {{ t('productDetail.buyNow') }}
          </Button>
        </template>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

defineProps<{
  visible: boolean
  requiresLogin: boolean
  canPurchase: boolean
  showMemberPrice: boolean
  memberPriceDisplay: string
  showSkuPromotionPrice: boolean
  skuPromotionPriceDisplay: string
  showSkuPrice: boolean
  skuPriceDisplay: string
  showProductPromotionPrice: boolean
  productPromotionPriceDisplay: string
  productPriceDisplay: string
}>()

defineEmits<{
  addToCart: []
  buyNow: []
  goLogin: []
}>()
</script>

<style scoped>
.product-mobile-bar {
  bottom: calc(57px + env(safe-area-inset-bottom, 0px));
}
</style>
