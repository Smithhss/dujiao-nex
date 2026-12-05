<template>
  <div class="min-h-screen bg-white pb-20 pt-24 text-foreground dark:bg-background">
    <div class="mx-auto w-full max-w-[1080px] px-5 sm:px-8 lg:px-10">
      <nav class="flex items-center gap-1.5 text-[12px] font-medium text-muted-foreground">
        <RouterLink to="/" class="transition-colors hover:text-foreground">{{ t('nav.home') }}</RouterLink>
        <ChevronRight class="h-3.5 w-3.5" />
        <span class="text-foreground">{{ t('cart.title') }}</span>
      </nav>

      <header class="mt-8 text-center">
        <h1 class="text-[34px] font-semibold tracking-[-0.045em] text-foreground md:text-[40px]">{{ t('cart.title') }}</h1>
        <p class="mt-3 text-[14px] text-muted-foreground">{{ t('cart.subtitle') }}</p>
        <div v-if="cartItems.length" class="mt-6 flex flex-col items-center gap-3">
          <Button as-child class="h-11 w-full max-w-[300px] rounded-[8px] bg-[#1a1a1a] text-[14px] font-semibold text-white hover:bg-[#333] dark:bg-white dark:text-[#111]">
            <RouterLink to="/checkout">{{ t('cart.checkout') }}</RouterLink>
          </Button>
          <RouterLink to="/products" class="inline-flex items-center gap-1 text-[12px] font-medium text-[#0066cc] hover:underline">
            {{ t('cart.emptyAction') }}
            <ArrowRight class="h-3.5 w-3.5" />
          </RouterLink>
        </div>
      </header>

      <CheckoutSteps class="mx-auto mt-8 max-w-[720px]" current-step="cart" />

      <div v-if="cartItems.length === 0" class="mt-10 border-t border-black/[0.08] py-16 dark:border-white/10">
        <EmptyState
          icon="cart"
          :title="t('cart.empty')"
          :action-label="t('cart.emptyAction')"
          action-to="/products"
        />
      </div>

      <template v-else>
        <section class="mt-10 border-t border-black/[0.08] dark:border-white/10">
          <article v-for="item in cartItems" :key="cartItemKey(item)" class="border-b border-black/[0.08] py-8 dark:border-white/10 md:py-10">
            <div class="grid grid-cols-[112px_minmax(0,1fr)] gap-5 sm:grid-cols-[132px_minmax(0,1fr)] md:grid-cols-[180px_minmax(0,1fr)_auto] md:gap-8">
              <RouterLink
                :to="`/products/${item.slug}`"
                class="grid h-[112px] w-[112px] flex-none place-items-center overflow-hidden rounded-[20px] bg-[#f5f5f7] dark:bg-white/[0.06] sm:h-[132px] sm:w-[132px] md:h-[180px] md:w-[180px]"
              >
                <SmartImage
                  :src="cartItemImage(item)"
                  :alt="getLocalizedText(item.title)"
                  img-class="h-full w-full object-contain p-5 md:p-8"
                />
              </RouterLink>

              <div class="min-w-0">
                <RouterLink
                  :to="`/products/${item.slug}`"
                  class="line-clamp-2 text-[18px] font-semibold leading-[1.3] tracking-[-0.025em] text-foreground transition-colors hover:text-foreground/65 md:text-[24px]"
                >
                  {{ getLocalizedText(item.title) }}
                </RouterLink>

                <p class="mt-2 line-clamp-2 text-[12px] leading-[1.55] text-muted-foreground">
                  {{ t('cart.priceLabel') }} {{ formatPrice(item.priceAmount, totalCurrency) }}
                  <template v-if="itemSkuDisplay(item)">
                    <span class="mx-1.5 text-black/15 dark:text-white/15">/</span>
                    {{ t('cart.skuLabel') }} {{ itemSkuDisplay(item) }}
                  </template>
                </p>
                <p v-if="itemStockHint(item)" class="mt-1 text-[12px] text-muted-foreground">{{ itemStockHint(item) }}</p>

                <div class="mt-3 flex flex-wrap gap-1.5">
                  <Badge
                    :variant="item.purchaseType === 'guest' ? 'warning' : 'success'"
                    size="xs"
                    class="rounded-full px-2.5 font-medium normal-case tracking-normal"
                  >
                    {{ item.purchaseType === 'guest' ? t('productPurchase.guest') : t('productPurchase.member') }}
                  </Badge>
                  <Badge
                    :variant="item.fulfillmentType === 'auto' ? 'info' : 'neutral'"
                    size="xs"
                    class="rounded-full px-2.5 font-medium normal-case tracking-normal"
                  >
                    {{ item.fulfillmentType === 'auto' ? t('products.fulfillmentType.auto') : t('products.fulfillmentType.manual') }}
                  </Badge>
                </div>

                <div class="mt-5 flex flex-wrap items-center gap-3">
                  <div class="inline-flex h-9 items-center overflow-hidden rounded-full border border-black/[0.1] bg-white dark:border-white/15 dark:bg-transparent">
                    <button
                      type="button"
                      class="grid h-full w-9 place-items-center text-muted-foreground transition-colors hover:bg-black/[0.035] hover:text-foreground disabled:cursor-not-allowed disabled:opacity-30 dark:hover:bg-white/[0.06]"
                      :disabled="item.quantity <= itemPurchaseMin(item)"
                      @click="updateQty(item, item.quantity - 1)"
                    >
                      <Minus class="h-3 w-3" />
                    </button>
                    <input
                      type="number"
                      :id="`cart-qty-${item.productId}`"
                      :name="`cart-qty-${item.productId}`"
                      :value="item.quantity"
                      :min="itemPurchaseMin(item)"
                      :max="itemMaxQuantity(item)"
                      class="cart-qty-input h-full w-10 border-x border-black/[0.07] bg-transparent text-center text-[13px] font-semibold tabular-nums text-foreground outline-none dark:border-white/10"
                      @change="handleQtyChange(item, $event)"
                    />
                    <button
                      type="button"
                      class="grid h-full w-9 place-items-center text-muted-foreground transition-colors hover:bg-black/[0.035] hover:text-foreground disabled:cursor-not-allowed disabled:opacity-30 dark:hover:bg-white/[0.06]"
                      :disabled="item.quantity >= itemMaxQuantity(item)"
                      @click="updateQty(item, item.quantity + 1)"
                    >
                      <Plus class="h-3 w-3" />
                    </button>
                  </div>
                  <span class="text-[11px] text-muted-foreground">{{ t('checkout.quantityLabel') }}</span>
                </div>

                <p v-if="quantityWarning(item)" class="mt-3 rounded-[10px] bg-warning/10 px-3 py-2 text-[12px] font-medium text-warning">
                  {{ quantityWarning(item) }}
                </p>
              </div>

              <div class="col-span-2 flex items-end justify-between gap-4 md:col-span-1 md:flex-col md:items-end md:justify-start md:pl-2">
                <p class="text-[20px] font-semibold tabular-nums tracking-[-0.03em] text-foreground md:text-[24px]">{{ itemSubtotal(item) }}</p>
                <button
                  type="button"
                  class="text-[12px] font-medium text-[#0066cc] transition-colors hover:underline"
                  :aria-label="t('cart.remove')"
                  @click="removeWithUndo(item)"
                >
                  {{ t('cart.remove') }}
                </button>
              </div>
            </div>
          </article>
        </section>

        <div class="mt-8 flex justify-end">
          <div class="w-full border-t border-black/[0.08] pt-7 dark:border-white/10 md:w-[52%]">
            <div class="space-y-3 text-[14px]">
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">{{ t('cart.itemsCount') }}</span>
                <span class="tabular-nums text-foreground">{{ totalItems }}</span>
              </div>
            </div>

            <div class="mt-5 flex items-baseline justify-between border-t border-black/[0.08] pt-5 dark:border-white/10">
              <span class="text-[17px] font-semibold text-foreground">{{ t('cart.totalLabel') }}</span>
              <span class="text-[24px] font-semibold tracking-[-0.035em] tabular-nums text-foreground">{{ formatPrice(totalAmount, totalCurrency) }}</span>
            </div>

            <div class="mt-4 flex items-start gap-2 text-[11.5px] leading-relaxed text-muted-foreground">
              <ShieldCheck class="mt-0.5 h-4 w-4 flex-none text-foreground/50" />
              <span>{{ t('cart.disclaimer') }}</span>
            </div>

            <Button
              as-child
              size="lg"
              class="mt-5 h-12 w-full rounded-[12px] bg-[#1a1a1a] font-semibold text-white hover:bg-[#333] dark:bg-white dark:text-[#111]"
            >
              <RouterLink to="/checkout" class="inline-flex items-center justify-center gap-2">
                {{ t('cart.checkout') }}
                <ArrowRight class="h-4 w-4" />
              </RouterLink>
            </Button>
            <Button
              as-child
              variant="ghost"
              size="lg"
              class="mt-1.5 h-11 w-full rounded-[12px] font-medium text-muted-foreground hover:bg-transparent hover:text-foreground"
            >
              <RouterLink to="/products">{{ t('cart.emptyAction') }}</RouterLink>
            </Button>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowRight, ChevronRight, Minus, Plus, ShieldCheck } from 'lucide-vue-next'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import EmptyState from '../components/EmptyState.vue'
import SmartImage from '../components/SmartImage.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { useCart } from '../composables/useCart'

const { t } = useI18n()

const {
  getLocalizedText, formatPrice, totalCurrency,
  cartItems, totalItems, totalAmount,
  cartItemKey, cartItemImage, itemSkuDisplay, itemSubtotal, itemStockHint, quantityWarning,
  itemPurchaseMin, itemMaxQuantity,
  removeWithUndo, updateQty, handleQtyChange,
} = useCart()
</script>
<style scoped>
.cart-qty-input {
  appearance: textfield;
}
.cart-qty-input::-webkit-outer-spin-button,
.cart-qty-input::-webkit-inner-spin-button {
  appearance: none;
  margin: 0;
}
.line-clamp-1 {
  overflow: hidden;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 1;
  line-clamp: 1;
}
</style>
