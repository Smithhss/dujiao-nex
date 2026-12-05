<template>
  <div class="products-page min-h-screen bg-[#f5f5f7] text-foreground dark:bg-background">
    <section class="bg-card pt-[52px] dark:bg-card">
      <div class="mx-auto w-full max-w-[1440px] px-5 pb-10 pt-10 sm:px-8 md:pb-12 md:pt-14 lg:px-10">
        <div class="flex flex-col justify-between gap-8 md:flex-row md:items-end">
          <div>
            <p class="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.16em] text-[#bf4800] dark:text-[#ffb27a]">
              <span class="h-px w-6 bg-current opacity-45"></span>
              {{ t('products.marketKicker') }}
            </p>
            <h1 class="mt-4 text-[40px] font-semibold leading-[1.02] tracking-[-0.055em] text-foreground md:text-[56px]">
              {{ pageTitle }}
            </h1>
            <p class="mt-4 max-w-[620px] text-[14px] leading-[1.65] text-muted-foreground md:text-[15px]">
              {{ t('products.marketSubtitle') }}
            </p>
          </div>

          <div class="relative w-full md:max-w-[380px]">
            <Search class="pointer-events-none absolute left-4 top-1/2 h-[17px] w-[17px] -translate-y-1/2 text-muted-foreground" />
            <input
              v-model="searchQuery"
              class="h-12 w-full rounded-full border-0 bg-[#f5f5f7] pl-11 pr-10 text-[13px] text-foreground outline-none transition placeholder:text-[#86868b] focus:bg-white focus:ring-4 focus:ring-black/[0.06] dark:bg-secondary/60 dark:focus:bg-secondary"
              :placeholder="t('products.searchBoxPlaceholder')"
              :aria-label="t('products.searchLabel')"
            />
            <button
              v-if="searchQuery"
              type="button"
              class="absolute right-3 top-1/2 grid h-7 w-7 -translate-y-1/2 place-items-center rounded-full text-muted-foreground transition hover:bg-secondary hover:text-foreground"
              :aria-label="t('blog.searchClear')"
              @click="clearFilters"
            >
              <X class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>
    </section>

    <section class="bg-card dark:bg-card">
      <div class="mx-auto w-full max-w-[1440px] px-5 sm:px-8 lg:px-10">
        <nav class="overflow-x-auto border-b border-black/[0.08] dark:border-white/10" :aria-label="t('products.categories')">
          <div class="flex min-w-max items-center gap-2">
            <button
              type="button"
              class="relative flex h-12 items-center gap-2 px-3 text-[13px] font-semibold transition-colors"
              :class="selectedCategory === null
                ? 'text-foreground'
                : 'text-[#6e6e73] hover:text-foreground dark:text-muted-foreground'"
              @click="selectCategory(null)"
            >
              <CategoryGlyph :label="t('products.allCategories')" size="xs" variant="plain" />
              {{ t('products.allCategories') }}
              <span v-if="selectedCategory === null" class="absolute inset-x-2 bottom-0 h-[2px] rounded-full bg-foreground"></span>
            </button>

            <div v-for="group in categoryGroups" :key="group.id" class="flex items-center gap-1">
              <button
                type="button"
                class="relative flex h-12 items-center gap-2 px-3 text-[13px] font-semibold transition-colors"
                :class="isGroupActive(group)
                  ? 'text-foreground'
                  : 'text-[#6e6e73] hover:text-foreground dark:text-muted-foreground'"
                @click="selectCategory(group.id)"
              >
                <CategoryGlyph :label="catName(group)" size="xs" variant="plain" />
                {{ catName(group) }}
                <span v-if="isGroupActive(group)" class="absolute inset-x-2 bottom-0 h-[2px] rounded-full bg-foreground"></span>
              </button>
              <button
                v-if="group.children.length"
                type="button"
                class="grid h-9 w-9 place-items-center rounded-full text-muted-foreground transition hover:bg-secondary hover:text-foreground"
                :aria-expanded="expandedParentIds.includes(group.id)"
                :aria-label="catName(group)"
                @click="toggleParentCategory(group.id)"
              >
                <ChevronDown class="h-4 w-4 transition-transform" :class="{ 'rotate-180': expandedParentIds.includes(group.id) }" />
              </button>
            </div>
          </div>

          <div v-if="expandedGroups.length" class="mt-3 flex flex-wrap gap-2">
            <template v-for="group in expandedGroups" :key="`children-${group.id}`">
              <button
                v-for="child in group.children"
                :key="child.id"
                type="button"
                class="h-8 rounded-full px-3.5 text-[12px] transition"
                :class="selectedCategory === child.id
                  ? 'bg-foreground font-semibold text-background'
                  : 'bg-[#f5f5f7] text-muted-foreground hover:text-foreground dark:bg-secondary/60'"
                @click="selectCategory(child.id)"
              >
                {{ catName(child) }}
              </button>
            </template>
          </div>
        </nav>
      </div>
    </section>

    <section class="mx-auto w-full max-w-[1440px] px-5 pb-20 pt-8 sm:px-8 lg:px-10">
      <div v-if="loading" class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            <div v-for="i in 8" :key="i" class="overflow-hidden rounded-[28px] bg-card shadow-[0_2px_12px_rgba(0,0,0,0.08)]">
          <div class="aspect-[1.06/1] animate-pulse bg-secondary"></div>
          <div class="space-y-3 px-6 pb-6 pt-5">
            <div class="h-4 w-4/5 animate-pulse rounded bg-secondary"></div>
            <div class="h-3 w-full animate-pulse rounded bg-secondary"></div>
            <div class="h-6 w-24 animate-pulse rounded bg-secondary"></div>
            <div class="h-10 w-full animate-pulse rounded-[9px] bg-secondary"></div>
          </div>
        </div>
      </div>

      <template v-else-if="products.length">
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          <ProductCard
            v-for="(product, idx) in products"
            :key="product.id"
            :product="product"
            :index="idx"
            :max-tags="2"
            :animation-step="30"
            @click="goToProduct"
            @quick-buy="openQuickBuy"
          />
        </div>

        <PaginationNav
          :current-page="currentPage"
          :total-pages="totalPages"
          :loading="loading"
          @change-page="changePage"
        />
      </template>

      <div v-else class="flex flex-col items-center gap-4 rounded-[28px] bg-card py-24 text-center text-muted-foreground shadow-[0_2px_12px_rgba(0,0,0,0.06)]">
        <component :is="searchQuery || selectedCategory ? SearchX : PackageOpen" class="h-11 w-11" :stroke-width="1.25" />
        <p class="text-[14px]">{{ (searchQuery || selectedCategory) ? t('products.emptyFiltered') : t('products.empty') }}</p>
        <button
          v-if="searchQuery || selectedCategory"
          type="button"
          class="rounded-full bg-[#1a1a1a] px-5 py-2 text-[13px] font-semibold text-white transition hover:bg-[#333] dark:bg-white dark:text-[#111]"
          @click="resetFilters"
        >
          {{ t('products.clearFilters') }}
        </button>
      </div>
    </section>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronDown, PackageOpen, Search, SearchX, X } from 'lucide-vue-next'
