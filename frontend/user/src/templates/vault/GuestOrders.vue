<template>
  <div class="guest-orders-page relative isolate overflow-hidden">
    <div class="guest-orders-grid" aria-hidden="true"></div>
    <div class="guest-orders-glow guest-orders-glow-a" aria-hidden="true"></div>
    <div class="guest-orders-glow guest-orders-glow-b" aria-hidden="true"></div>

    <div class="relative z-10 mx-auto w-full max-w-[1180px] px-5 pt-14 pb-10 sm:px-8 sm:py-14 lg:px-10 lg:py-16">
      <header class="flex flex-col gap-5 md:flex-row md:items-end md:justify-between">
        <div>
          <p class="inline-flex items-center gap-2 text-[10.5px] font-semibold uppercase tracking-[0.18em] text-[#8b9097]">
            <span class="h-px w-7 bg-current opacity-45"></span>
            Guest lookup
          </p>
          <h1 class="mt-4 text-[38px] font-bold leading-[1.04] tracking-[-0.052em] text-[#17191c] dark:text-white sm:text-[48px]">
            {{ t('guestOrders.title') }}
          </h1>
          <p class="mt-3 max-w-[520px] text-[13.5px] leading-[1.7] text-[#6e737a] dark:text-white/45 sm:text-[14px]">
            {{ t('guestOrders.subtitle') }}
          </p>
        </div>
        <div class="inline-flex w-max items-center gap-2 rounded-full border border-black/[0.055] bg-white/55 px-3.5 py-2 text-[10.5px] font-medium text-[#6e737a] backdrop-blur-xl dark:border-white/10 dark:bg-white/[0.05] dark:text-white/40">
          <ShieldCheck class="h-3.5 w-3.5" aria-hidden="true" />
          {{ t('guestOrders.noAccountRequired') }}
        </div>
      </header>

      <form class="guest-search-card mt-8 rounded-[28px] border border-black/[0.065] bg-white/90 p-5 shadow-[0_30px_80px_-58px_rgba(20,21,24,0.45),inset_0_1px_0_rgba(255,255,255,0.9)] backdrop-blur-2xl dark:border-white/10 dark:bg-[#1c1e22]/92 dark:shadow-[0_36px_90px_-48px_rgba(0,0,0,0.85)] sm:p-7" @submit.prevent="handleSearch">
        <div v-if="hasSavedAuth" class="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-[14px] border border-black/[0.055] bg-[#f5f5f7]/80 px-4 py-3 text-[11.5px] text-[#6e737a] dark:border-white/10 dark:bg-white/[0.04] dark:text-white/40">
          <span class="inline-flex items-center gap-2">
            <Mail class="h-3.5 w-3.5" aria-hidden="true" />
            {{ t('guestOrders.savedHint', { email: savedAuth.email || '-' }) }}
          </span>
          <button type="button" class="font-medium text-[#0066cc] transition hover:text-[#004f9f]" @click="clearSaved">
            {{ t('guestOrders.clearSaved') }}
          </button>
        </div>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_auto]">
          <label class="guest-order-field">
            <span><Mail class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('guestOrders.emailPlaceholder') }}</span>
            <Input v-model="email" type="email" class="guest-order-input h-12" :placeholder="t('guestOrders.emailPlaceholder')" />
          </label>
          <label class="guest-order-field">
            <span><KeyRound class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('guestOrders.passwordPlaceholder') }}</span>
            <Input v-model="orderPassword" type="password" class="guest-order-input h-12" :placeholder="t('guestOrders.passwordPlaceholder')" />
          </label>
          <label class="guest-order-field">
            <span><Hash class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('guestOrders.orderNoPlaceholder') }}</span>
            <Input v-model="orderNo" type="text" class="guest-order-input h-12" :placeholder="t('guestOrders.orderNoPlaceholder')" />
          </label>
          <button
            type="submit"
            class="guest-order-submit inline-flex h-12 items-center justify-center gap-2 rounded-full bg-[#17191c] px-6 text-[12.5px] font-semibold text-white shadow-[0_18px_32px_-20px_rgba(0,0,0,0.7)] transition hover:-translate-y-px hover:bg-[#2a2c31] disabled:translate-y-0 disabled:opacity-45 dark:bg-white dark:text-[#17191c] dark:hover:bg-white/90 xl:self-end"
            :disabled="loading"
          >
            <Search class="h-4 w-4" aria-hidden="true" />
            {{ loading ? t('guestOrders.searching') : t('guestOrders.search') }}
          </button>
        </div>

        <div class="mt-4 flex items-start gap-2 text-[11px] leading-5 text-[#8b9097] dark:text-white/35">
          <Lock class="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span>{{ t('guestOrders.tip') }}</span>
        </div>

        <div v-if="error" class="mt-4 flex items-start gap-2 rounded-[14px] border border-[#df3328]/15 bg-[#fff2f0] px-4 py-3 text-[12px] font-medium text-[#b52b22] dark:border-[#ff8981]/20 dark:bg-[#3b1c1a] dark:text-[#ff9c95]">
          <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
          <span>{{ error }}</span>
        </div>
      </form>

      <section v-if="orders.length === 0 && !loading" class="guest-empty mt-6 rounded-[28px] border border-black/[0.055] bg-white/75 px-6 py-16 text-center shadow-[0_24px_70px_-60px_rgba(0,0,0,0.32)] backdrop-blur-xl dark:border-white/10 dark:bg-[#1a1c20]/82">
        <span class="mx-auto grid h-14 w-14 place-items-center rounded-full bg-[#f5f5f7] text-[#8b9097] dark:bg-white/[0.055] dark:text-white/35">
          <ClipboardList class="h-6 w-6" aria-hidden="true" />
        </span>
        <p class="mt-5 text-[15px] font-semibold text-[#17191c] dark:text-white">{{ emptyMessage }}</p>
        <p class="mx-auto mt-2 max-w-[360px] text-[12px] leading-6 text-[#8b9097] dark:text-white/35">{{ t('guestOrders.subtitle') }}</p>
      </section>

      <section v-else class="mt-7">
        <div class="mb-3 flex items-end justify-between px-1">
          <div>
            <p class="text-[10px] font-semibold uppercase tracking-[0.16em] text-[#8b9097]">{{ t('guestOrders.title') }}</p>
            <p class="mt-1 text-[16px] font-semibold tracking-[-0.025em] text-[#17191c] dark:text-white">{{ orders.length }} / {{ pagination.total }}</p>
          </div>
        </div>

        <div class="grid gap-3.5">
          <article
            v-for="order in orders"
            :key="order.order_no"
            class="guest-order-card rounded-[22px] border border-black/[0.055] bg-white/88 p-5 shadow-[0_20px_60px_-54px_rgba(20,21,24,0.42)] backdrop-blur-xl transition duration-300 hover:-translate-y-0.5 hover:border-black/[0.1] hover:shadow-[0_28px_66px_-48px_rgba(20,21,24,0.42)] dark:border-white/10 dark:bg-[#1c1e22]/90 dark:hover:border-white/15 sm:p-6"
          >
            <div class="flex flex-col justify-between gap-5 md:flex-row md:items-center">
              <div class="flex min-w-0 items-start gap-3.5">
                <span class="grid h-10 w-10 shrink-0 place-items-center rounded-[12px] bg-[#f5f5f7] text-[#6e737a] dark:bg-white/[0.055] dark:text-white/45">
                  <ClipboardList class="h-4 w-4" aria-hidden="true" />
                </span>
                <div class="min-w-0">
                  <p class="break-all text-[11px] font-medium text-[#8b9097] dark:text-white/35">{{ t('orders.orderNo') }}：{{ order.order_no }}</p>
                  <div class="mt-1.5 flex flex-wrap items-baseline gap-x-3 gap-y-1">
                    <p class="text-[23px] font-semibold tracking-[-0.045em] text-[#17191c] tabular-nums dark:text-white">{{ formatMoney(order.total_amount, order.currency) }}</p>
                    <span class="text-[11px] text-[#8b9097] dark:text-white/35">{{ formatDate(order.created_at) }}</span>
                  </div>
                  <div v-if="hasDiscount(order)" class="mt-1.5 flex flex-wrap gap-2.5 text-[11px]">
                    <span v-if="hasDiscountAmount(order.discount_amount)" class="text-[#df3328] dark:text-[#ff8981]">{{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(order.discount_amount, order.currency) }}</span>
                    <span v-if="hasDiscountAmount(order.promotion_discount_amount)" class="text-[#df3328] dark:text-[#ff8981]">{{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}</span>
                  </div>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2.5 md:justify-end">
                <span class="guest-order-status" :data-tone="statusVariant(order.status)">
                  <span class="h-1.5 w-1.5 rounded-full bg-current"></span>
                  {{ statusLabel(order.status) }}
                </span>
                <RouterLink
                  :to="{ name: 'guest-order-detail', params: { order_no: order.order_no } }"
                  class="inline-flex h-9 items-center gap-1.5 rounded-full border border-black/[0.08] bg-white px-3.5 text-[11px] font-semibold text-[#5d6269] transition hover:-translate-y-px hover:border-black/[0.14] hover:text-[#17191c] dark:border-white/10 dark:bg-white/[0.055] dark:text-white/55 dark:hover:bg-white/[0.09] dark:hover:text-white"
                >
                  <Eye class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('guestOrders.viewDetails') }}
                </RouterLink>
                <RouterLink
                  v-if="order.status === 'pending_payment'"
                  :to="`/pay?guest=1&order_no=${order.order_no}`"
                  class="inline-flex h-9 items-center gap-1.5 rounded-full bg-[#17191c] px-3.5 text-[11px] font-semibold text-white transition hover:-translate-y-px hover:bg-[#2a2c31] dark:bg-white dark:text-[#17191c] dark:hover:bg-white/90"
                >
                  <CreditCard class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('guestOrders.payNow') }}
                </RouterLink>
              </div>
            </div>
          </article>
        </div>

        <div v-if="pagination.total_page > 1" class="mt-6 flex items-center justify-center gap-3">
          <button type="button" class="guest-order-page-button" :disabled="loading || pagination.page <= 1" @click="changePage(pagination.page - 1)">
            <ChevronLeft class="h-4 w-4" aria-hidden="true" />
          </button>
          <span class="text-[12px] font-semibold text-[#6e737a] dark:text-white/45">{{ pagination.page }} / {{ pagination.total_page }}</span>
          <button type="button" class="guest-order-page-button" :disabled="loading || pagination.page >= pagination.total_page" @click="changePage(pagination.page + 1)">
            <ChevronRight class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { AlertCircle, ChevronLeft, ChevronRight, ClipboardList, CreditCard, Eye, Hash, KeyRound, Lock, Mail, Search, ShieldCheck } from 'lucide-vue-next'
