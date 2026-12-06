<template>
  <header
    ref="headerEl"
    class="storefront-header"
    :class="{ 'is-scrolled': isScrolled }"
    :style="{ top: `${topOffset}px` }"
  >
    <div class="sf-nav">
      <RouterLink class="sf-brand" to="/" :title="brandName" :aria-label="brandName" @click="handleHomeClick">
        <BrandMark v-if="!brandLogo" />
        <img v-if="brandLogo" :src="brandLogo" :alt="brandName" class="sf-brand-image" />
        <span class="sf-brand-text">{{ brandName }}</span>
      </RouterLink>

      <nav class="sf-main" :aria-label="t('storefrontHeader.menu')">
        <RouterLink
          class="sf-link"
          :class="{ 'is-active': isHomeActive }"
          to="/"
          @click="handleHomeClick"
        >
          {{ t('nav.home') }}
        </RouterLink>

        <button
          v-for="group in navGroups"
          :key="group.id"
          type="button"
          class="sf-link"
          :class="{ 'is-active': isCategoryActive(group) }"
          :aria-expanded="activeCategory?.id === group.id && desktopMenuOpen"
          aria-haspopup="true"
          aria-controls="storefront-mega-menu"
          @mouseenter="openCategoryOnHover($event, group)"
          @mouseleave="scheduleDesktopMenuClose"
          @click="openCategory($event, group)"
        >
          {{ categoryName(group) }}
        </button>

        <RouterLink
          v-if="hasMoreCategories || navGroups.length === 0"
          class="sf-link"
          to="/products"
          @click="closeAll"
        >
          {{ t('storefrontHeader.allProducts') }}
        </RouterLink>

        <button
          type="button"
          class="sf-link"
          :class="{ 'is-active': helpPanelOpen || isHelpRoute }"
          :aria-expanded="helpPanelOpen"
          aria-haspopup="true"
          aria-controls="storefront-mega-menu"
          @mouseenter="openHelpOnHover($event)"
          @mouseleave="scheduleDesktopMenuClose"
          @click="openHelp($event)"
        >
          {{ t('storefrontHeader.help') }}
        </button>
      </nav>

      <form class="sf-search" role="search" @submit.prevent="submitSearch">
        <Search class="sf-search-icon" aria-hidden="true" />
        <input
          v-model="searchQuery"
          type="search"
          class="sf-search-input"
          :placeholder="t('products.searchBoxPlaceholder')"
          :aria-label="t('storefrontHeader.search')"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="sf-search-clear"
          :aria-label="t('blog.searchClear')"
          @click="searchQuery = ''"
        >
          <X aria-hidden="true" />
        </button>
      </form>

      <div class="sf-actions">
        <div class="sf-desktop-actions">
          <button type="button" class="sf-icon-button sf-search-trigger" :aria-label="t('storefrontHeader.search')" @click="openSearch">
            <Search aria-hidden="true" />
          </button>
          <RouterLink class="sf-icon-button" to="/cart" :aria-label="t('navbar.cart')" @click="closeAll">
            <ShoppingBag aria-hidden="true" />
            <span v-if="cartCount > 0" class="sf-cart-count">{{ cartCount > 99 ? '99+' : cartCount }}</span>
          </RouterLink>
          <button
            ref="accountButton"
            type="button"
            class="sf-icon-button"
            :class="{ 'is-open': accountOpen }"
            :aria-label="t('storefrontHeader.account')"
            :aria-expanded="accountOpen"
            @click.stop="toggleAccount"
          >
            <UserRound aria-hidden="true" />
          </button>
        </div>

        <div class="sf-mobile-actions">
          <button type="button" class="sf-icon-button" :aria-label="t('storefrontHeader.search')" @click="openSearch">
            <Search aria-hidden="true" />
          </button>
          <button
            ref="mobileMenuButton"
            type="button"
            class="sf-icon-button"
            :class="{ 'is-open': mobileMenuOpen }"
            :aria-label="mobileMenuOpen ? t('storefrontHeader.closeMenu') : t('storefrontHeader.openMenu')"
            :aria-expanded="mobileMenuOpen"
            aria-controls="storefront-mobile-menu"
            @click="toggleMobileMenu"
          >
            <X v-if="mobileMenuOpen" aria-hidden="true" />
            <Menu v-else aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>

    <Transition name="sf-account">
      <form v-if="searchOpen" class="sf-mobile-search" role="search" @submit.prevent="submitSearch">
        <Search class="sf-search-icon" aria-hidden="true" />
        <input
          ref="mobileSearchInput"
          v-model="searchQuery"
          type="search"
          class="sf-search-input"
          :placeholder="t('products.searchBoxPlaceholder')"
          :aria-label="t('storefrontHeader.search')"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="sf-search-clear"
          :aria-label="t('blog.searchClear')"
          @click="searchQuery = ''"
        >
          <X aria-hidden="true" />
        </button>
        <button type="submit" class="sf-mobile-search-submit">{{ t('storefrontHeader.search') }}</button>
      </form>
    </Transition>

    <Transition name="sf-account">
      <div v-if="accountOpen" class="sf-account-popover">
        <p class="sf-popover-label">{{ t('storefrontHeader.account') }}</p>
        <RouterLink v-if="userAuthStore.isAuthenticated" class="sf-popover-link" to="/me" @click="closeAll">
          <UserRound aria-hidden="true" />
          {{ t('navbar.personalCenter') }}
        </RouterLink>
        <RouterLink v-else class="sf-popover-link" to="/auth/login" @click="closeAll">
          <LogIn aria-hidden="true" />
          {{ t('navbar.login') }}
        </RouterLink>
        <RouterLink
          v-if="!userAuthStore.isAuthenticated"
          class="sf-popover-link"
          to="/guest/orders"
          @click="closeAll"
        >
          <ClipboardList aria-hidden="true" />
          {{ t('navbar.guestOrders') }}
        </RouterLink>
        <button
          v-if="userAuthStore.isAuthenticated"
          type="button"
          class="sf-popover-link sf-popover-danger"
          @click="logout"
        >
          <LogOut aria-hidden="true" />
          {{ t('navbar.logout') }}
        </button>

        <div class="sf-popover-divider"></div>
        <p class="sf-popover-label">{{ t('navbar.selectLanguage') }}</p>
        <div class="sf-language-grid">
          <button
            v-for="language in languages"
            :key="language.code"
            type="button"
            class="sf-language-button"
            :class="{ 'is-active': appStore.locale === language.code }"
            @click="changeLanguage(language.code)"
          >
            {{ language.shortName }}
          </button>
        </div>
        <button type="button" class="sf-popover-link" @click="toggleTheme">
          <Sun v-if="theme === 'dark'" aria-hidden="true" />
          <Moon v-else aria-hidden="true" />
          {{ theme === 'dark' ? t('storefrontHeader.lightAppearance') : t('storefrontHeader.darkAppearance') }}
        </button>
      </div>
    </Transition>
  </header>

  <Teleport to="body">
    <Transition name="sf-curtain">
      <div
        v-if="desktopMenuOpen"
        class="sf-curtain"
        :style="{ top: `${topOffset + 44}px` }"
        aria-hidden="true"
        @click="closeDesktopMenu(true)"
      ></div>
    </Transition>

    <Transition name="sf-mega">
      <section
        v-if="desktopMenuOpen"
        id="storefront-mega-menu"
        class="sf-mega"
        :style="{ top: `${topOffset + 44}px` }"
        :aria-label="helpPanelOpen ? t('storefrontHeader.help') : activeCategory ? categoryName(activeCategory) : t('storefrontHeader.menu')"
        @mouseenter="cancelDesktopMenuClose"
        @mouseleave="scheduleDesktopMenuClose"
      >
        <div v-if="activeCategory" :key="activeCategory.id" class="sf-mega-inner">
          <div class="sf-mega-primary">
            <p class="sf-mega-eyebrow">{{ t('storefrontHeader.shopCategory', { name: categoryName(activeCategory) }) }}</p>
            <div class="sf-mega-large-links">
              <RouterLink
                v-for="child in categoryLinks"
                :key="child.id"
                :to="categoryPath(child)"
                @click="closeDesktopMenu(false)"
              >
                {{ categoryName(child) }}
              </RouterLink>
              <RouterLink to="/products" @click="closeDesktopMenu(false)">
                {{ t('storefrontHeader.allProducts') }}
              </RouterLink>
            </div>
            <p class="sf-mega-note">{{ t('storefrontHeader.categoryNote') }}</p>
          </div>

          <div>
            <p class="sf-mega-eyebrow">{{ t('storefrontHeader.popularProducts') }}</p>
            <div v-if="menuProductsLoading" class="sf-product-list" aria-live="polite">
              <span v-for="index in 4" :key="index" class="sf-product-skeleton"></span>
            </div>
            <div v-else-if="menuProducts.length" class="sf-product-list">
              <RouterLink
                v-for="product in menuProducts"
                :key="product.id"
                class="sf-product-link"
                :to="`/products/${product.slug}`"
                @click="closeDesktopMenu(false)"
              >
                <span>{{ productName(product) }}</span>
                <span>{{ productPrice(product) }}</span>
              </RouterLink>
            </div>
            <p v-else class="sf-mega-empty">{{ t('storefrontHeader.noProducts') }}</p>
            <RouterLink
              class="sf-mega-more"
              :to="categoryPath(activeCategory)"
              @click="closeDesktopMenu(false)"
            >
              {{ t('storefrontHeader.viewCategory', { name: categoryName(activeCategory) }) }}
              <ChevronRight aria-hidden="true" />
            </RouterLink>
          </div>

          <div>
            <p class="sf-mega-eyebrow">{{ t('storefrontHeader.services') }}</p>
            <div class="sf-service-links">
              <a
                v-for="link in serviceLinks"
                :key="link.key"
                :href="link.path"
                :target="link.target"
                :rel="link.target === '_blank' ? 'noopener noreferrer' : undefined"
                @click="handleServiceLink($event, link)"
              >
                {{ link.label }}
              </a>
            </div>
          </div>
        </div>

        <div v-else class="sf-mega-inner sf-help-inner">
          <div class="sf-mega-primary">
            <p class="sf-mega-eyebrow">{{ t('storefrontHeader.services') }}</p>
            <div class="sf-mega-large-links">
              <a
                v-for="link in serviceLinks"
                :key="link.key"
                :href="link.path"
                :target="link.target"
                :rel="link.target === '_blank' ? 'noopener noreferrer' : undefined"
                @click="handleServiceLink($event, link)"
              >
                {{ link.label }}
              </a>
            </div>
            <p class="sf-mega-note">{{ t('storefrontHeader.serviceNote') }}</p>
          </div>

          <div>
            <p class="sf-mega-eyebrow">{{ t('storefrontHeader.account') }}</p>
            <div class="sf-service-links">
              <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" @click="closeDesktopMenu(false)">
                {{ t('navbar.personalCenter') }}
              </RouterLink>
              <RouterLink v-else to="/auth/login" @click="closeDesktopMenu(false)">
                {{ t('navbar.login') }}
              </RouterLink>
              <RouterLink v-if="!userAuthStore.isAuthenticated" to="/guest/orders" @click="closeDesktopMenu(false)">
                {{ t('navbar.guestOrders') }}
              </RouterLink>
              <RouterLink to="/cart" @click="closeDesktopMenu(false)">{{ t('navbar.cart') }}</RouterLink>
              <button v-if="userAuthStore.isAuthenticated" type="button" class="sf-inline-button" @click="logout">
                {{ t('navbar.logout') }}
              </button>
            </div>
          </div>

          <div>
            <p class="sf-mega-eyebrow">{{ t('storefrontHeader.preferences') }}</p>
            <div class="sf-service-links">
              <button type="button" class="sf-inline-button" @click="toggleTheme">
                {{ theme === 'dark' ? t('storefrontHeader.lightAppearance') : t('storefrontHeader.darkAppearance') }}
              </button>
              <button
                v-for="language in languages"
                :key="language.code"
                type="button"
                class="sf-inline-button sf-inline-language"
                :class="{ 'is-active': appStore.locale === language.code }"
                @click="changeLanguage(language.code)"
              >
                {{ language.name }}
              </button>
            </div>
          </div>
        </div>
      </section>
    </Transition>

    <Transition name="sf-mobile">
      <section
        v-if="mobileMenuOpen"
        id="storefront-mobile-menu"
        class="sf-mobile-menu"
        :style="{ top: `${topOffset + 48}px` }"
        :aria-label="t('storefrontHeader.menu')"
      >
        <div class="sf-mobile-menu-inner">
          <div class="sf-mobile-group">
            <p class="sf-mobile-label">{{ t('storefrontHeader.categories') }}</p>
            <RouterLink
              v-for="group in categoryGroups"
              :key="group.id"
              class="sf-mobile-category"
              :to="categoryPath(group)"
              @click="closeMobileMenu"
            >
              {{ categoryName(group) }}
            </RouterLink>
            <RouterLink class="sf-mobile-category" to="/products" @click="closeMobileMenu">
              {{ t('storefrontHeader.allProducts') }}
            </RouterLink>
          </div>

          <div class="sf-mobile-group">
            <p class="sf-mobile-label">{{ t('storefrontHeader.services') }}</p>
            <div class="sf-mobile-sub-links">
              <a
                v-for="link in serviceLinks"
                :key="link.key"
                :href="link.path"
                :target="link.target"
                :rel="link.target === '_blank' ? 'noopener noreferrer' : undefined"
                @click="handleMobileServiceLink($event, link)"
              >
                {{ link.label }}
              </a>
            </div>
          </div>

          <div class="sf-mobile-group">
            <p class="sf-mobile-label">{{ t('storefrontHeader.accountAndPreferences') }}</p>
            <div class="sf-mobile-sub-links">
              <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" @click="closeMobileMenu">
                {{ t('navbar.personalCenter') }}
              </RouterLink>
              <RouterLink v-else to="/auth/login" @click="closeMobileMenu">
                {{ t('navbar.login') }}
              </RouterLink>
              <RouterLink v-if="!userAuthStore.isAuthenticated" to="/guest/orders" @click="closeMobileMenu">
                {{ t('navbar.guestOrders') }}
              </RouterLink>
              <RouterLink to="/cart" @click="closeMobileMenu">{{ t('navbar.cart') }}</RouterLink>
              <button v-if="userAuthStore.isAuthenticated" type="button" class="sf-mobile-inline" @click="logout">
                {{ t('navbar.logout') }}
              </button>
              <button type="button" class="sf-mobile-inline" @click="toggleTheme">
                {{ theme === 'dark' ? t('storefrontHeader.lightAppearance') : t('storefrontHeader.darkAppearance') }}
              </button>
              <button
                v-for="language in languages"
                :key="language.code"
                type="button"
                class="sf-mobile-inline"
                :class="{ 'is-active': appStore.locale === language.code }"
                @click="changeLanguage(language.code); closeMobileMenu()"
              >
                {{ language.name }}
              </button>
            </div>
          </div>
        </div>
      </section>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ChevronRight,
  ClipboardList,
  LogIn,
  LogOut,
  Menu,
  Moon,
  Search,
  ShoppingBag,
  Sun,
  UserRound,
  X,
} from 'lucide-vue-next'
import { categoryAPI, productAPI } from '../../api'
import { useNavConfig } from '../../composables/useNavConfig'
import { useLocalized } from '../../composables/useProduct'
import { useAppStore } from '../../stores/app'
import { useCartStore } from '../../stores/cart'
import { useUserAuthStore } from '../../stores/userAuth'
import { buildCategoryGroups, createCategoryMap, normalizeCategoryParentId, type CategoryGroup, type PublicCategory } from '../../utils/category'
import { getImageUrl } from '../../utils/image'
import { useTheme } from '../../utils/theme'
import BrandMark from './BrandMark.vue'

