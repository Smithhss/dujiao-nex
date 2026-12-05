<template>
  <div class="min-h-screen bg-[#f5f5f7] pb-20 pt-24 text-foreground dark:bg-background">
    <div class="mx-auto w-full max-w-[1280px] px-4 sm:px-6 lg:px-8">
      <nav class="flex items-center gap-1.5 text-[12px] font-medium text-muted-foreground">
        <RouterLink to="/" class="transition-colors hover:text-foreground">{{ t('nav.home') }}</RouterLink>
        <ChevronRight class="h-3.5 w-3.5" />
        <RouterLink v-if="!isBuyNowMode" to="/cart" class="transition-colors hover:text-foreground">{{ t('cart.title') }}</RouterLink>
        <ChevronRight v-if="!isBuyNowMode" class="h-3.5 w-3.5" />
        <span class="text-foreground">{{ t('checkout.title') }}</span>
      </nav>

      <header class="mt-6">
        <h1 class="text-[34px] font-semibold tracking-[-0.035em] text-foreground md:text-[44px]">{{ t('checkout.title') }}</h1>
        <p class="mt-2 text-[14px] text-muted-foreground">{{ t('checkout.subtitle') }}</p>
      </header>

      <CheckoutSteps
        class="mt-7"
        current-step="checkout"
        :step-keys="isBuyNowMode ? ['checkout', 'payment'] : ['cart', 'checkout', 'payment']"
      />

      <div v-if="cartItems.length === 0" class="mt-6 rounded-[24px] border border-black/[0.06] bg-white px-5 py-16 dark:border-white/10 dark:bg-card">
        <EmptyState
          icon="cart"
          :title="t('checkout.empty')"
          :action-label="t('checkout.emptyAction')"
          action-to="/products"
        />
      </div>

      <div v-else class="mt-6 grid grid-cols-1 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_390px]">
        <div class="grid gap-4">
          <section class="overflow-hidden rounded-[24px] border border-black/[0.06] bg-white shadow-[0_22px_60px_-50px_rgba(0,0,0,0.3)] dark:border-white/10 dark:bg-card">
            <div class="px-5 pb-1 pt-5 md:px-7 md:pt-6">
              <h2 class="text-[20px] font-semibold tracking-[-0.02em] text-foreground">{{ t('checkout.itemsTitle') }}</h2>
            </div>
            <div class="divide-y divide-black/[0.06] dark:divide-white/10">
              <div
                v-for="item in cartItems"
                :key="cartItemKey(item)"
                class="px-5 py-5 md:px-7"
                :class="itemStockExceeded(item) ? 'bg-warning/[0.055]' : ''"
              >
                <div class="flex min-w-0 items-start gap-4">
                  <div class="grid h-[76px] w-[76px] flex-none place-items-center overflow-hidden rounded-[16px] bg-[#f5f5f7] dark:bg-white/[0.06] sm:h-[92px] sm:w-[92px]">
                    <SmartImage
                      :src="checkoutItemImage(item)"
                      :alt="getLocalizedText(item.title)"
                      img-class="h-full w-full object-contain p-2"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <router-link
                      :to="`/products/${item.slug}`"
                      class="line-clamp-2 text-[15px] font-semibold leading-[1.35] tracking-[-0.01em] text-foreground transition-colors hover:text-foreground/65 sm:text-[17px]"
                    >
                      {{ getLocalizedText(item.title) }}
                    </router-link>
                    <div class="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-[12px] text-muted-foreground">
                      <span>{{ t('checkout.quantityLabel') }} {{ item.quantity }}</span>
                      <template v-if="itemSkuDisplay(item)">
                        <span class="text-black/15 dark:text-white/15">/</span>
                        <span class="max-w-full truncate">{{ t('checkout.skuLabel') }} {{ itemSkuDisplay(item) }}</span>
                      </template>
                    </div>
                    <div
                      v-if="itemStockHint(item)"
                      class="mt-1.5 text-[12px]"
                      :class="itemStockExceeded(item) ? 'text-warning' : 'text-muted-foreground'"
                    >
                      {{ itemStockHint(item) }}
                    </div>
                  </div>
                  <div class="flex-none text-right">
                    <span
                      class="inline-flex items-baseline whitespace-nowrap text-foreground"
                      :class="checkoutItemHasPriceDiscount(item) ? 'text-rose-600 dark:text-rose-300' : ''"
                    >
                      <span class="text-[20px] font-semibold leading-none tracking-[-0.02em]">{{ checkoutItemPriceParts(item).integer }}</span>
                      <span class="text-[11px] font-semibold">{{ checkoutItemPriceParts(item).decimal }}</span>
                      <span class="ml-1 text-[10px] font-semibold">{{ checkoutItemCurrency }}</span>
                    </span>
                    <span
                      v-if="checkoutItemHasPriceDiscount(item)"
                      class="mt-1 block text-[11px] text-muted-foreground line-through"
                    >
                      {{ checkoutItemOriginalPriceParts(item).integer }}{{ checkoutItemOriginalPriceParts(item).decimal }} {{ checkoutItemCurrency }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <CheckoutManualForm
            :manual-form-products="manualFormProducts"
            v-model="manualFormData"
            :submit-attempted="submitAttempted"
            :get-manual-field-label="getManualFieldLabel"
            :get-manual-field-placeholder="getManualFieldPlaceholder"
            :manual-field-error="manualFieldError"
          />

          <section v-if="!isResellerTenant" class="rounded-[24px] border border-black/[0.06] bg-white p-5 dark:border-white/10 dark:bg-card md:p-7">
            <h2 class="text-[20px] font-semibold tracking-[-0.02em] text-foreground">{{ t('checkout.couponTitle') }}</h2>
            <Input
              v-model="couponCode"
              type="text"
              class="mt-4 h-12 rounded-xl border-black/[0.08] bg-white px-4 text-[14px] shadow-none dark:border-white/15 dark:bg-white/[0.04]"
              :placeholder="t('checkout.couponPlaceholder')"
            />
          </section>

          <div
            v-if="!userAuthStore.isAuthenticated"
            class="space-y-4 rounded-[24px] border border-black/[0.06] bg-white p-5 dark:border-white/10 dark:bg-card md:p-7"
          >
            <h2 class="text-[20px] font-semibold tracking-[-0.02em] text-foreground">{{ t('checkout.modeTitle') }}</h2>
            <div class="flex flex-wrap gap-3">
              <Button
                :variant="checkoutMode === 'guest' ? 'default' : 'secondary'"
                class="h-10 rounded-full px-5 font-medium"
                @click="checkoutMode = 'guest'"
              >
                {{ t('checkout.guestPurchase') }}
              </Button>
              <Button as-child variant="secondary" class="h-10 rounded-full px-5 font-medium">
                <router-link to="/auth/login">
                  {{ t('checkout.memberPurchase') }}
                </router-link>
              </Button>
            </div>

            <div v-if="checkoutMode === 'guest'" class="grid grid-cols-1 gap-4 md:grid-cols-2">
              <Input
                v-model="guestEmail"
                type="email"
                class="h-11 rounded-xl"
                :placeholder="t('checkout.guestEmailPlaceholder')"
              />
              <Input
                v-model="guestPassword"
                type="password"
                class="h-11 rounded-xl"
                :placeholder="t('checkout.guestPasswordPlaceholder')"
              />
            </div>

            <div v-if="checkoutMode === 'guest' && guestCaptchaEnabled" class="space-y-2">
              <p class="text-xs font-semibold uppercase tracking-[0.14em] text-muted-foreground">{{ t('auth.common.captchaLabel') }}</p>
              <ImageCaptcha
                v-if="captchaProvider === 'image'"
                ref="guestImageCaptchaRef"
                v-model="guestCaptchaPayload"
                :disabled="submitting"
                @config-stale="handleGuestCaptchaConfigStale"
              />
              <TurnstileCaptcha
                v-else-if="captchaProvider === 'turnstile'"
                ref="guestTurnstileRef"
                v-model="guestTurnstileToken"
                :site-key="guestTurnstileSiteKey"
              />
            </div>

            <div v-if="checkoutMode === 'guest'" class="mb-3 rounded-xl border border-success/40 bg-success/10 p-3 text-sm text-success">
              <p class="font-semibold">{{ t('checkout.guestInstructions.title') }}</p>
              <ul class="mt-2 space-y-1 list-disc pl-5">
                <li>{{ t('checkout.guestInstructions.email') }}</li>
                <li>{{ t('checkout.guestInstructions.password') }}</li>
              </ul>
            </div>
            <p v-if="checkoutMode === 'guest' && guestEmail && !guestEmailValid" class="text-xs text-destructive">
              {{ t('error.email_invalid') }}
            </p>
          </div>
        </div>

        <aside class="h-fit rounded-[24px] border border-black/[0.06] bg-white p-6 shadow-[0_22px_60px_-48px_rgba(0,0,0,0.3)] dark:border-white/10 dark:bg-card lg:sticky lg:top-[84px]">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h2 class="text-[20px] font-semibold tracking-[-0.02em] text-foreground">{{ t('checkout.submitTitle') }}</h2>
              <p class="mt-1 text-[12px] leading-relaxed text-muted-foreground">{{ t('checkout.submitHint') }}</p>
            </div>
            <span class="grid h-8 w-8 flex-none place-items-center rounded-full bg-[#f5f5f7] text-foreground/60 dark:bg-white/[0.07]">
              <ShieldCheck class="h-4 w-4" />
            </span>
          </div>

          <div class="mt-5 space-y-3 text-[13px] text-muted-foreground">
            <div class="flex items-center justify-between">
              <span>{{ t('cart.itemsCount') }}</span>
              <span class="font-medium tabular-nums text-foreground">{{ totalItems }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span>{{ t('checkout.previewOriginal') }}</span>
              <span class="font-medium tabular-nums text-foreground">{{ formatPrice(previewOriginal, previewCurrency) }}</span>
            </div>
            <template v-if="!isResellerTenant">
              <div v-if="hasPositiveAmount(previewCoupon)" class="flex items-center justify-between">
                <span>{{ t('checkout.previewCoupon') }}</span>
                <span
                  class="font-medium tabular-nums"
                  :class="hasPositiveAmount(previewCoupon) ? 'text-rose-600 dark:text-rose-300' : 'text-foreground'"
                >
                  {{ formatDiscountPrice(previewCoupon, previewCurrency) }}
                </span>
              </div>
              <div v-if="hasPositiveAmount(previewPromotion)" class="flex items-center justify-between">
                <span>{{ t('checkout.previewPromotion') }}</span>
                <span
                  class="font-medium tabular-nums"
                  :class="hasPositiveAmount(previewPromotion) ? 'text-rose-600 dark:text-rose-300' : 'text-foreground'"
                >
                  {{ formatDiscountPrice(previewPromotion, previewCurrency) }}
                </span>
              </div>
              <div v-if="hasPositiveAmount(previewWholesale)" class="flex items-center justify-between">
                <span>{{ t('checkout.previewWholesale') }}</span>
                <span
                  class="font-medium tabular-nums"
                  :class="hasPositiveAmount(previewWholesale) ? 'text-emerald-600 dark:text-emerald-300' : 'text-foreground'"
                >
                  {{ formatDiscountPrice(previewWholesale, previewCurrency) }}
                </span>
              </div>
            </template>
            <div v-if="Number(previewMemberDiscount) > 0" class="flex items-center justify-between">
              <span>{{ t('checkout.previewMemberDiscount') }}</span>
              <span class="font-medium tabular-nums text-amber-600 dark:text-amber-300">-{{ formatPrice(previewMemberDiscount, previewCurrency) }}</span>
            </div>
          </div>

          <div class="mt-5 border-t border-black/[0.06] pt-5 dark:border-white/10">
            <div class="flex items-end justify-between gap-4 text-foreground">
              <span class="text-[12px] font-medium text-muted-foreground">{{ t('checkout.previewTotal') }}</span>
              <span class="text-[28px] font-semibold leading-none tracking-[-0.04em] tabular-nums">{{ formatPrice(previewTotal, previewCurrency) }}</span>
            </div>
          </div>

          <div v-if="previewLoading || couponRefreshing" class="mb-3 text-xs text-muted-foreground">
            {{ previewStatusText }}
          </div>
          <Alert
            v-if="checkoutAlert"
            :variant="pageAlertVariant(checkoutAlert.level)"
            :class="['mb-4 mt-4', pageAlertToneClass(checkoutAlert.level)]"
          >
            <AlertDescription>{{ checkoutAlert.message }}</AlertDescription>
          </Alert>

          <!-- Payment Channel Selection -->
          <div class="mb-4 mt-5 border-t border-black/[0.06] pt-5 dark:border-white/10">
            <h3 class="mb-3 text-[13px] font-semibold text-foreground">{{ t('checkout.paymentMethod') }}</h3>

            <!-- Wallet Balance -->
            <div v-if="showBalanceOption" class="mb-3 rounded-[14px] border border-black/[0.07] bg-[#fafafa] p-3.5 dark:border-white/10 dark:bg-white/[0.04]">
              <div class="flex items-center justify-between">
                <div>
                  <div class="text-xs text-muted-foreground">{{ t('payment.walletBalanceLabel') }}</div>
                  <div class="mt-0.5 text-sm font-semibold text-foreground">
                    {{ walletLoading ? t('common.loading') : formatPrice(walletBalance, previewCurrency) }}
                  </div>
                </div>
                <label class="inline-flex items-center gap-2 text-xs text-muted-foreground">
                  <input v-model="useBalance" type="checkbox" class="h-4 w-4 accent-foreground" :disabled="walletOnlyPayment" />
                  <span>{{ t('payment.useBalance') }}</span>
                </label>
              </div>
              <div v-if="walletOnlyPayment" class="mt-2 text-xs text-warning">
                {{ t('payment.walletOnlyHint') }}
              </div>
              <div v-if="useBalance" class="mt-2 space-y-1 text-xs text-muted-foreground">
                <div>{{ t('payment.walletDeductLabel') }}：{{ expectedWalletPaidDisplay }}</div>
                <div v-if="!walletOnlyPayment">{{ t('payment.onlinePayLabel') }}：{{ expectedOnlinePayDisplay }}</div>
                <div v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="text-warning">
                  {{ t('payment.walletInsufficientHint') }}
                </div>
              </div>
            </div>

            <!-- Channel Grid (hidden in wallet-only mode) -->
            <template v-if="!walletOnlyPayment">
              <div
                v-if="requiresOnlineChannel && paymentChannels.length > 0"
                class="grid gap-2"
                :class="paymentChannels.length > 1 ? 'grid-cols-2' : 'grid-cols-1'"
              >
                <button v-for="channel in paymentChannels" :key="channel.id"
                  type="button"
                  :disabled="isChannelDisabledForAmount(channel)"
                  :title="isChannelDisabledForAmount(channel) ? channelAmountLimitHint(channel) : ''"
                  @click="handleSelectChannel(channel)"
                  class="relative min-h-[58px] rounded-[14px] border p-3 pr-8 text-left transition-all disabled:cursor-not-allowed disabled:opacity-55"
                  :class="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)
                    ? 'border-foreground bg-foreground/[0.03] shadow-[inset_0_0_0_1px_currentColor]'
                    : 'border-black/[0.085] bg-white hover:border-black/20 dark:border-white/15 dark:bg-transparent dark:hover:border-white/30'">
                  <span
                    class="absolute right-3 top-3 grid h-4 w-4 place-items-center rounded-full border"
                    :class="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)
                      ? 'border-foreground bg-foreground text-background'
                      : 'border-black/20 dark:border-white/25'"
                  >
                    <Check v-if="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)" class="h-2.5 w-2.5" :stroke-width="3" />
                  </span>
                  <div class="flex min-w-0 items-center gap-2">
                    <img v-if="channel.icon" :src="getImageUrl(channel.icon)" loading="lazy" class="h-5 w-5 rounded object-contain shrink-0" />
                    <div class="min-w-0 text-[13px] font-medium leading-snug text-foreground break-words">{{ channel.name }}</div>
                  </div>
                  <div v-if="channel.fee_policy === 'customer_surcharge'" class="mt-1 space-y-0.5 text-xs text-warning">
                    <div>{{ t('payment.feeLabel') }}：{{ formatChannelFeeRate(channel) }}</div>
                    <div>{{ t('payment.fixedFeeLabel') }}：{{ formatChannelFixedFee(channel) }}</div>
                  </div>
                  <div v-if="isChannelDisabledForAmount(channel)" class="mt-1 text-xs text-warning">
                    {{ channelAmountLimitHint(channel) }}
                  </div>
                </button>
              </div>
              <div v-else-if="requiresOnlineChannel && paymentChannels.length === 0" class="text-xs text-muted-foreground">
                {{ t('checkout.noPaymentChannels') }}
              </div>
            </template>
            <div v-if="!requiresOnlineChannel" class="text-xs text-success">
              {{ t('checkout.walletCoversAll') }}
            </div>
          </div>

          <Button
            size="lg"
            class="mt-2 h-12 w-full rounded-full bg-foreground font-semibold text-background hover:bg-foreground/85"
            :disabled="!canSubmit"
            @click="handleSubmit"
          >
            {{ submitting ? t('checkout.submitting') : t('checkout.submitButton') }}
          </Button>
          <p class="mt-3 text-center text-[11px] leading-relaxed text-muted-foreground">{{ t('cart.disclaimer') }}</p>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Check, ChevronRight, ShieldCheck } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import ImageCaptcha from '../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../components/captcha/TurnstileCaptcha.vue'
import CheckoutManualForm from '../components/checkout/CheckoutManualForm.vue'
import EmptyState from '../components/EmptyState.vue'
import SmartImage from '../components/SmartImage.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useCheckout } from '../composables/useCheckout'

const { t } = useI18n()

const {
  userAuthStore, getLocalizedText, formatPrice, getImageUrl,
  isBuyNowMode, cartItems, totalItems, cartItemKey, checkoutItemImage, itemSkuDisplay,
  itemStockExceeded, itemStockHint,
  checkoutItemCurrency, checkoutItemPriceParts, checkoutItemOriginalPriceParts, checkoutItemHasPriceDiscount,
  manualFormProducts, manualFormData, submitAttempted, getManualFieldLabel, getManualFieldPlaceholder, manualFieldError,
  couponCode, isResellerTenant,
  checkoutMode, guestEmail, guestPassword, guestEmailValid,
  guestCaptchaEnabled, captchaProvider, guestCaptchaPayload, guestTurnstileToken, guestTurnstileSiteKey,
  guestImageCaptchaRef, guestTurnstileRef, handleGuestCaptchaConfigStale,
  previewCurrency, previewOriginal, previewCoupon, previewPromotion, previewWholesale, previewMemberDiscount, previewTotal,
  previewLoading, couponRefreshing, previewStatusText, hasPositiveAmount, formatDiscountPrice, checkoutAlert,
  showBalanceOption, walletLoading, walletBalance, useBalance, walletOnlyPayment,
  expectedWalletPaidDisplay, expectedOnlinePayDisplay, expectedOnlinePayCents,
  requiresOnlineChannel, paymentChannels, selectedChannelId, isChannelDisabledForAmount, channelAmountLimitHint,
  handleSelectChannel, formatChannelFeeRate, formatChannelFixedFee,
  submitting, canSubmit, handleSubmit,
} = useCheckout()

// 这两个引用仅通过模板字符串 ref 绑定（刷新/重置逻辑在 composable 内），
// vue-tsc 不将字符串模板 ref 计为使用，这里显式标记避免 noUnusedLocals 误报。
void guestImageCaptchaRef
void guestTurnstileRef
</script>
