<template>
  <div class="products-page min-h-screen bg-[#f7f9fb] text-foreground dark:bg-background">
    <section class="border-b border-black/[0.04] bg-card pt-[52px] dark:border-white/10">
      <div class="mx-auto w-full max-w-[1340px] px-4 pb-8 pt-8 md:pb-10 md:pt-12">
        <div class="flex flex-col justify-between gap-6 md:flex-row md:items-end">
          <div>
            <p class="flex items-center gap-2 text-[11px] font-bold uppercase tracking-[0.18em] text-[#df3328]">
              <span class="h-px w-5 bg-[#df3328]/45"></span>
              {{ t('products.marketKicker') }}
            </p>
            <h1 class="mt-3 text-[34px] font-bold leading-[1.05] tracking-[-0.045em] text-foreground md:text-[44px]">
              {{ pageTitle }}
            </h1>
            <p class="mt-3 max-w-[620px] text-[13px] leading-[1.65] text-muted-foreground md:text-[14px]">
              {{ t('products.marketSubtitle') }}
            </p>
          </div>

          <div class="relative w-full md:max-w-[360px]">
            <Search class="pointer-events-none absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <input
              v-model="searchQuery"
              class="h-11 w-full rounded-full border border-black/[0.06] bg-white pl-11 pr-10 text-[13px] text-foreground shadow-[0_10px_24px_-22px_rgba(0,0,0,0.4)] outline-none transition focus:border-[#1677c8]/40 focus:ring-4 focus:ring-[#1677c8]/10 dark:border-white/10 dark:bg-secondary/45 dark:focus:bg-secondary"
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
      <div class="mx-auto w-full max-w-[1340px] px-4">
        <nav class="overflow-x-auto py-4" :aria-label="t('products.categories')">
          <div class="flex min-w-max items-center gap-2">
            <button
              type="button"
              class="flex h-9 items-center gap-1.5 rounded-[10px] px-4 text-[13px] font-semibold transition"
              :class="selectedCategory === null
                ? 'bg-[#17181a] text-white shadow-[0_8px_16px_-12px_rgba(0,0,0,0.55)] dark:bg-white dark:text-[#111]'
                : 'bg-white text-[#555] ring-1 ring-black/[0.05] hover:bg-[#f7f8fa] hover:text-foreground dark:bg-secondary/50 dark:text-muted-foreground dark:ring-white/10 dark:hover:bg-secondary'"
              @click="selectCategory(null)"
            >
              <CategoryGlyph :label="t('products.allCategories')" size="xs" variant="plain" />
              {{ t('products.allCategories') }}
            </button>

            <div v-for="group in categoryGroups" :key="group.id" class="flex items-center gap-1">
              <button
                type="button"
                class="flex h-9 items-center gap-2 rounded-[10px] px-4 text-[13px] font-semibold transition"
                :class="isGroupActive(group)
                  ? 'bg-[#17181a] text-white shadow-[0_8px_16px_-12px_rgba(0,0,0,0.55)] dark:bg-white dark:text-[#111]'
                  : 'bg-white text-[#555] ring-1 ring-black/[0.05] hover:bg-[#f7f8fa] hover:text-foreground dark:bg-secondary/50 dark:text-muted-foreground dark:ring-white/10 dark:hover:bg-secondary'"
                @click="selectCategory(group.id)"
              >
                <CategoryGlyph :label="catName(group)" size="xs" variant="plain" />
                {{ catName(group) }}
              </button>
              <button
                v-if="group.children.length"
                type="button"
                class="grid h-9 w-9 place-items-center rounded-[10px] bg-white text-muted-foreground ring-1 ring-black/[0.05] transition hover:bg-[#f7f8fa] hover:text-foreground dark:bg-secondary/50 dark:ring-white/10 dark:hover:bg-secondary"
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
                class="h-8 rounded-full border px-3.5 text-[12px] transition"
                :class="selectedCategory === child.id
                  ? 'border-[#df3328] bg-[#fff0ed] font-semibold text-[#df3328] dark:border-[#ff8981]/40 dark:bg-[#46201d] dark:text-[#ff8981]'
                  : 'border-transparent bg-[#f7f9fb] text-muted-foreground hover:text-foreground dark:bg-secondary/50'"
                @click="selectCategory(child.id)"
              >
                {{ catName(child) }}
              </button>
            </template>
          </div>
        </nav>
      </div>
    </section>

    <section class="mx-auto w-full max-w-[1340px] px-4 pb-16 pt-8">
      <div v-if="loading" class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
            <div v-for="i in 10" :key="i" class="overflow-hidden rounded-[15px] border border-black/[0.05] bg-card">
          <div class="aspect-[4/3] animate-pulse bg-secondary"></div>
          <div class="space-y-3 p-4">
            <div class="h-4 w-4/5 animate-pulse rounded bg-secondary"></div>
            <div class="h-3 w-full animate-pulse rounded bg-secondary"></div>
            <div class="h-6 w-24 animate-pulse rounded bg-secondary"></div>
            <div class="h-10 w-full animate-pulse rounded-[9px] bg-secondary"></div>
          </div>
        </div>
      </div>

      <template v-else-if="products.length">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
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

      <div v-else class="flex flex-col items-center gap-4 rounded-[16px] border border-dashed border-border bg-card py-24 text-center text-muted-foreground">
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