interface HeaderLink {
  key: string
  label: string
  path: string
  target?: string
  external?: boolean
}

const props = withDefaults(defineProps<{
  topOffset?: number
}>(), {
  topOffset: 0,
})

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { secondaryNavItems } = useNavConfig()
const { formatPrice, getLocalizedText } = useLocalized()

const headerEl = ref<HTMLElement | null>(null)
const accountButton = ref<HTMLButtonElement | null>(null)
const mobileMenuButton = ref<HTMLButtonElement | null>(null)
const mobileSearchInput = ref<HTMLInputElement | null>(null)
const categoryMenuTrigger = ref<HTMLElement | null>(null)
const categories = ref<PublicCategory[]>([])
const desktopMenuOpen = ref(false)
const helpPanelOpen = ref(false)
const mobileMenuOpen = ref(false)
const accountOpen = ref(false)
const searchOpen = ref(false)
const searchQuery = ref('')
const isScrolled = ref(false)
const activeCategory = ref<CategoryGroup | null>(null)
const menuProducts = ref<any[]>([])
const menuProductsLoading = ref(false)
const productCache = new Map<number, any[]>()
const previousBodyOverflow = ref('')
let scrollFrame = 0
let desktopMenuCloseTimer: number | null = null
const DESKTOP_MENU_CLOSE_DELAY = 150