import { Input } from '@/components/ui/input'
import { useGuestOrders } from '../../composables/useGuestOrders'

const { t } = useI18n()

const {
  savedAuth, email, orderPassword, orderNo, loading, error, orders, pagination,
  hasSavedAuth, clearSaved, handleSearch, emptyMessage, changePage,
  statusLabel, statusVariant, formatMoney, formatDiscountMoney, hasDiscountAmount, hasDiscount, formatDate,
} = useGuestOrders()
</script>

<style scoped>
.guest-orders-page {
  min-height: 100vh;
  background:
    radial-gradient(ellipse at 14% 7%, rgba(0, 113, 227, 0.1), transparent 33%),
    radial-gradient(ellipse at 88% 76%, rgba(226, 56, 47, 0.07), transparent 32%),
    linear-gradient(180deg, #fbfbfd 0%, #f5f5f7 52%, #eeeef1 100%);
}

.vault-tokens .guest-orders-page {
  min-height: calc(100vh - 44px);
}

@media (max-width: 833px) {
  .vault-tokens .guest-orders-page {
    min-height: calc(100vh - 48px);
  }
}

.dark .guest-orders-page {
  background:
    radial-gradient(ellipse at 14% 7%, rgba(0, 113, 227, 0.12), transparent 33%),
    radial-gradient(ellipse at 88% 76%, rgba(226, 56, 47, 0.09), transparent 32%),
    linear-gradient(180deg, #0c0d0f 0%, #111214 52%, #15171a 100%);
}

.guest-orders-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(17, 19, 22, 0.026) 1px, transparent 1px),
    linear-gradient(90deg, rgba(17, 19, 22, 0.026) 1px, transparent 1px);
  background-size: 52px 52px;
  mask-image: radial-gradient(ellipse at 50% 23%, black 0%, transparent 72%);
  pointer-events: none;
}

