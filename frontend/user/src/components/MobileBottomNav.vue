<template>
  <nav class="mobile-bottom-nav fixed bottom-0 left-0 right-0 z-40 border-t border-black/[0.06] bg-card/92 shadow-[0_-12px_32px_-26px_rgba(0,0,0,0.45)] backdrop-blur-xl theme-safe-bottom dark:border-white/10 lg:hidden">
    <div class="flex items-stretch h-14">
      <router-link
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        class="group relative flex min-h-[44px] flex-1 flex-col items-center justify-center gap-1 transition-colors"
        :class="isActive(item.path) ? 'text-foreground' : 'text-muted-foreground'"
      >
        <span
          v-if="isActive(item.path)"
          class="absolute top-0 h-[2px] w-5 rounded-full bg-foreground"
          aria-hidden="true"
        ></span>
        <span
          class="grid h-7 w-7 place-items-center rounded-full transition duration-200"
          :class="isActive(item.path)
            ? 'bg-black/[0.055] ring-1 ring-black/[0.04] dark:bg-white/[0.08] dark:ring-white/[0.06]'
            : 'group-hover:bg-secondary/70'"
        >
          <House v-if="item.icon === 'home'" class="h-[18px] w-[18px]" :stroke-width="1.8" />
          <Grid2X2 v-else-if="item.icon === 'products'" class="h-[18px] w-[18px]" :stroke-width="1.8" />
          <div v-else-if="item.icon === 'cart'" class="relative">
            <ShoppingBag class="h-[18px] w-[18px]" :stroke-width="1.8" />
            <span v-if="cartCount > 0"
              class="absolute -right-2.5 -top-2 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-[#df3328] px-1 text-[9px] font-bold text-white ring-2 ring-card dark:bg-[#ff5a4f] dark:ring-[#1c1c1e]">
              {{ cartCount > 99 ? '99+' : cartCount }}
            </span>
          </div>
          <CircleUserRound v-else-if="item.icon === 'me'" class="h-[18px] w-[18px]" :stroke-width="1.8" />
        </span>
        <span class="text-[10px] leading-none" :class="isActive(item.path) ? 'font-semibold' : 'font-medium'">{{ t(item.label) }}</span>
      </router-link>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { CircleUserRound, Grid2X2, House, ShoppingBag } from 'lucide-vue-next'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useAppStore } from '../stores/app'

const route = useRoute()
const { t } = useI18n()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const appStore = useAppStore()

const cartCount = computed(() => cartStore.totalItems)
const isListMode = computed(() => appStore.config?.template_mode === 'list')

const navItems = computed(() => {
  const items = [
    { path: '/', icon: 'home', label: 'bottomNav.home' },
    ...(!isListMode.value ? [{ path: '/products', icon: 'products', label: 'bottomNav.products' }] : []),
    { path: '/cart', icon: 'cart', label: 'bottomNav.cart' },
    { path: userAuthStore.isAuthenticated ? '/me' : '/auth/login', icon: 'me', label: 'bottomNav.me' },
  ]
  return items
})

const isActive = (path: string) => {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}
</script>