const languages = [
  { code: 'zh-CN', name: '简体中文', shortName: '简' },
  { code: 'zh-TW', name: '繁體中文', shortName: '繁' },
  { code: 'en-US', name: 'English', shortName: 'EN' },
]

const categoryGroups = computed(() => buildCategoryGroups(categories.value))
const categoryMap = computed(() => createCategoryMap(categories.value))
const navGroups = computed(() => categoryGroups.value.slice(0, 5))
const hasMoreCategories = computed(() => categoryGroups.value.length > navGroups.value.length)
const categoryLinks = computed(() => {
  const group = activeCategory.value
  if (!group) return []
  return group.children.length ? group.children : [group]
})
const cartCount = computed(() => cartStore.totalItems)
const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || 'Dujiao-Next')
const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})
const contact = computed(() => appStore.config?.contact as { telegram?: string; whatsapp?: string } | undefined)
const isHelpRoute = computed(() => ['/notice', '/blog', '/about'].some((path) => route.path.startsWith(path)))

const serviceLinks = computed<HeaderLink[]>(() => {
  const links = secondaryNavItems.value.map((item) => ({
    key: item.key,
    label: item.label,
    path: item.path,
    target: item.target,
    external: item.type === 'link',
  }))
  const telegram = String(contact.value?.telegram || '').trim()
  const whatsapp = String(contact.value?.whatsapp || '').trim()
  if (telegram) links.push({ key: 'telegram', label: 'Telegram', path: telegram, target: '_blank', external: true })
  if (whatsapp) links.push({ key: 'whatsapp', label: 'WhatsApp', path: whatsapp, target: '_blank', external: true })
  return links
})

