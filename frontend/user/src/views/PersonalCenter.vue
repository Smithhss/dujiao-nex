<template>
  <div class="relative min-h-screen overflow-hidden bg-[#f5f5f7] pb-20 pt-24 text-foreground dark:bg-background">
    <div class="mx-auto w-full max-w-[1280px] px-4 sm:px-6 lg:px-8">
      <nav class="mb-6 flex items-center gap-1.5 text-[12px] font-medium text-muted-foreground">
        <RouterLink to="/" class="transition-colors hover:text-foreground">{{ t('nav.home') }}</RouterLink>
        <ChevronRight class="h-3.5 w-3.5" />
        <span class="text-foreground">{{ t('personalCenter.title') }}</span>
      </nav>

      <header class="relative mb-5 overflow-hidden rounded-[24px] border border-black/[0.06] bg-white shadow-[0_24px_70px_-56px_rgba(0,0,0,0.45)] dark:border-white/10 dark:bg-card">
        <div class="pointer-events-none absolute inset-x-0 top-0 h-36 bg-[radial-gradient(110%_130%_at_12%_0%,rgba(0,0,0,0.055),transparent_58%),radial-gradient(80%_120%_at_88%_0%,rgba(223,51,40,0.08),transparent_62%)] dark:bg-[radial-gradient(110%_130%_at_12%_0%,rgba(255,255,255,0.08),transparent_58%),radial-gradient(80%_120%_at_88%_0%,rgba(255,90,79,0.09),transparent_62%)]"></div>
        <div class="relative flex flex-col gap-5 p-5 sm:p-6 lg:flex-row lg:items-center lg:justify-between lg:p-7">
          <div class="flex min-w-0 items-center gap-4">
            <div class="grid h-[68px] w-[68px] flex-none place-items-center rounded-full bg-[#1d1d1f] text-[24px] font-semibold text-white shadow-[0_12px_26px_-14px_rgba(0,0,0,0.55)] dark:bg-white dark:text-[#1d1d1f]">
              {{ displayInitial }}
            </div>
            <div class="min-w-0">
              <p class="text-[11px] font-medium uppercase tracking-[0.18em] text-muted-foreground">
                {{ t('personalCenter.title') }}
              </p>
              <h1 class="mt-1 truncate text-[27px] font-semibold tracking-[-0.035em] text-foreground lg:text-[34px]">{{ userProfileStore.displayName }}</h1>
              <p class="mt-1 truncate text-[13px] text-muted-foreground">{{ userProfileStore.profile?.email || t('personalCenter.subtitle') }}</p>
            </div>
          </div>

          <div class="relative flex flex-wrap items-center gap-2">
            <span
              class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-[12px] font-medium"
              :class="emailVerifiedVariant === 'success'
                ? 'border-success/20 bg-success/[0.07] text-success'
                : 'border-warning/20 bg-warning/[0.07] text-warning'"
            >
              <ShieldCheck class="h-3.5 w-3.5" />
              {{ emailVerifiedLabel }}
            </span>
            <span
              v-if="userProfileStore.currentLevel"
              class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.07] bg-white/75 px-3 py-1.5 text-[12px] font-medium text-foreground shadow-[0_6px_18px_-14px_rgba(0,0,0,0.4)] backdrop-blur dark:border-white/10 dark:bg-white/[0.06]"
            >
              <img v-if="isImagePath(userProfileStore.currentLevel?.icon)" :src="getImageUrl(userProfileStore.currentLevel!.icon)" class="h-3.5 w-3.5 object-contain" alt="" />
              <span v-else-if="userProfileStore.currentLevel?.icon">{{ userProfileStore.currentLevel.icon }}</span>
              <Crown v-else class="h-3.5 w-3.5" />
              {{ levelName(userProfileStore.currentLevel) }}
            </span>
          </div>
        </div>
      </header>

      <div class="grid grid-cols-1 gap-5 lg:grid-cols-[248px_minmax(0,1fr)]">
        <aside class="min-w-0">
          <div class="rounded-[20px] border border-black/[0.06] bg-white p-2 shadow-[0_18px_50px_-44px_rgba(0,0,0,0.4)] dark:border-white/10 dark:bg-card lg:sticky lg:top-[84px]">
            <div class="hidden flex-col gap-0.5 lg:flex">
              <button
                v-for="item in visibleSectionItems"
                :key="item.key"
                type="button"
                @click="switchSection(item.key)"
                class="flex w-full items-center gap-2.5 rounded-[13px] px-3.5 py-2.5 text-left text-[13px] font-medium transition-colors"
                :class="currentSection === item.key
                  ? 'bg-[#1d1d1f] text-white dark:bg-white dark:text-[#1d1d1f]'
                  : 'text-muted-foreground hover:bg-black/[0.035] hover:text-foreground dark:hover:bg-white/[0.06]'"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0" />
                <span class="truncate">{{ t(item.label) }}</span>
              </button>
            </div>

            <div class="lg:hidden">
              <div class="flex gap-1.5 overflow-x-auto pb-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
                <button
                  v-for="item in visibleSectionItems"
                  :key="item.key"
                  type="button"
                  @click="switchSection(item.key)"
                  class="shrink-0 rounded-full px-3.5 py-2 text-[12px] font-medium transition-colors"
                  :class="currentSection === item.key
                    ? 'bg-[#1d1d1f] text-white dark:bg-white dark:text-[#1d1d1f]'
                    : 'bg-[#f5f5f7] text-muted-foreground hover:text-foreground dark:bg-white/[0.06]'"
                >
                  <span class="flex items-center gap-1.5">
                    <component :is="item.icon" class="h-3.5 w-3.5" />
                    <span>{{ t(item.label) }}</span>
                  </span>
                </button>
              </div>
            </div>
          </div>
        </aside>

        <section class="min-w-0 space-y-5">
          <Alert
            v-if="globalAlert"
            :variant="pageAlertVariant(globalAlert.level)"
            :class="pageAlertToneClass(globalAlert.level)"
          >
            <AlertDescription>{{ globalAlert.message }}</AlertDescription>
          </Alert>

          <template v-if="currentSection === 'overview'">
            <!-- 数据一览 -->
            <div class="grid grid-cols-2 gap-3 xl:grid-cols-4">
              <div class="rounded-[18px] border border-black/[0.06] bg-white p-4 transition-colors hover:border-black/[0.1] dark:border-white/10 dark:bg-card dark:hover:border-white/[0.16] sm:p-5">
                <div class="flex items-start justify-between gap-2">
                  <p class="text-[11px] font-medium leading-tight text-muted-foreground">{{ t('personalCenter.tabs.orders') }}</p>
                  <span class="grid h-8 w-8 flex-none place-items-center rounded-full bg-[#f5f5f7] text-foreground/55 dark:bg-white/[0.06]">
                    <ShoppingBag class="h-4 w-4" />
                  </span>
                </div>
                <p class="mt-5 text-[26px] font-semibold leading-none tracking-[-0.04em] tabular-nums text-foreground">
                  {{ userProfileStore.loadingOrders ? '—' : userProfileStore.ordersTotal }}
                </p>
              </div>
              <div class="rounded-[18px] border border-black/[0.06] bg-white p-4 transition-colors hover:border-black/[0.1] dark:border-white/10 dark:bg-card dark:hover:border-white/[0.16] sm:p-5">
                <div class="flex items-start justify-between gap-2">
                  <p class="text-[11px] font-medium leading-tight text-muted-foreground">{{ t('personalCenter.memberLevel.currentLevel') }}</p>
                  <span class="grid h-8 w-8 flex-none place-items-center rounded-full bg-[#f5f5f7] text-foreground/55 dark:bg-white/[0.06]">
                    <Crown class="h-4 w-4" />
                  </span>
                </div>
                <p class="mt-5 flex min-w-0 items-center gap-1.5 truncate text-[17px] font-semibold tracking-[-0.02em] text-foreground">
                  <img v-if="isImagePath(userProfileStore.currentLevel?.icon)" :src="getImageUrl(userProfileStore.currentLevel!.icon)" class="h-4 w-4 shrink-0 object-contain" alt="" />
                  <span class="truncate">{{ levelName(userProfileStore.currentLevel) }}</span>
                </p>
              </div>
              <div class="rounded-[18px] border border-black/[0.06] bg-white p-4 transition-colors hover:border-black/[0.1] dark:border-white/10 dark:bg-card dark:hover:border-white/[0.16] sm:p-5">
                <div class="flex items-start justify-between gap-2">
                  <p class="text-[11px] font-medium leading-tight text-muted-foreground">{{ t('personalCenter.memberLevel.discountRate') }}</p>
                  <span class="grid h-8 w-8 flex-none place-items-center rounded-full bg-[#f5f5f7] text-foreground/55 dark:bg-white/[0.06]">
                    <Percent class="h-4 w-4" />
                  </span>
                </div>
                <p class="mt-5 text-[23px] font-semibold leading-none tracking-[-0.03em] text-foreground">{{ discountText }}</p>
              </div>
              <div class="rounded-[18px] border border-black/[0.06] bg-white p-4 transition-colors hover:border-black/[0.1] dark:border-white/10 dark:bg-card dark:hover:border-white/[0.16] sm:p-5">
                <div class="flex items-start justify-between gap-2">
                  <p class="text-[11px] font-medium leading-tight text-muted-foreground">{{ t('personalCenter.overview.accountLabel') }}</p>
                  <span class="grid h-8 w-8 flex-none place-items-center rounded-full bg-[#f5f5f7] text-foreground/55 dark:bg-white/[0.06]">
                    <ShieldCheck class="h-4 w-4" />
                  </span>
                </div>
                <p class="mt-5 text-[17px] font-semibold tracking-[-0.02em]" :class="emailVerifiedVariant === 'success' ? 'text-success' : 'text-warning'">{{ emailVerifiedLabel }}</p>
              </div>
            </div>

            <!-- Member level card -->
            <div v-if="userProfileStore.memberLevels.length > 0" class="rounded-[24px] border border-black/[0.06] bg-white p-5 dark:border-white/10 dark:bg-card md:p-7">
              <!-- Current level header -->
              <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div class="flex items-center gap-3.5">
                  <div class="grid h-11 w-11 shrink-0 place-items-center rounded-[14px] bg-[#f5f5f7] text-xl dark:bg-white/[0.06]">
                    <img v-if="isImagePath(userProfileStore.currentLevel?.icon)" :src="getImageUrl(userProfileStore.currentLevel!.icon)" class="h-7 w-7 object-contain" alt="" />
                    <Crown v-else class="h-5 w-5 text-foreground/70" :stroke-width="1.6" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">{{ t('personalCenter.memberLevel.currentLevel') }}</p>
                    <p class="mt-0.5 truncate text-[18px] font-semibold tracking-[-0.02em] text-foreground">{{ levelName(userProfileStore.currentLevel) }}</p>
                  </div>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <span class="inline-flex items-center rounded-full border border-black/[0.07] bg-[#f5f5f7] px-3 py-1 text-[12px] font-medium text-foreground dark:border-white/10 dark:bg-white/[0.06]">
                    {{ t('personalCenter.memberLevel.discountRate') }}
                    {{ userProfileStore.currentLevel && userProfileStore.currentLevel.discount_rate < 100
                      ? t('personalCenter.memberLevel.discountOff', { n: userProfileStore.currentLevel.discount_rate / 10 })
                      : t('personalCenter.memberLevel.noDiscount')
                    }}
                  </span>
                  <span
                    v-if="!userProfileStore.nextLevel && userProfileStore.currentLevel"
                    class="inline-flex items-center rounded-full border border-black/[0.07] bg-white px-3 py-1 text-[12px] font-medium text-muted-foreground dark:border-white/10 dark:bg-white/[0.04]"
                  >
                    {{ t('personalCenter.memberLevel.highestLevel') }}
                  </span>
                </div>
              </div>

              <!-- Next level upgrade progress -->
              <div v-if="userProfileStore.nextLevel" class="mt-5 rounded-[18px] border border-black/[0.06] bg-[#fafafa] p-4 dark:border-white/10 dark:bg-white/[0.035]">
                <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
                  <!-- Next level info -->
                  <div class="flex items-center gap-3">
                    <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-muted text-base opacity-60">
                      <img v-if="isImagePath(userProfileStore.nextLevel.icon)" :src="getImageUrl(userProfileStore.nextLevel.icon)" class="h-6 w-6 object-contain" alt="" />
                      <Crown v-else class="h-5 w-5 text-muted-foreground/70" :stroke-width="1.6" />
                    </div>
                    <div class="min-w-0">
                      <p class="text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">{{ t('personalCenter.memberLevel.nextLevel') }}</p>
                      <div class="mt-0.5 flex items-center gap-2">
                        <span class="truncate text-sm font-bold text-muted-foreground">{{ levelName(userProfileStore.nextLevel) }}</span>
                        <span v-if="userProfileStore.nextLevel.discount_rate < 100" class="shrink-0 text-xs font-medium text-primary">
                          {{ t('personalCenter.memberLevel.discountOff', { n: userProfileStore.nextLevel.discount_rate / 10 }) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Progress bars -->
                <div v-if="userProfileStore.upgradeProgress" class="mt-3.5 space-y-3">
                  <div v-if="userProfileStore.upgradeProgress.rechargePercent !== null">
                    <div class="mb-1.5 flex items-center justify-between">
                      <span class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.memberLevel.rechargeProgress') }}</span>
                      <span class="text-xs tabular-nums text-muted-foreground">
                        {{ userProfileStore.upgradeProgress.recharged.toFixed(2) }}
                        <span class="mx-0.5 opacity-40">/</span>
                        {{ userProfileStore.upgradeProgress.rechargeThreshold.toFixed(2) }}
                      </span>
                    </div>
                    <div class="relative h-1.5 w-full overflow-hidden rounded-full bg-muted">
                      <div
                        class="absolute inset-y-0 left-0 rounded-full bg-foreground transition-all duration-700 ease-out"
                        :style="{ width: userProfileStore.upgradeProgress.rechargePercent + '%' }"
                      ></div>
                    </div>
                  </div>
                  <div v-if="userProfileStore.upgradeProgress.spendPercent !== null">
                    <div class="mb-1.5 flex items-center justify-between">
                      <span class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.memberLevel.spendProgress') }}</span>
                      <span class="text-xs tabular-nums text-muted-foreground">
                        {{ userProfileStore.upgradeProgress.spent.toFixed(2) }}
                        <span class="mx-0.5 opacity-40">/</span>
                        {{ userProfileStore.upgradeProgress.spendThreshold.toFixed(2) }}
                      </span>
                    </div>
                    <div class="relative h-1.5 w-full overflow-hidden rounded-full bg-muted">
                      <div
                        class="absolute inset-y-0 left-0 rounded-full bg-foreground transition-all duration-700 ease-out"
                        :style="{ width: userProfileStore.upgradeProgress.spendPercent + '%' }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div class="rounded-[24px] border border-black/[0.06] bg-white p-5 dark:border-white/10 dark:bg-card md:p-7">
              <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
                <h3 class="text-[20px] font-semibold tracking-[-0.02em] text-foreground">{{ t('personalCenter.overview.recentOrdersTitle') }}</h3>
                <Button as-child variant="ghost" size="sm" class="rounded-full text-[12px] font-medium text-muted-foreground hover:text-foreground">
                  <router-link to="/me/orders">{{ t('personalCenter.overview.viewAllOrders') }}</router-link>
                </Button>
              </div>

              <div v-if="userProfileStore.loadingOrders" class="space-y-3">
                <div
                  v-for="idx in 3"
                  :key="idx"
                  class="h-16 animate-pulse rounded-xl border bg-muted"
                ></div>
              </div>

              <div v-else-if="userProfileStore.recentOrders.length === 0" class="rounded-xl border border-dashed px-4 py-5 text-sm text-muted-foreground">
                {{ t('personalCenter.overview.emptyOrders') }}
              </div>

              <div v-else class="divide-y divide-black/[0.06] dark:divide-white/10">
                <div
                  v-for="order in userProfileStore.recentOrders"
                  :key="order.order_no"
                  class="py-4 transition-colors first:pt-2 last:pb-0"
                >
                  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                      <div class="text-xs text-muted-foreground">{{ t('orders.orderNo') }}：{{ order.order_no }}</div>
                      <div class="mt-1 text-[15px] font-semibold tracking-[-0.01em] text-foreground">
                        {{ formatMoney(order.total_amount, order.currency) }}
                      </div>
                      <div class="mt-1 text-xs text-muted-foreground">{{ formatDate(order.created_at) }}</div>
                    </div>
                    <div class="flex flex-wrap items-center gap-2">
                      <Badge :variant="statusVariant(order.status)" size="sm">
                        {{ statusLabel(order.status) }}
                      </Badge>
                      <Button as-child variant="outline" size="sm" class="rounded-full">
                        <router-link :to="`/orders/${order.order_no}`">{{ t('orders.viewDetails') }}</router-link>
                      </Button>
                      <Button v-if="order.status === 'pending_payment'" as-child size="sm" class="rounded-full">
                        <router-link :to="`/pay?order_no=${order.order_no}`">{{ t('orders.payNow') }}</router-link>
                      </Button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </template>

          <ProfilePanel v-else-if="currentSection === 'profile'" />
          <SecurityPanel v-else-if="currentSection === 'security'" />
          <OrdersPanel v-else-if="currentSection === 'orders'" />
          <WalletPanel v-else-if="currentSection === 'wallet'" />
          <AffiliatePanel v-else-if="currentSection === 'affiliate'" />
          <div v-else-if="currentSection === 'reseller' && canAccessResellerConsole" class="rounded-2xl border bg-card p-6 shadow-sm">
            <h2 class="text-xl font-bold text-foreground">{{ t('resellerConsole.title') }}</h2>
            <p class="mt-2 text-sm text-muted-foreground">{{ t('resellerConsole.dashboard.description') }}</p>
            <Button as-child class="mt-5">
              <router-link to="/reseller">{{ t('resellerConsole.nav.dashboard') }}</router-link>
            </Button>
          </div>
          <GiftCardPanel v-else-if="currentSection === 'giftCard'" />
          <ApiPanel v-else-if="currentSection === 'api'" />
          <OrdersPanel v-else />
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronRight, Crown, ShoppingBag, ShieldCheck, Percent } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import ProfilePanel from './personal/ProfilePanel.vue'
import SecurityPanel from './personal/SecurityPanel.vue'
import OrdersPanel from './personal/OrdersPanel.vue'
import WalletPanel from './personal/WalletPanel.vue'
import GiftCardPanel from './personal/GiftCardPanel.vue'
import AffiliatePanel from './personal/AffiliatePanel.vue'
import ApiPanel from './personal/ApiPanel.vue'
import { usePersonalCenter, type PersonalSection } from '../composables/usePersonalCenter'

const { t } = useI18n()

const props = withDefaults(defineProps<{ section?: PersonalSection }>(), {
  section: 'overview',
})

const {
  userProfileStore, canAccessResellerConsole, visibleSectionItems, currentSection, globalAlert,
  displayInitial, switchSection, statusLabel, statusVariant, formatMoney, formatDate,
  emailVerifiedLabel, emailVerifiedVariant, discountText, isImagePath, levelName,
} = usePersonalCenter(() => props.section)
</script>