import { useProductList } from '../composables/useProductList'
import { usePageSeo } from '../composables/usePageSeo'
import { useLocalized } from '../composables/useProduct'
import type { PublicCategory } from '../utils/category'
import ProductCard from '../components/ProductCard.vue'
import ProductQuickBuy from '../components/ProductQuickBuy.vue'
import PaginationNav from '../components/PaginationNav.vue'
import CategoryGlyph from '../components/storefront/CategoryGlyph.vue'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const { getLocalizedText } = useLocalized()

const routeSearch = () => {
  const value = route.query.search
  return typeof value === 'string' ? value.trim() : ''
}

const {
  loading,
  products,
  selectedCategory,
  searchQuery,
  currentPage,
  totalPages,
  expandedParentIds,
  categoryGroups,
  categoryMap,
  selectCategory,
  toggleParentCategory,
  changePage,
  clearSearch,
  onSearch,
  initialize,
  cleanup,
} = useProductList({ pageSize: 15, homeRouteName: 'products' })

const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)

const catName = (cat: PublicCategory) => getLocalizedText(cat.name) || cat.slug || ''

const selectedCategoryName = computed(() => {
  if (!selectedCategory.value) return ''
  const category = categoryMap.value.get(selectedCategory.value)
  return category ? catName(category) : ''
})

const pageTitle = computed(() => {
  if (route.name === 'category-products' && selectedCategoryName.value) {
    return selectedCategoryName.value
  }
  return t('products.marketTitle')
})

const expandedGroups = computed(() => categoryGroups.value.filter((group) => expandedParentIds.value.includes(group.id)))

const isGroupActive = (group: PublicCategory & { children: PublicCategory[] }) => {
  if (selectedCategory.value === group.id) return true
  return group.children.some((child) => child.id === selectedCategory.value)
}

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

const goToProduct = (slug: string) => {
  router.push(`/products/${slug}`)
}

const clearFilters = () => {
  clearSearch()
  if (route.query.search) {
    void router.replace({ name: route.name === 'category-products' ? 'category-products' : 'products', params: route.params, query: {} })
  }
}

const resetFilters = () => {
  clearFilters()
  selectCategory(null)
}

watch(
  () => route.query.search,
  (value) => {
    const next = typeof value === 'string' ? value.trim() : ''
    if (next === searchQuery.value) return
    searchQuery.value = next
    onSearch()
  },
)

usePageSeo({
  canonicalPath: () => route.path,
  title: () => pageTitle.value,
})

onMounted(async () => {
  searchQuery.value = routeSearch()
  await initialize()
})
onUnmounted(() => cleanup())
</script>