const categoryName = (category: PublicCategory) => getLocalizedText(category.name) || t('products.allCategories')

const categoryPath = (category: PublicCategory) => {
  return category.slug ? `/categories/${category.slug}` : '/products'
}

const productName = (product: any) => getLocalizedText(product.title || product.name)

const productPrice = (product: any) => {
  const amount = product.promotion_price_amount ?? product.price_amount
  return formatPrice(amount)
}

const isCategoryActive = (group: CategoryGroup) => {
  if (activeCategory.value?.id === group.id && desktopMenuOpen.value) return true
  return route.name === 'category-products' && route.params.slug === group.slug
}

const isHomeActive = computed(() => route.path === '/' && !desktopMenuOpen.value)

const isProductInGroup = (product: any, group: CategoryGroup) => {
  const categoryId = Number(product.category?.id || product.category_id || 0)
  if (!categoryId) return false
  if (categoryId === group.id) return true
  const category = categoryMap.value.get(categoryId)
  return Boolean(category && normalizeCategoryParentId(category.parent_id) === group.id)
}

const loadMenuProducts = async (group: CategoryGroup) => {
  const cached = productCache.get(group.id)
  if (cached) {
    menuProducts.value = cached
    menuProductsLoading.value = false
    return
  }

  menuProductsLoading.value = true
  menuProducts.value = []
  try {
    const response = await productAPI.list({ page: 1, page_size: 50 })
    const products = Array.isArray(response.data?.data) ? response.data.data : []
    const matched = products.filter((product: any) => isProductInGroup(product, group)).slice(0, 4)
    productCache.set(group.id, matched)
    if (activeCategory.value?.id === group.id) {
      menuProducts.value = matched
    }
  } catch (error) {
    console.error('Failed to load storefront menu products:', error)
  } finally {
    if (activeCategory.value?.id === group.id) {
      menuProductsLoading.value = false
    }
  }
}

const supportsHoverMenu = () => (
  typeof window !== 'undefined'
  && window.innerWidth > 833
  && window.matchMedia('(hover: hover) and (pointer: fine)').matches
)

const cancelDesktopMenuClose = () => {
  if (desktopMenuCloseTimer === null) return
  window.clearTimeout(desktopMenuCloseTimer)
  desktopMenuCloseTimer = null
}