.dark .guest-orders-grid {
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.032) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.032) 1px, transparent 1px);
}

.guest-orders-glow {
  position: absolute;
  border-radius: 999px;
  filter: blur(80px);
  pointer-events: none;
}

.guest-orders-glow-a {
  top: 8%;
  left: -7%;
  width: 320px;
  height: 320px;
  background: rgba(0, 113, 227, 0.075);
}

.guest-orders-glow-b {
  right: -6%;
  bottom: 12%;
  width: 280px;
  height: 280px;
  background: rgba(226, 56, 47, 0.065);
}

.guest-order-field {
  display: grid;
  gap: 8px;
}

.guest-order-field > span {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #5d6269;
  font-size: 11.5px;
  font-weight: 600;
}

.dark .guest-order-field > span {
  color: rgba(255, 255, 255, 0.45);
}

.guest-order-input {
  border-radius: 14px;
  border-color: rgba(17, 19, 22, 0.075);
  background: #f5f5f7;
  font-size: 13px;
  transition: border-color 180ms ease, background 180ms ease, box-shadow 180ms ease;
}

.guest-order-input:focus {
  border-color: rgba(0, 102, 204, 0.38);
  background: #fff;
  box-shadow: 0 0 0 4px rgba(0, 102, 204, 0.08);
}

