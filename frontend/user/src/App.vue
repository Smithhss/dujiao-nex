<template>
  <div id="app" class="min-h-screen bg-background text-foreground flex flex-col">
    <!-- vault 模板：自带顶栏/页脚的外壳包裹页面（控制台仍走下方分支） -->
    <VaultLayout v-if="isVault && !isResellerConsole">
      <ErrorBoundary>
        <RouterView v-slot="{ Component }">
          <Transition name="page-fade" mode="out-in">
            <component :is="Component" />
          </Transition>
        </RouterView>
      </ErrorBoundary>
    </VaultLayout>

    <!-- classic 模板 / 分销控制台（保持原有结构不变） -->
    <template v-else>
      <PromoBar
        v-if="!isResellerConsole && promoBarAnnouncement"
        :key="promoBarAnnouncement.version"
        :announcement="promoBarAnnouncement"
        @update:visible="promoBarVisible = $event"
      />
      <div v-if="!isResellerConsole && promoBarHeight > 0" class="h-[36px]" aria-hidden="true"></div>
      <StorefrontHeader v-if="!isResellerConsole" :top-offset="promoBarHeight" />
      <main class="flex-1" :class="isResellerConsole ? '' : 'pb-14 lg:pb-0'">
        <ErrorBoundary>
          <RouterView v-slot="{ Component }">
            <Transition name="page-fade" mode="out-in">
              <component :is="Component" />
            </Transition>
          </RouterView>
        </ErrorBoundary>
      </main>
      <Footer v-if="!isResellerConsole" />
      <BackToTop v-if="!isResellerConsole" />
      <MobileBottomNav v-if="!isResellerConsole" />
    </template>

    <Loading :loading="appStore.loading" />
    <Toast />
    <ConfirmDialog />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from './stores/app'
import { getActiveTemplate } from './templates/registry'
import StorefrontHeader from './components/storefront/StorefrontHeader.vue'
import PromoBar from './components/PromoBar.vue'
import Footer from './components/Footer.vue'
import Loading from './components/Loading.vue'
import Toast from './components/Toast.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import ErrorBoundary from './components/ErrorBoundary.vue'
import BackToTop from './components/BackToTop.vue'
import MobileBottomNav from './components/MobileBottomNav.vue'
import type { HomeAnnouncement } from './composables/useAnnouncement'

// vault 外壳按需加载，classic 用户不会拉取其 chunk/样式
const VaultLayout = defineAsyncComponent(() => import('./templates/vault/layout/VaultLayout.vue'))

// config 由 router.beforeEach 统一加载，无需在此重复调用
const appStore = useAppStore()
const route = useRoute()
const isResellerConsole = computed(() => route.meta.resellerConsole === true)
// getActiveTemplate 读取 appStore.config（响应式），config 加载后会重新计算
const isVault = computed(() => getActiveTemplate() === 'vault')
const promoBarVisible = ref(false)
const promoBarAnnouncement = computed<HomeAnnouncement | null>(() => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (!announcement || (announcement.display_mode !== 'bar' && announcement.display_mode !== 'both')) {
    return null
  }
  return announcement
})
const promoBarHeight = computed(() => (promoBarAnnouncement.value && promoBarVisible.value ? 36 : 0))
</script>

<style>
.page-fade-enter-active,
.page-fade-leave-active {
  transition:
    opacity 280ms cubic-bezier(0.16, 1, 0.3, 1),
    transform 420ms cubic-bezier(0.16, 1, 0.3, 1),
    filter 320ms cubic-bezier(0.16, 1, 0.3, 1);
  will-change: opacity, transform, filter;
}

.page-fade-enter-from,
.page-fade-leave-to {
  opacity: 0;
  filter: blur(3px);
  transform: translate3d(0, 8px, 0) scale(0.996);
}

.page-fade-leave-to {
  transform: translate3d(0, -4px, 0) scale(0.998);
}

@media (prefers-reduced-motion: reduce) {
  .page-fade-enter-active,
  .page-fade-leave-active {
    transition: opacity 120ms ease;
  }

  .page-fade-enter-from,
  .page-fade-leave-to {
    filter: none;
    transform: none;
  }
}
</style>