const scheduleDesktopMenuClose = () => {
  if (!supportsHoverMenu() || !desktopMenuOpen.value) return
  cancelDesktopMenuClose()
  desktopMenuCloseTimer = window.setTimeout(() => {
    desktopMenuCloseTimer = null
    closeDesktopMenu(false)
  }, DESKTOP_MENU_CLOSE_DELAY)
}

const openCategory = (event: MouseEvent, group: CategoryGroup) => {
  cancelDesktopMenuClose()
  categoryMenuTrigger.value = event.currentTarget as HTMLElement
  if (desktopMenuOpen.value && activeCategory.value?.id === group.id) {
    closeDesktopMenu(false)
    return
  }
  helpPanelOpen.value = false
  activeCategory.value = group
  desktopMenuOpen.value = true
  accountOpen.value = false
  void loadMenuProducts(group)
}

const openHelp = (event: MouseEvent) => {
  cancelDesktopMenuClose()
  categoryMenuTrigger.value = event.currentTarget as HTMLElement
  if (desktopMenuOpen.value && helpPanelOpen.value) {
    closeDesktopMenu(false)
    return
  }
  activeCategory.value = null
  helpPanelOpen.value = true
  desktopMenuOpen.value = true
  accountOpen.value = false
}

const openCategoryOnHover = (event: MouseEvent, group: CategoryGroup) => {
  if (!supportsHoverMenu()) return
  cancelDesktopMenuClose()
  categoryMenuTrigger.value = event.currentTarget as HTMLElement
  if (desktopMenuOpen.value && activeCategory.value?.id === group.id && !helpPanelOpen.value) return
  helpPanelOpen.value = false
  activeCategory.value = group
  desktopMenuOpen.value = true
  accountOpen.value = false
  void loadMenuProducts(group)
}

const openHelpOnHover = (event: MouseEvent) => {
  if (!supportsHoverMenu()) return
  cancelDesktopMenuClose()
  categoryMenuTrigger.value = event.currentTarget as HTMLElement
  if (desktopMenuOpen.value && helpPanelOpen.value) return
  activeCategory.value = null
  helpPanelOpen.value = true
  desktopMenuOpen.value = true
  accountOpen.value = false
}

const closeDesktopMenu = (returnFocus: boolean) => {
  cancelDesktopMenuClose()
  desktopMenuOpen.value = false
  helpPanelOpen.value = false
  if (returnFocus) {
    void nextTick(() => categoryMenuTrigger.value?.focus())
  }
}

const hideMobileBottomNav = () => {
  document.body.classList.add('storefront-mobile-menu-open')
  previousBodyOverflow.value = document.body.style.overflow
  document.body.style.overflow = 'hidden'
}

const restoreMobileBottomNav = () => {
  document.body.classList.remove('storefront-mobile-menu-open')
  document.body.style.overflow = previousBodyOverflow.value
}

const openMobileMenu = () => {
  desktopMenuOpen.value = false
  accountOpen.value = false
  mobileMenuOpen.value = true
  hideMobileBottomNav()
}

const closeMobileMenu = () => {
  mobileMenuOpen.value = false
  restoreMobileBottomNav()
}

const toggleMobileMenu = () => {
  if (mobileMenuOpen.value) {
    closeMobileMenu()
  } else {
    openMobileMenu()
  }
}

const toggleAccount = () => {
  accountOpen.value = !accountOpen.value
  desktopMenuOpen.value = false
}

const openSearch = async () => {
  accountOpen.value = false
  desktopMenuOpen.value = false
  helpPanelOpen.value = false
  if (mobileMenuOpen.value) {
    closeMobileMenu()
  }
  searchOpen.value = true
  await nextTick()
  mobileSearchInput.value?.focus()
}

const submitSearch = () => {
  const keyword = searchQuery.value.trim()
  searchOpen.value = false
  closeAll()
  void router.push({
    name: 'products',
    query: keyword ? { search: keyword } : {},
  })
}

const closeAll = () => {
  accountOpen.value = false
  desktopMenuOpen.value = false
  helpPanelOpen.value = false
  searchOpen.value = false
  if (mobileMenuOpen.value) {
    closeMobileMenu()
  }
}

const handleHomeClick = (event: MouseEvent) => {
  closeAll()
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return
  if (route.path !== '/') return
  event.preventDefault()
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  window.scrollTo({ top: 0, behavior: reduceMotion ? 'auto' : 'smooth' })
}

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
}

const logout = () => {
  userAuthStore.logout()
  closeAll()
}

const handleServiceLink = (event: MouseEvent, link: HeaderLink) => {
  if (link.external || /^[a-z][a-z0-9+.-]*:/i.test(link.path)) return
  event.preventDefault()
  closeDesktopMenu(false)
  void router.push(link.path)
}

const handleMobileServiceLink = (event: MouseEvent, link: HeaderLink) => {
  if (!link.external && !/^[a-z][a-z0-9+.-]*:/i.test(link.path)) {
    event.preventDefault()
    closeMobileMenu()
    void router.push(link.path)
    return
  }
  closeMobileMenu()
}

const onDocumentClick = (event: MouseEvent) => {
  if (searchOpen.value) {
    const target = event.target as Node
    if (!headerEl.value?.contains(target)) searchOpen.value = false
  }
  if (!accountOpen.value) return
  const target = event.target as Node
  if (headerEl.value?.contains(target)) return
  accountOpen.value = false
}