.dark .guest-order-input {
  border-color: rgba(255, 255, 255, 0.09);
  background: rgba(255, 255, 255, 0.055);
}

.dark .guest-order-input:focus {
  border-color: rgba(90, 162, 255, 0.42);
  background: rgba(255, 255, 255, 0.075);
  box-shadow: 0 0 0 4px rgba(90, 162, 255, 0.1);
}

.guest-order-status {
  display: inline-flex;
  height: 26px;
  align-items: center;
  gap: 6px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 600;
}

.guest-order-status[data-tone='success'] {
  border-color: rgba(10, 125, 90, 0.14);
  background: #edf9f4;
  color: #0a7d5a;
}

.guest-order-status[data-tone='warning'] {
  border-color: rgba(183, 121, 0, 0.14);
  background: #fff8e8;
  color: #a36b00;
}

.guest-order-status[data-tone='danger'] {
  border-color: rgba(223, 51, 40, 0.14);
  background: #fff2f0;
  color: #c52d24;
}

.guest-order-status[data-tone='info'] {
  border-color: rgba(0, 102, 204, 0.14);
  background: #eef6ff;
  color: #0066cc;
}

.guest-order-status[data-tone='neutral'] {
  border-color: rgba(17, 19, 22, 0.06);
  background: #f5f5f7;
  color: #6e737a;
}

.dark .guest-order-status[data-tone='success'] {
  background: rgba(45, 212, 191, 0.1);
  color: #6ee7d8;
}

.dark .guest-order-status[data-tone='warning'] {
  background: rgba(246, 183, 60, 0.11);
  color: #f6c96f;
}

.dark .guest-order-status[data-tone='danger'] {
  background: rgba(255, 90, 79, 0.12);
  color: #ff948c;
}

.dark .guest-order-status[data-tone='info'] {
  background: rgba(90, 162, 255, 0.11);
  color: #8bc1ff;
}

.dark .guest-order-status[data-tone='neutral'] {
  background: rgba(255, 255, 255, 0.06);
  color: rgba(255, 255, 255, 0.5);
}

.guest-order-page-button {
  display: grid;
  width: 38px;
  height: 38px;
  place-items: center;
  border: 1px solid rgba(17, 19, 22, 0.07);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.75);
  color: #6e737a;
  transition: background 180ms ease, border-color 180ms ease, color 180ms ease;
}

.guest-order-page-button:hover:not(:disabled) {
  border-color: rgba(17, 19, 22, 0.13);
  background: #fff;
  color: #17191c;
}

.guest-order-page-button:disabled {
  cursor: not-allowed;
  opacity: 0.38;
}

.dark .guest-order-page-button {
  border-color: rgba(255, 255, 255, 0.09);
  background: rgba(255, 255, 255, 0.055);
  color: rgba(255, 255, 255, 0.45);
}

@media (max-width: 1279px) {
  .guest-order-submit {
    height: 48px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .guest-orders-page *,
  .guest-orders-page *::before,
  .guest-orders-page *::after {
    animation-duration: 0.001ms !important;
    transition-duration: 0.001ms !important;
  }
}
</style>
