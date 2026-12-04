<template>
  <div class="vault-scope">
    <PromoBar
      v-if="promoBarAnnouncement"
      :key="promoBarAnnouncement.version"
      :announcement="promoBarAnnouncement"
      @update:visible="promoBarVisible = $event"
    />
    <div v-if="promoBarHeight > 0" class="h-[36px]" aria-hidden="true"></div>
    <StorefrontHeader :top-offset="promoBarHeight" />
    <div class="vault-header-spacer" aria-hidden="true"></div>

    <!-- 页面内容 -->
    <main class="flex-1">
      <slot />
    </main>

    <SiteFooter class="mt-[var(--gap-block)]" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useAppStore } from '../../../stores/app'
import SiteFooter from '../../../components/Footer.vue'
import PromoBar from '../../../components/PromoBar.vue'
import StorefrontHeader from '../../../components/storefront/StorefrontHeader.vue'
import type { HomeAnnouncement } from '../../../composables/useAnnouncement'
import '../styles/vault.css'

const appStore = useAppStore()
const promoBarVisible = ref(false)
const promoBarAnnouncement = computed<HomeAnnouncement | null>(() => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (!announcement || (announcement.display_mode !== 'bar' && announcement.display_mode !== 'both')) {
    return null
  }
  return announcement
})
const promoBarHeight = computed(() => (promoBarAnnouncement.value && promoBarVisible.value ? 36 : 0))

onMounted(() => {
  // Teleport 到 body 的浮层（Toast / ConfirmDialog / 公告弹窗 / Select 下拉）在
  // .vault-scope 之外，靠 body 上的这个 class 拿到 vault 配色，详见 styles/vault.css
  document.body.classList.add('vault-tokens')
})
onUnmounted(() => {
  document.body.classList.remove('vault-tokens')
})
</script>

<style scoped>
.vault-header-spacer {
  height: 44px;
}

@media (max-width: 833px) {
  .vault-header-spacer {
    height: 48px;
  }
}
</style>