const onKeydown = (event: KeyboardEvent) => {
  if (event.key !== 'Escape') return
  if (searchOpen.value) {
    searchOpen.value = false
    return
  }
  if (accountOpen.value) {
    accountOpen.value = false
    accountButton.value?.focus()
    return
  }
  if (desktopMenuOpen.value) {
    closeDesktopMenu(true)
    return
  }
  if (mobileMenuOpen.value) {
    closeMobileMenu()
    void nextTick(() => mobileMenuButton.value?.focus())
  }
}

const onResize = () => {
  if (window.innerWidth > 833 && mobileMenuOpen.value) {
    closeMobileMenu()
  }
  if (window.innerWidth <= 833 && desktopMenuOpen.value) {
    closeDesktopMenu(false)
  }
}

const syncScrolledState = () => {
  isScrolled.value = window.scrollY > 6
  scrollFrame = 0
}

const onScroll = () => {
  if (scrollFrame) return
  scrollFrame = window.requestAnimationFrame(syncScrolledState)
}

watch(() => route.fullPath, closeAll)

onMounted(async () => {
  document.addEventListener('click', onDocumentClick)
  document.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', onResize, { passive: true })
  window.addEventListener('scroll', onScroll, { passive: true })
  syncScrolledState()
  try {
    const response = await categoryAPI.list()
    categories.value = Array.isArray(response.data?.data) ? response.data.data : []
  } catch (error) {
    console.error('Failed to load storefront categories:', error)
  }
})

onUnmounted(() => {
  cancelDesktopMenuClose()
  document.removeEventListener('click', onDocumentClick)
  document.removeEventListener('keydown', onKeydown)
  window.removeEventListener('resize', onResize)
  window.removeEventListener('scroll', onScroll)
  if (scrollFrame) window.cancelAnimationFrame(scrollFrame)
  restoreMobileBottomNav()
})
</script>

<style scoped>
.storefront-header {
  --sf-header-height: 44px;
  --sf-content-width: 1180px;
  --sf-ink: var(--ui-text-primary);
  --sf-muted: var(--ui-text-secondary);
  position: fixed;
  left: 0;
  right: 0;
  z-index: 50;
  height: var(--sf-header-height);
  background: color-mix(in srgb, var(--ui-bg-elevated) 80%, transparent);
  box-shadow: inset 0 -1px 0 var(--ui-border);
  -webkit-backdrop-filter: saturate(1.8) blur(20px);
  backdrop-filter: saturate(1.8) blur(20px);
  transition: background-color 220ms ease, box-shadow 220ms ease;
}

.storefront-header.is-scrolled {
  background: color-mix(in srgb, var(--ui-bg-elevated) 93%, transparent);
  box-shadow:
    inset 0 -1px 0 var(--ui-border),
    0 18px 34px -30px rgba(0, 0, 0, 0.48);
}

.sf-nav {
  display: flex;
  align-items: center;
  gap: 22px;
  width: 100%;
  max-width: var(--sf-content-width);
  height: 100%;
  margin: 0 auto;
  padding: 0 22px;
}

.sf-brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  min-width: 126px;
  color: var(--sf-ink);
  text-decoration: none;
}

.sf-brand-image {
  width: auto;
  height: 22px;
  max-width: 138px;
  object-fit: contain;
}

.sf-brand-text {
  overflow: hidden;
  font-size: 15px;
  font-weight: 720;
  letter-spacing: -0.025em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sf-main {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  gap: 2px;
  min-width: 0;
}

.sf-search {
  position: relative;
  display: flex;
  flex: 0 0 232px;
  align-items: center;
  height: 32px;
  padding: 0 11px;
  border: 1px solid var(--ui-border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--ui-bg-elevated) 82%, var(--ui-bg-soft));
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.72), 0 1px 2px rgba(0, 0, 0, 0.025);
  transition: border-color 160ms ease, background 160ms ease, box-shadow 160ms ease;
}

.sf-search:focus-within {
  border-color: color-mix(in srgb, var(--sf-ink) 24%, transparent);
  background: var(--ui-bg-elevated);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--sf-ink) 6%, transparent), 0 8px 20px -18px rgba(0, 0, 0, 0.4);
}

.sf-search-icon {
  width: 14px;
  height: 14px;
  flex: none;
  color: var(--ui-text-muted);
}

.sf-search-input {
  min-width: 0;
  flex: 1;
  height: 100%;
  padding: 0 8px;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ui-text-primary);
  font: inherit;
  font-size: 11.5px;
}

.sf-search-input::placeholder {
  color: var(--ui-text-muted);
}

.sf-search-input::-webkit-search-cancel-button {
  display: none;
}

.sf-search-clear {
  display: grid;
  width: 20px;
  height: 20px;
  flex: none;
  place-items: center;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: var(--ui-text-muted);
}

.sf-search-clear:hover {
  background: var(--ui-bg-muted);
  color: var(--ui-text-primary);
}

.sf-search-clear svg {
  width: 12px;
  height: 12px;
}

.sf-icon-button.sf-search-trigger {
  display: none;
}

.sf-mobile-search {
  position: absolute;
  top: 100%;
  right: 0;
  left: 0;
  display: none;
  align-items: center;
  height: 54px;
  padding: 8px 16px;
  border-top: 1px solid var(--ui-border);
  background: var(--ui-bg-elevated);
  box-shadow: 0 16px 30px -24px rgba(0, 0, 0, 0.4);
}

.sf-mobile-search .sf-search {
  flex: 1;
}

