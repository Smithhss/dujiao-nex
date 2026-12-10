<template>
  <div class="products-page min-h-screen bg-[#f5f5f7] text-foreground dark:bg-background">
    <section class="bg-card pt-[52px] dark:bg-card">
      <div class="mx-auto w-full max-w-[1440px] px-5 pb-6 pt-7 sm:px-8 sm:pb-8 sm:pt-9 md:pb-9 md:pt-11 lg:px-10">
        <div class="flex flex-col justify-between gap-5 sm:gap-6 md:flex-row md:items-end">
          <div>
            <p class="flex items-center gap-2 text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
              <span class="h-px w-6 bg-current opacity-50"></span>
              {{ t('products.marketKicker') }}
            </p>
            <h1 class="mt-2.5 text-[32px] font-semibold leading-[1.02] tracking-[-0.055em] text-foreground sm:mt-3 sm:text-[36px] md:text-[48px]">
              {{ pageTitle }}
            </h1>
            <p class="mt-2.5 max-w-[580px] text-[12.5px] leading-[1.65] text-muted-foreground sm:mt-3 sm:text-[13px] md:text-[14px]">
              {{ t('products.marketSubtitle') }}
            </p>
          </div>

          <div class="relative w-full md:max-w-[340px]">
            <Search class="pointer-events-none absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <input
              v-model="searchQuery"
              class="h-11 w-full rounded-full border border-black/[0.06] bg-[#f5f5f7] pl-10 pr-10 text-[13px] text-foreground outline-none transition placeholder:text-[#86868b] focus:border-black/[0.12] focus:bg-white focus:ring-4 focus:ring-black/[0.05] dark:border-white/10 dark:bg-secondary/60 dark:focus:bg-secondary"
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

    <section class="mx-auto w-full max-w-[1440px] px-5 pb-20 pt-7 sm:px-8 lg:px-10">
      <div class="grid gap-6 lg:grid-cols-[236px_minmax(0,1fr)] xl:gap-8">
        <aside class="hidden lg:block">
          <div class="sticky top-[68px] overflow-hidden rounded-[22px] border border-black/[0.055] bg-card/92 shadow-[0_24px_60px_-52px_rgba(0,0,0,0.42)] backdrop-blur-xl dark:border-white/10">
            <div class="border-b border-black/[0.055] px-4 py-4 dark:border-white/10">
              <p class="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                {{ t('products.marketKicker') }}
              </p>
              <p class="mt-1 text-[17px] font-semibold tracking-[-0.035em] text-foreground">
                {{ t('products.categories') }}
              </p>
            </div>

            <nav class="space-y-1 p-2" :aria-label="t('products.categories')">
              <button
                type="button"
                class="group flex min-h-[46px] w-full items-center gap-2.5 rounded-[13px] px-2.5 text-left text-[13px] font-semibold transition-all duration-300"
                :class="selectedCategory === null
                  ? 'bg-[#1d1d1f] text-white shadow-[0_12px_24px_-20px_rgba(0,0,0,0.8)]'
                  : 'text-foreground/72 hover:bg-black/[0.035] hover:text-foreground dark:hover:bg-white/[0.055]'"
                @click="selectCategory(null)"
              >
                <CategoryGlyph :label="t('products.allCategories')" size="xs" />
                <span class="min-w-0 flex-1 truncate">{{ t('products.allCategories') }}</span>
              </button>

              <div v-for="group in categoryGroups" :key="group.id">
                <button
                  type="button"
                  class="group flex min-h-[46px] w-full items-center gap-2.5 rounded-[13px] px-2.5 text-left text-[13px] font-semibold transition-all duration-300"
                  :class="selectedCategory === group.id
                    ? 'bg-[#1d1d1f] text-white shadow-[0_12px_24px_-20px_rgba(0,0,0,0.8)]'
                    : isGroupActive(group)
                      ? 'bg-black/[0.045] text-foreground dark:bg-white/[0.065]'
                      : 'text-foreground/72 hover:bg-black/[0.035] hover:text-foreground dark:hover:bg-white/[0.055]'"
                  @click="selectCategory(group.id)"
                >
                  <CategoryGlyph :label="catName(group)" size="xs" />
                  <span class="min-w-0 flex-1 truncate">{{ catName(group) }}</span>
                  <span
                    v-if="selectedCategory === group.id"
                    class="h-1.5 w-1.5 rounded-full bg-white/70"
                    aria-hidden="true"
                  ></span>
                </button>

                <div
                  v-if="group.children.length"
                  class="mt-1 space-y-0.5 border-l border-black/[0.07] pl-3 dark:border-white/10"
                >
                  <button
                    v-for="child in group.children"
                    :key="child.id"
                    type="button"
                    class="flex min-h-[38px] w-full items-center gap-2 rounded-[10px] px-2.5 text-left text-[12px] font-medium transition-colors"
                    :class="selectedCategory === child.id
                      ? 'bg-[#1d1d1f] text-white'
                      : 'text-muted-foreground hover:bg-black/[0.03] hover:text-foreground dark:hover:bg-white/[0.05]'"
                    @click="selectCategory(child.id)"
                  >
                    <span class="h-1.5 w-1.5 rounded-full bg-current opacity-45"></span>
                    <span class="truncate">{{ catName(child) }}</span>
                  </button>
                </div>
              </div>
            </nav>
          </div>
        </aside>

        <main class="min-w-0">
          <div class="mb-4 lg:hidden">
            <div class="mb-2 flex items-center justify-between gap-3 px-1">
              <p class="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                {{ t('products.categories') }}
              </p>
              <p class="truncate text-[12px] font-semibold text-foreground">
                {{ selectedCategoryName || t('products.allCategories') }}
              </p>
            </div>
            <div class="-mx-1 overflow-x-auto px-1 pb-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
              <div class="flex min-w-max gap-2">
                <button
                  type="button"
                  class="inline-flex h-10 items-center gap-2 rounded-full border px-3 text-[12px] font-semibold transition-all duration-300"
                  :class="selectedCategory === null
                    ? 'border-transparent bg-[#1d1d1f] text-white'
                    : 'border-black/[0.07] bg-card text-foreground/70 dark:border-white/10'"
                  @click="selectCategory(null)"
                >
                  <CategoryGlyph :label="t('products.allCategories')" size="xs" />
                  {{ t('products.allCategories') }}
                </button>
                <button
                  v-for="group in categoryGroups"
                  :key="`mobile-${group.id}`"
                  type="button"
                  class="inline-flex h-10 items-center gap-2 rounded-full border px-3 text-[12px] font-semibold transition-all duration-300"
                  :class="isGroupActive(group)
                    ? 'border-transparent bg-[#1d1d1f] text-white'
                    : 'border-black/[0.07] bg-card text-foreground/70 dark:border-white/10'"
                  @click="selectCategory(group.id)"
                >
                  <CategoryGlyph :label="catName(group)" size="xs" />
                  {{ catName(group) }}
                </button>
              </div>
            </div>
          </div>

          <div class="mb-4 flex items-center justify-between gap-3">
            <p class="text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
              {{ t('products.sortLabel') }}
            </p>
            <label class="relative block">
              <span class="sr-only">{{ t('products.sortLabel') }}</span>
              <ArrowUpDown class="pointer-events-none absolute left-3.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
              <select
                v-model="sortBy"
                class="h-9 appearance-none rounded-full border border-black/[0.07] bg-card pl-9 pr-9 text-[12px] font-semibold text-foreground outline-none transition hover:border-black/[0.12] focus:border-black/[0.16] focus:ring-4 focus:ring-black/[0.04] dark:border-white/10 dark:bg-card dark:focus:ring-white/[0.06]"
              >
                <option value="">{{ t('products.sortDefault') }}</option>
                <option value="price_asc">{{ t('products.sortPriceAsc') }}</option>
                <option value="price_desc">{{ t('products.sortPriceDesc') }}</option>
              </select>
              <ChevronDown class="pointer-events-none absolute right-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            </label>
          </div>

      <div v-if="loading" class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4 xl:gap-5">
        <div v-for="i in 8" :key="i" class="overflow-hidden rounded-[18px] bg-card ring-1 ring-black/[0.04] dark:ring-white/[0.06] sm:rounded-[24px]">
          <div class="aspect-[1.06/1] animate-pulse bg-secondary sm:aspect-[1.14/1]"></div>
          <div class="space-y-2.5 px-3.5 pb-4 pt-3 sm:space-y-3 sm:px-6 sm:pb-6 sm:pt-4">
            <div class="h-3 w-3/5 animate-pulse rounded bg-secondary"></div>
            <div class="h-4 w-full animate-pulse rounded bg-secondary"></div>
            <div class="h-3 w-2/3 animate-pulse rounded bg-secondary"></div>
            <div class="flex items-end justify-between pt-2">
              <div class="h-6 w-24 animate-pulse rounded bg-secondary"></div>
              <div class="h-9 w-20 animate-pulse rounded-full bg-secondary"></div>
            </div>
          </div>
        </div>
      </div>

      <template v-else-if="products.length">
        <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4 xl:gap-5">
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

      <div v-else class="flex flex-col items-center gap-4 rounded-[24px] bg-card py-20 text-center text-muted-foreground ring-1 ring-black/[0.04] dark:ring-white/[0.06]">
        <span class="grid h-14 w-14 place-items-center rounded-full bg-[#f5f5f7] dark:bg-white/[0.06]">
          <component :is="searchQuery || selectedCategory ? SearchX : PackageOpen" class="h-6 w-6" :stroke-width="1.4" />
        </span>
        <p class="text-[14px]">{{ (searchQuery || selectedCategory) ? t('products.emptyFiltered') : t('products.empty') }}</p>
        <button
          v-if="searchQuery || selectedCategory"
          type="button"
          class="h-9 rounded-full bg-[#1a1a1a] px-4 text-[12px] font-semibold text-white transition hover:bg-[#333] dark:bg-white dark:text-[#111]"
          @click="resetFilters"
        >
          {{ t('products.clearFilters') }}
        </button>
      </div>
        </main>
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
import { ArrowUpDown, ChevronDown, PackageOpen, Search, SearchX, X } from 'lucide-vue-next'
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
  sortBy,
  currentPage,
  totalPages,
  categoryGroups,
  categoryMap,
  selectCategory,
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