.sf-mobile-search .sf-search-icon {
  display: none;
}

.sf-mobile-search .sf-search-input {
  font-size: 13px;
}

.sf-mobile-search-submit {
  flex: none;
  height: 32px;
  margin-left: 8px;
  padding: 0 13px;
  border: 0;
  border-radius: 9px;
  background: var(--ui-text-primary);
  color: var(--ui-bg-elevated);
  font: inherit;
  font-size: 11px;
  font-weight: 700;
}

.sf-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  height: 30px;
  margin: 0 1px;
  padding: 0 11px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: color-mix(in srgb, var(--sf-ink) 78%, transparent);
  font: inherit;
  font-size: 12.5px;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
  text-decoration: none;
  transition: background-color 180ms ease, color 160ms ease, transform 180ms ease;
}

.sf-link:hover,
.sf-link.is-active {
  background: color-mix(in srgb, var(--sf-ink) 6%, transparent);
  color: var(--sf-ink);
  transform: translateY(-1px);
}

.sf-link::after {
  content: none;
}

.sf-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  min-width: 118px;
}

.sf-desktop-actions,
.sf-mobile-actions {
  display: flex;
  align-items: center;
  gap: 2px;
}

.sf-mobile-actions {
  display: none;
}

.sf-icon-button {
  position: relative;
  display: grid;
  width: 36px;
  height: 36px;
  place-items: center;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: color-mix(in srgb, var(--sf-ink) 78%, transparent);
  cursor: pointer;
  text-decoration: none;
  transition: background 160ms ease, box-shadow 160ms ease, color 160ms ease, transform 160ms ease;
}

.sf-icon-button:hover,
.sf-icon-button.is-open {
  background: color-mix(in srgb, var(--sf-ink) 6%, transparent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--sf-ink) 5%, transparent);
  color: var(--sf-ink);
  transform: translateY(-1px);
}

.sf-icon-button svg {
  width: 16px;
  height: 16px;
}

.sf-cart-count {
  position: absolute;
  top: 3px;
  right: 0;
  display: grid;
  min-width: 15px;
  height: 15px;
  place-items: center;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--ui-accent);
  color: var(--ui-text-on-accent);
  font-size: 9px;
  font-weight: 700;
  line-height: 1;
}

.sf-account-popover {
  position: absolute;
  top: calc(100% + 8px);
  right: 22px;
  z-index: 80;
  display: grid;
  width: 252px;
  gap: 2px;
  padding: 12px;
  border: 1px solid var(--ui-border);
  border-radius: 14px;
  background: var(--ui-bg-elevated);
  box-shadow: var(--ui-shadow-card);
}

.sf-popover-label {
  margin: 0;
  padding: 4px 10px 6px;
  color: var(--ui-text-muted);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.sf-popover-link {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  min-height: 38px;
  padding: 7px 10px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--ui-text-secondary);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.sf-popover-link:hover {
  background: var(--ui-bg-soft);
  color: var(--ui-text-primary);
}

.sf-popover-link svg {
  width: 16px;
  height: 16px;
  opacity: 0.72;
}

.sf-popover-danger {
  color: var(--ui-danger);
}

.sf-popover-divider {
  height: 1px;
  margin: 6px 4px;
  background: var(--ui-border);
}

.sf-language-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  padding: 2px 6px 6px;
}

.sf-language-button {
  min-height: 32px;
  border: 1px solid var(--ui-border);
  border-radius: 8px;
  background: transparent;
  color: var(--ui-text-secondary);
  font: inherit;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}

.sf-language-button.is-active {
  border-color: var(--ui-accent);
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
}

.sf-curtain {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 40;
  background: color-mix(in srgb, var(--ui-bg-muted) 42%, transparent);
  -webkit-backdrop-filter: blur(20px);
  backdrop-filter: blur(20px);
}

.sf-mega {
  position: fixed;
  right: 0;
  left: 0;
  z-index: 45;
  overflow: hidden;
  border-bottom: 1px solid var(--ui-border);
  background: color-mix(in srgb, var(--ui-bg-elevated) 94%, transparent);
  box-shadow: 0 22px 44px -38px rgba(0, 0, 0, 0.5);
  transform-origin: top center;
  -webkit-backdrop-filter: saturate(1.5) blur(24px);
  backdrop-filter: saturate(1.5) blur(24px);
}

.sf-mega-inner {
  display: grid;
  grid-template-columns: 1.4fr 1fr 1fr;
  gap: 72px;
  width: 100%;
  max-width: var(--sf-content-width);
  margin: 0 auto;
  padding: 40px 22px 62px;
}

.sf-mega-inner > * {
  animation: sf-menu-item-in 440ms cubic-bezier(0.22, 0.61, 0.36, 1) both;
}

.sf-mega-inner > *:nth-child(2) {
  animation-delay: 45ms;
}

.sf-mega-inner > *:nth-child(3) {
  animation-delay: 80ms;
}

.sf-mega-eyebrow,
.sf-mega-note,
.sf-mega-empty {
  margin: 0;
  color: var(--ui-text-muted);
  font-size: 12px;
  line-height: 1.5;
}

.sf-mega-eyebrow {
  margin-bottom: 15px;
}

.sf-mega-large-links {
  display: grid;
  gap: 6px;
}

.sf-mega-large-links > a {
  display: block;
  width: max-content;
  max-width: 100%;
  color: var(--ui-text-primary);
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.035em;
  line-height: 1.35;
  text-decoration: none;
}

.sf-mega-large-links > a:hover,
.sf-product-link:hover,
.sf-service-links a:hover,
.sf-inline-button:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.sf-mega-note {
  margin-top: 20px;
  font-size: 11px;
}

.sf-product-list {
  display: grid;
  gap: 10px;
}

.sf-product-link {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 14px;
  width: 100%;
  color: var(--ui-text-primary);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.35;
  text-decoration: none;
}

.sf-product-link > span:first-child {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sf-product-link > span:last-child {
  flex: none;
  color: var(--ui-text-muted);
  font-size: 11px;
  font-weight: 500;
}

.sf-product-skeleton {
  display: block;
  width: 78%;
  height: 12px;
  border-radius: 999px;
  background: var(--ui-bg-soft);
  animation: sf-pulse 1.2s ease-in-out infinite;
}

.sf-product-skeleton:nth-child(2) {
  width: 64%;
}

.sf-product-skeleton:nth-child(3) {
  width: 72%;
}

.sf-product-skeleton:nth-child(4) {
  width: 56%;
}

.sf-mega-empty {
  padding-top: 2px;
}

.sf-mega-more {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-top: 18px;
  color: var(--ui-accent);
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
}

.sf-mega-more svg {
  width: 13px;
  height: 13px;
}

.sf-service-links {
  display: grid;
  gap: 10px;
}

.sf-service-links a,
.sf-inline-button {
  width: max-content;
  max-width: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--ui-text-primary);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.3;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.sf-inline-language.is-active {
  color: var(--ui-accent);
}

.sf-mobile-menu {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 70;
  overflow-y: auto;
  overscroll-behavior: contain;
  background: var(--ui-bg-elevated);
}

.sf-mobile-menu-inner {
  min-height: 100%;
  padding: 18px 22px 40px;
}

.sf-mobile-group {
  padding: 12px 0 17px;
  border-bottom: 1px solid var(--ui-border);
}

.sf-mobile-group:last-child {
  border-bottom: 0;
}

.sf-mobile-label {
  margin: 0 0 8px;
  color: var(--ui-text-muted);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.05em;
}

.sf-mobile-category {
  display: flex;
  align-items: center;
  min-height: 48px;
  color: var(--ui-text-primary);
  font-size: 19px;
  font-weight: 550;
  letter-spacing: -0.025em;
  text-decoration: none;
}

.sf-mobile-sub-links {
  display: grid;
  gap: 2px;
}

.sf-mobile-sub-links a,
.sf-mobile-inline {
  display: flex;
  align-items: center;
  min-height: 42px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--ui-text-secondary);
  font: inherit;
  font-size: 14px;
  font-weight: 500;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.sf-mobile-inline.is-active {
  color: var(--ui-accent);
  font-weight: 700;
}

.sf-account-enter-active,
.sf-account-leave-active,
.sf-curtain-enter-active,
.sf-curtain-leave-active,
.sf-mega-enter-active,
.sf-mega-leave-active,
.sf-mobile-enter-active,
.sf-mobile-leave-active {
  transition: opacity 220ms ease, transform 260ms cubic-bezier(0.22, 0.61, 0.36, 1), visibility 260ms;
}

.sf-account-enter-from,
.sf-account-leave-to {
  opacity: 0;
  transform: translateY(-5px);
}

.sf-curtain-enter-from,
.sf-curtain-leave-to {
  opacity: 0;
}

.sf-mega-enter-from,
.sf-mega-leave-to,
.sf-mobile-enter-from,
.sf-mobile-leave-to {
  opacity: 0;
}

.sf-mega-enter-from,
.sf-mega-leave-to {
  transform: translateY(-10px) scale(0.992);
}

@keyframes sf-pulse {
  0%,
  100% {
    opacity: 0.48;
  }
  50% {
    opacity: 0.9;
  }
}

@keyframes sf-menu-item-in {
  from {
    opacity: 0;
    filter: blur(2px);
    transform: translateY(9px);
  }
  to {
    opacity: 1;
    filter: blur(0);
    transform: translateY(0);
  }
}

@media (max-width: 980px) {
  .sf-search {
    display: none;
  }

  .sf-icon-button.sf-search-trigger {
    display: grid;
  }

  .sf-mobile-search {
    display: flex;
  }
}

@media (max-width: 833px) {
  .storefront-header {
    --sf-header-height: 48px;
  }

  .sf-nav {
    gap: 8px;
    padding: 0 16px;
  }

  .sf-brand {
    flex: 1;
    min-width: 0;
  }

  .sf-brand-text {
    font-size: 15px;
  }

  .sf-main,
  .sf-desktop-actions {
    display: none;
  }

  .sf-actions {
    min-width: 0;
  }

  .sf-mobile-actions {
    display: flex;
  }

  .sf-account-popover {
    right: 14px;
  }

  .sf-mobile-search {
    height: 56px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .storefront-header *,
  .storefront-header *::before,
  .storefront-header *::after,
  .sf-mega,
  .sf-mega *,
  .sf-curtain,
  .sf-mobile-menu,
  .sf-mobile-menu * {
    animation-duration: 0.001ms !important;
    transition-duration: 0.001ms !important;
  }
}
</style>

<style>
.storefront-mobile-menu-open .mobile-bottom-nav {
  visibility: hidden;
}
</style>
