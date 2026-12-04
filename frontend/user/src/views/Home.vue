<template>
  <div class="home-page min-h-screen bg-background text-foreground">

    <!-- ==================== LIST MODE ==================== -->
    <template v-if="templateMode === 'list'">
      <section v-if="showHeroSection" class="relative z-10 border-b pt-[44px] pb-10">
        <div class="container mx-auto px-4">
          <div class="relative overflow-hidden rounded-2xl border bg-card"
            @touchstart="onBannerTouchStart"
            @touchend="onBannerTouchEnd">
            <Transition name="banner-fade" mode="out-in">
              <img v-if="!bannerLoading && heroImage" :src="heroImage" :key="heroImage" class="absolute inset-0 h-full w-full object-cover" />
            </Transition>
            <div class="absolute inset-0 bg-black/50"></div>
            <div v-if="bannerLoading" class="relative flex min-h-[200px] flex-col justify-between p-5 sm:min-h-[240px] sm:p-6 md:min-h-[320px] md:p-10">
              <div class="space-y-3">
                <div class="h-5 w-24 theme-skeleton rounded-full" style="background: rgba(255,255,255,0.35)"></div>
                <div class="h-8 max-w-3xl theme-skeleton rounded-xl md:h-10" style="background: rgba(255,255,255,0.35)"></div>
                <div class="h-4 max-w-2xl theme-skeleton rounded-lg" style="background: rgba(255,255,255,0.3)"></div>
              </div>
            </div>
            <div v-else class="relative flex min-h-[200px] flex-col justify-between p-5 sm:min-h-[240px] sm:p-6 md:min-h-[320px] md:p-10">
              <div v-if="bannerCount > 1" class="mb-3 flex items-center justify-end gap-2">
                <button type="button"
                  class="inline-flex h-8 w-8 items-center justify-center rounded-full border border-white/30 bg-black/20 text-white transition hover:bg-black/35 md:h-9 md:w-9"
                  @click="handlePrevHeroBanner" :aria-label="t('common.previousBanner')">
                  <ChevronLeft class="h-3.5 w-3.5" />
                </button>
                <button type="button"
                  class="inline-flex h-8 w-8 items-center justify-center rounded-full border border-white/30 bg-black/20 text-white transition hover:bg-black/35 md:h-9 md:w-9"
                  @click="handleNextHeroBanner" :aria-label="t('common.nextBanner')">
                  <ChevronRight class="h-3.5 w-3.5" />
                </button>
              </div>
              <div class="space-y-2 sm:space-y-3">
                <span :class="heroBadgeClass">
                  <span class="h-2 w-2 rounded-full bg-emerald-300"></span>
                  {{ heroBadge }}
                </span>
                <h1 class="max-w-4xl text-xl font-semibold tracking-[-0.02em] text-white sm:text-2xl md:text-3xl">
                  {{ heroTitle }}
                </h1>
                <p class="max-w-3xl text-xs leading-relaxed text-gray-100 sm:text-sm">
                  {{ heroSubtitle }}
                </p>
              </div>
              <div v-if="bannerCount > 1" class="mt-4 flex items-center gap-2">
                <button v-for="(_, bIdx) in banners" :key="`list-dot-${bIdx}`" type="button"
                  class="h-2 rounded-full transition-all"
                  :class="bIdx === currentBannerIndex ? 'w-6 bg-white' : 'w-2 bg-white/45 hover:bg-white/70'"
                  @click="selectHeroBanner(bIdx)"></button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="relative z-10 pb-6" :class="showHeroSection ? 'pt-6' : 'pt-[44px]'">
        <div class="container mx-auto px-4">
          <div class="flex flex-col lg:flex-row gap-6">
            <CategorySidebar
              :categories="listCategoryGroups"
              :selected-category="listSelectedCategory"
              :expanded-parent-ids="listExpandedParentIds"
              :show-drawer="listShowFilterDrawer"
              compact
              @select-category="listSelectCategory"
              @toggle-parent="listToggleParentCategory"
              @update:show-drawer="listShowFilterDrawer = $event"
            />

            <main class="flex-1 min-w-0">
              <div class="relative mb-4">
                <div class="absolute inset-y-0 left-3.5 flex items-center pointer-events-none">
                  <Search class="w-4 h-4 text-muted-foreground" />
                </div>
                <input
                  v-model="listSearchQuery"
                  type="text"
                  class="w-full h-10 pl-10 pr-10 rounded-xl border bg-card text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 text-foreground placeholder:text-muted-foreground transition-shadow"
                  :placeholder="t('products.searchBoxPlaceholder')"
                  @keydown.enter="listOnSearch"
                />
                <button
                  v-if="listSearchQuery"
                  type="button"
                  class="absolute inset-y-0 right-3 flex items-center text-muted-foreground hover:text-foreground transition-colors"
                  @click="listClearSearch"
                >
                  <X class="w-4 h-4" />
                </button>
              </div>

              <div v-if="listLoading" class="space-y-6">
                <div v-for="i in 3" :key="i">
                  <div class="flex items-center gap-2 mb-3 px-0.5">
                    <div class="h-5 w-5 rounded theme-skeleton"></div>
                    <div class="h-4 w-28 rounded theme-skeleton"></div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="j in 3" :key="j"
                      class="bg-card rounded-xl border flex items-center h-[72px]">
                      <div class="w-14 h-14 m-2 rounded-lg theme-skeleton flex-shrink-0"></div>
                      <div class="flex-1 px-3 py-2 space-y-2">
                        <div class="h-3.5 w-1/3 rounded theme-skeleton"></div>
                        <div class="h-3 w-1/4 rounded theme-skeleton"></div>
                      </div>
                      <div class="px-4 py-2">
                        <div class="h-4 w-14 rounded theme-skeleton"></div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <div v-else-if="listProductGroups.length > 0" class="space-y-6">
                <div v-for="group in listProductGroups" :key="group.categoryId ?? 'uncategorized'">
                  <div class="flex items-center gap-2 mb-3 px-0.5">
                    <span class="w-1 h-5 rounded-full bg-[#df3328] flex-shrink-0"></span>
                    <img v-if="group.categoryIcon" :src="getImageUrl(group.categoryIcon)"
                      :alt="group.categoryName" loading="lazy" class="h-5 w-5 rounded object-cover flex-shrink-0" />
                    <span class="text-sm font-semibold text-foreground truncate">{{ group.categoryName }}</span>
                    <span class="text-xs text-muted-foreground">({{ group.products.length }})</span>
                  </div>
                  <div class="space-y-2">
                    <ProductListItem
                      v-for="(product, idx) in group.products"
                      :key="product.id"
                      :product="product"
                      :index="idx"
                      :animation-step="20"
                      @click="goToProduct"
                      @quick-buy="openQuickBuy"
                    />
                  </div>
                </div>

                <PaginationNav
                  :current-page="listCurrentPage"
                  :total-pages="listTotalPages"
                  :loading="listLoading"
                  compact
                  @change-page="listChangePage"
                />
              </div>

              <EmptyState v-else variant="soft" icon="package" :title="t('products.empty')" />
            </main>
          </div>
        </div>
      </section>
    </template>

    <!-- ==================== CARD MODE ==================== -->
    <template v-else>
      <section v-if="showHeroSection || activeHeroProduct || bannerLoading" class="relative z-10 px-3 pb-8 pt-[52px] sm:px-4 md:pb-10">
        <div class="mx-auto w-full max-w-[1340px]">
          <div
            class="ab-hero relative overflow-hidden rounded-[18px]"
            @touchstart="onBannerTouchStart"
            @touchend="onBannerTouchEnd"
          >
            <div v-if="bannerLoading" class="relative flex min-h-[430px] flex-col justify-end p-6 md:min-h-[520px] md:p-14">
              <div class="max-w-[560px] space-y-4">
                <div class="h-6 w-28 rounded-full bg-white/20"></div>
                <div class="h-12 w-4/5 rounded-xl bg-white/20 md:h-16"></div>
                <div class="h-5 w-3/4 rounded-lg bg-white/15"></div>
                <div class="h-11 w-32 rounded-lg bg-white/20"></div>
              </div>
            </div>

            <template v-else-if="showHeroSection">
              <Transition name="banner-fade" mode="out-in">
                <img v-if="heroImage" :src="heroImage" :key="heroImage" class="absolute inset-0 h-full w-full object-cover" />
              </Transition>
              <div class="absolute inset-0 bg-[linear-gradient(90deg,rgba(4,7,14,0.92)_0%,rgba(4,7,14,0.76)_38%,rgba(4,7,14,0.22)_72%,rgba(4,7,14,0.35)_100%)]"></div>
              <div class="relative flex min-h-[430px] flex-col justify-between p-6 md:min-h-[520px] md:p-14">
                <div class="flex justify-end gap-2">
                  <button
                    v-if="bannerCount > 1"
                    type="button"
                    class="grid h-9 w-9 place-items-center rounded-full border border-white/25 bg-black/20 text-white transition hover:bg-black/45"
                    @click="handlePrevHeroBanner"
                    :aria-label="t('common.previousBanner')"
                  >
                    <ChevronLeft class="h-4 w-4" />
                  </button>
                  <button
                    v-if="bannerCount > 1"
                    type="button"
                    class="grid h-9 w-9 place-items-center rounded-full border border-white/25 bg-black/20 text-white transition hover:bg-black/45"
                    @click="handleNextHeroBanner"
                    :aria-label="t('common.nextBanner')"
                  >
                    <ChevronRight class="h-4 w-4" />
                  </button>
                </div>

                <div class="max-w-[650px] pb-3 md:pb-6">
                  <span class="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-3 py-1 text-[11px] font-semibold uppercase tracking-[0.14em] text-white backdrop-blur-sm">
                    <span class="h-1.5 w-1.5 rounded-full bg-[#54e2a4]"></span>
                    {{ heroBadge }}
                  </span>
                  <h1 class="mt-5 text-[36px] font-bold leading-[1.06] tracking-[-0.045em] text-white md:text-[58px]">
                    {{ heroTitle }}
                  </h1>
                  <p class="mt-4 max-w-[560px] text-[14px] leading-[1.65] text-white/72 md:text-[17px]">
                    {{ heroSubtitle }}
                  </p>
                  <div class="mt-7 flex flex-wrap gap-3">
                    <button
                      type="button"
                      class="inline-flex h-11 items-center gap-2 rounded-full bg-[#54e2a4] px-6 text-[14px] font-bold text-[#0e2b20] transition hover:bg-[#6cf0b8]"
                      @click="goToHeroLink"
                    >
                      {{ heroPrimaryButtonText }}
                      <ArrowRight class="h-4 w-4" />
                    </button>
                    <RouterLink
                      v-if="!hasHeroLink"
                      to="/products"
                      class="inline-flex h-11 items-center rounded-full border border-white/25 px-6 text-[14px] font-semibold text-white transition hover:bg-white/10"
                    >
                      {{ t('home.featured.viewAll') }}
                    </RouterLink>
                  </div>
                </div>

                <div v-if="bannerCount > 1" class="flex items-center gap-2">
                  <button
                    v-for="(_, index) in banners"
                    :key="`hero-dot-${index}`"
                    type="button"
                    class="h-2 rounded-full transition-all"
                    :class="index === currentBannerIndex ? 'w-7 bg-white' : 'w-2 bg-white/40 hover:bg-white/70'"
                    @click="selectHeroBanner(index)"
                    :aria-label="t('common.switchBanner', { n: index + 1 })"
                  ></button>
                </div>
              </div>
            </template>

            <template v-else-if="activeHeroProduct">
              <div class="ab-hero-glow"></div>
              <div
                class="relative min-h-[400px] md:min-h-[520px]"
                @touchstart.stop="onHeroProductTouchStart"
                @touchend.stop="onHeroProductTouchEnd"
                @mouseenter="stopHeroProductAutoPlay"
                @mouseleave="startHeroProductAutoPlay"
              >
                <Transition name="hero-product-fade" mode="out-in">
                  <div
                    :key="activeHeroProduct.id"
                    class="grid min-h-[404px] items-center gap-4 p-5 pb-14 sm:gap-6 sm:p-6 sm:pb-16 md:min-h-[520px] md:grid-cols-[1.05fr_0.95fr] md:p-14 md:pb-16"
                  >
                    <div class="max-w-[610px]">
                      <span class="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/[0.08] px-3 py-1 text-[11px] font-semibold uppercase tracking-[0.14em] text-white/85">
                        <span class="h-1.5 w-1.5 rounded-full bg-[#ff6b5f] shadow-[0_0_0_4px_rgba(255,107,95,0.12)]"></span>
                        {{ t('home.featured.title') }}
                      </span>
                      <h1 class="mt-4 line-clamp-2 text-[30px] font-bold leading-[1.08] tracking-[-0.045em] text-white sm:mt-5 sm:line-clamp-3 sm:text-[34px] md:text-[52px]">
                        {{ getLocalizedText(activeHeroProduct.title) }}
                      </h1>
                      <p class="mt-3 line-clamp-2 max-w-[560px] text-[13px] leading-[1.65] text-white/68 sm:mt-4 sm:line-clamp-3 sm:text-[14px] md:text-[17px]">
                        {{ getLocalizedText(activeHeroProduct.description) }}
                      </p>
                      <div class="mt-5 flex items-baseline gap-2 sm:mt-6">
                        <span class="text-[25px] font-bold text-white sm:text-[28px] md:text-[34px]">{{ formatPrice(activeHeroProduct.price_amount, siteCurrency) }}</span>
                        <span class="text-[12px] text-white/55">{{ t('products.price') }}</span>
                      </div>
                      <div class="mt-5 flex flex-wrap gap-2.5 sm:mt-7 sm:gap-3">
                        <RouterLink
                          :to="`/products/${activeHeroProduct.slug}`"
                          class="hero-primary-cta inline-flex h-11 items-center gap-2 rounded-full bg-white px-6 text-[14px] font-semibold text-[#151619] shadow-[0_12px_26px_-16px_rgba(255,255,255,0.55)] transition duration-300 hover:-translate-y-px hover:bg-white/90"
                          style="background: #ffffff !important; color: #151619 !important"
                        >
                          {{ t('products.viewDetails') }}
                          <ArrowRight class="h-4 w-4" />
                        </RouterLink>
                        <button
                          type="button"
                          class="inline-flex h-11 items-center rounded-full border border-white/25 px-6 text-[14px] font-semibold text-white transition hover:bg-white/10"
                          @click="openQuickBuy(activeHeroProduct)"
                        >
                          {{ t('products.quickBuy') }}
                        </button>
                      </div>
                    </div>
                    <RouterLink
                      :to="`/products/${activeHeroProduct.slug}`"
                      class="group/stage relative mx-auto flex h-[178px] w-full max-w-[430px] items-center justify-center sm:h-[230px] md:h-[390px]"
                    >
                      <span class="ab-stage-halo"></span>
                      <span class="ab-product-plate">
                        <img
                          v-if="activeHeroProductImage"
                          :src="activeHeroProductImage"
                          :alt="getLocalizedText(activeHeroProduct.title)"
                          class="h-full w-full object-contain p-5 transition duration-700 ease-out group-hover/stage:scale-[1.035] md:p-8"
                        />
                        <PackageOpen v-else class="h-24 w-24 text-[#2f3339]/25 md:h-28 md:w-28" :stroke-width="1" />
                      </span>
                    </RouterLink>
                  </div>
                </Transition>

                <div
                  v-if="featuredHeroProducts.length > 1"
                  class="absolute right-5 top-5 flex items-center gap-2 md:right-9 md:top-7"
                >
                  <span class="mr-1 hidden text-[10px] font-semibold tabular-nums tracking-[0.18em] text-white/38 sm:block">
                    {{ String(activeHeroProductIndex + 1).padStart(2, '0') }} / {{ String(featuredHeroProducts.length).padStart(2, '0') }}
                  </span>
                  <button
                    type="button"
                    class="grid h-9 w-9 place-items-center rounded-full border border-white/25 bg-black/20 text-white backdrop-blur-sm transition hover:bg-black/45"
                    @click="handlePrevHeroProduct"
                    :aria-label="t('common.previousBanner')"
                  >
                    <ChevronLeft class="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    class="grid h-9 w-9 place-items-center rounded-full border border-white/25 bg-black/20 text-white backdrop-blur-sm transition hover:bg-black/45"
                    @click="handleNextHeroProduct"
                    :aria-label="t('common.nextBanner')"
                  >
                    <ChevronRight class="h-4 w-4" />
                  </button>
                </div>

                <div
                  v-if="featuredHeroProducts.length > 1"
                  class="absolute bottom-5 left-6 flex items-center gap-2 md:bottom-6 md:left-14"
                >
                  <button
                    v-for="(product, index) in featuredHeroProducts"
                    :key="`hero-product-dot-${product.id}`"
                    type="button"
                    class="h-1.5 rounded-full transition-all duration-300"
                    :class="index === activeHeroProductIndex ? 'w-7 bg-white' : 'w-1.5 bg-white/35 hover:bg-white/65'"
                    @click="selectHeroProduct(index)"
                    :aria-label="t('common.switchBanner', { n: index + 1 })"
                  ></button>
                </div>
              </div>
            </template>
          </div>
        </div>
      </section>

      <section v-if="platformTiles.length > 0" class="relative z-10 bg-background pb-2 pt-5 md:pt-6">
        <div class="mx-auto grid w-full max-w-[820px] grid-cols-3 gap-2 px-4 sm:gap-3">
          <RouterLink
            v-for="tile in platformTiles"
            :key="tile.key"
            :to="tile.to"
            class="group flex min-w-0 flex-col items-center gap-2 rounded-[15px] border border-black/[0.05] bg-card px-2 py-3 text-center shadow-[0_12px_28px_-26px_rgba(0,0,0,0.4)] transition duration-300 hover:-translate-y-0.5 hover:border-black/[0.09] hover:shadow-[0_18px_32px_-24px_rgba(0,0,0,0.38)] dark:border-white/10 dark:hover:border-white/15 sm:flex-row sm:gap-3 sm:px-4 sm:py-3.5 sm:text-left"
          >
            <CategoryGlyph
              :label="tile.label"
              size="sm"
              class="transition duration-300 group-hover:scale-[1.04]"
            />
            <span class="min-w-0 flex-1">
              <span class="block truncate text-[11px] font-semibold text-foreground sm:text-[13px]">{{ tile.label }}</span>
              <span class="mt-0.5 hidden truncate text-[11px] text-muted-foreground dark:text-white/60 sm:block">
                {{ tile.count > 0 ? t('home.categories.count', { count: tile.count }) : t('home.categories.comingSoon') }}
              </span>
            </span>
            <ArrowUpRight class="hidden h-4 w-4 flex-none text-muted-foreground/45 transition duration-300 group-hover:-translate-y-0.5 group-hover:translate-x-0.5 group-hover:text-foreground sm:block" />
          </RouterLink>
        </div>
      </section>

      <section class="relative z-10 bg-[#f7f9fb] py-14 dark:bg-background md:py-20">
        <div class="mx-auto w-full max-w-[1340px] px-4">
          <div class="mb-7 flex items-end justify-between gap-4">
            <div>
              <h2 class="flex items-center gap-2.5 text-[28px] font-bold tracking-[-0.04em] text-foreground md:text-[36px]">
                <span class="grid h-8 w-8 place-items-center rounded-[9px] bg-[#fff0ed] text-[#df3328] ring-1 ring-[#df3328]/10 dark:bg-[#46201d] dark:text-[#ff8981]">
                  <Flame class="h-[18px] w-[18px]" :stroke-width="1.9" />
                </span>
                {{ t('home.trending.title') }}
              </h2>
              <p class="mt-2 text-[13px] text-muted-foreground md:text-[14px]">{{ t('home.trending.description') }}</p>
            </div>
            <RouterLink to="/products" class="group inline-flex flex-none items-center gap-1 text-[13px] font-semibold text-foreground/65 transition hover:text-[#df3328] dark:hover:text-[#ff8981]">
              {{ t('home.trending.viewAll') }}
              <ArrowRight class="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
            </RouterLink>
          </div>

          <div v-if="trendingProducts.length" class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
            <ProductCard
              v-for="(product, idx) in trendingProducts"
              :key="product.id"
              :product="product"
              :index="idx"
              :animation-step="35"
              @click="goToProduct"
              @quick-buy="openQuickBuy"
            />
          </div>
          <div v-else class="rounded-[14px] border border-dashed border-border bg-card py-16 text-center text-muted-foreground">
            <PackageOpen class="mx-auto mb-4 h-14 w-14 opacity-45" :stroke-width="1.2" />
            {{ t('home.featured.empty') }}
          </div>
        </div>
      </section>

      <section v-if="homeCategoryStats.length" class="relative z-10 bg-card py-14 md:py-20">
        <div class="mx-auto w-full max-w-[1340px] px-4">
          <div class="mb-7 flex flex-col justify-between gap-3 md:flex-row md:items-end">
            <div>
              <p class="text-[11px] font-bold uppercase tracking-[0.18em] text-[#df3328]">{{ t('home.categories.kicker') }}</p>
              <h2 class="mt-2 text-[28px] font-bold tracking-[-0.04em] text-foreground md:text-[36px]">{{ t('home.categories.title') }}</h2>
              <p class="mt-2 text-[13px] text-muted-foreground md:text-[14px]">{{ t('home.categories.description') }}</p>
            </div>
            <RouterLink to="/products" class="text-[13px] font-semibold text-foreground/65 transition hover:text-[#df3328] dark:hover:text-[#ff8981]">{{ t('home.categories.viewAll') }}</RouterLink>
          </div>

          <div class="grid gap-3 md:grid-cols-2">
            <RouterLink
              v-for="stat in homeCategoryStats"
              :key="stat.group.id"
              :to="`/categories/${stat.group.slug}`"
              class="group flex min-h-[138px] items-center gap-4 rounded-[16px] border border-black/[0.05] bg-[linear-gradient(135deg,#fbfcfd,#f4f6f8)] px-5 py-5 transition duration-300 hover:-translate-y-0.5 hover:border-black/[0.08] hover:bg-white hover:shadow-[0_22px_46px_-32px_rgba(0,0,0,0.5)] dark:border-white/10 dark:bg-[linear-gradient(135deg,#25272c,#1b1d21)] dark:hover:bg-[linear-gradient(135deg,#2b2d32,#202226)] md:px-7"
            >
              <CategoryGlyph :label="catName(stat.group)" size="lg" />
              <span class="min-w-0 flex-1">
                <span class="flex min-w-0 items-center gap-2">
                  <span class="truncate text-[18px] font-bold text-foreground md:text-[20px]">{{ catName(stat.group) }}</span>
                  <span class="flex-none rounded-full bg-white/80 px-2 py-0.5 text-[10px] font-semibold text-[#74797f] ring-1 ring-black/[0.04] dark:bg-white/5 dark:text-white/45 dark:ring-white/10">
                    {{ stat.count }}
                  </span>
                </span>
                <span class="mt-1 block text-[12px] text-muted-foreground">
                  {{ stat.count > 0 ? t('home.categories.count', { count: stat.count }) : t('home.categories.comingSoon') }}
                </span>
                <span v-if="stat.minPrice !== null" class="mt-3 block text-[13px] font-bold text-[#df3328] dark:text-[#ff8981]">
                  {{ t('home.categories.from', { price: formatPrice(stat.minPrice, siteCurrency) }) }}
                </span>
              </span>
              <span class="grid h-8 w-8 flex-none place-items-center rounded-full border border-black/[0.06] bg-white text-[#1a1a1a] transition duration-300 group-hover:border-[#1a1a1a] group-hover:bg-[#1a1a1a] group-hover:text-white dark:border-white/10 dark:bg-white/5 dark:text-white/70 dark:group-hover:bg-white dark:group-hover:text-[#111]">
                <ArrowUpRight class="h-4 w-4" />
              </span>
            </RouterLink>
          </div>
        </div>
      </section>

      <section class="relative z-10 border-y border-black/[0.05] bg-[#f7f9fb] py-14 dark:border-white/10 dark:bg-background md:py-20">
        <div class="mx-auto grid w-full max-w-[1180px] gap-10 px-5 lg:grid-cols-[1.05fr_0.95fr] lg:items-center lg:gap-16">
          <div>
            <p class="text-[11px] font-bold uppercase tracking-[0.18em] text-[#df3328]">{{ t('home.about.kicker') }}</p>
            <h2 class="mt-4 max-w-[620px] text-[30px] font-bold leading-[1.15] tracking-[-0.045em] text-foreground [text-wrap:balance] md:text-[42px]">
              {{ t('home.about.title') }}
            </h2>
            <p class="mt-5 max-w-[590px] text-[14px] leading-[1.75] text-muted-foreground md:text-[15px]">
              {{ t('home.about.description') }}
            </p>
            <RouterLink
              to="/about"
              class="mt-7 inline-flex h-10 items-center gap-2 rounded-full bg-[#1a1a1a] px-5 text-[13px] font-semibold text-white transition hover:bg-[#333] dark:bg-white dark:text-[#111] dark:hover:bg-white/85"
            >
              {{ t('home.about.learnMore') }}
              <ArrowRight class="h-4 w-4" />
            </RouterLink>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <article
              v-for="feature in aboutFeatures"
              :key="feature.title"
              class="rounded-[15px] border border-black/[0.05] bg-card p-5 shadow-[0_14px_30px_-26px_rgba(0,0,0,0.38)] transition duration-300 hover:-translate-y-0.5 hover:shadow-[0_18px_34px_-24px_rgba(0,0,0,0.42)] dark:border-white/10 md:p-6"
            >
              <span class="grid h-10 w-10 place-items-center rounded-[11px] ring-1" :class="feature.chipClass">
                <component :is="feature.icon" class="h-[18px] w-[18px]" :stroke-width="1.8" />
              </span>
              <h3 class="mt-4 text-[16px] font-bold text-foreground">{{ feature.title }}</h3>
              <p class="mt-2 text-[12px] leading-[1.65] text-muted-foreground">{{ feature.description }}</p>
            </article>
          </div>
        </div>
      </section>

      <template v-if="latestSectionVisible">
        <section class="relative z-10 bg-card py-14 md:py-20">
          <div class="mx-auto w-full max-w-[1340px] px-4">
            <div class="mb-7 flex flex-col justify-between gap-4 md:flex-row md:items-end">
              <div>
                <h2 class="text-[28px] font-bold tracking-[-0.04em] text-foreground md:text-[36px]">{{ t('home.latest.title') }}</h2>
                <p class="mt-2 text-[13px] text-muted-foreground md:text-[14px]">{{ t('home.latest.description') }}</p>
              </div>
              <div class="flex items-center gap-5 text-[13px] font-semibold">
                <RouterLink v-if="blogEnabled" to="/blog" class="text-foreground/65 transition hover:text-[#df3328] dark:hover:text-[#ff8981]">{{ t('nav.blog') }}</RouterLink>
                <RouterLink v-if="noticeEnabled" to="/notice" class="text-foreground/65 transition hover:text-[#df3328] dark:hover:text-[#ff8981]">{{ t('nav.notice') }}</RouterLink>
              </div>
            </div>

            <div v-if="posts.length > 0" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
              <article
                v-for="post in posts"
                :key="post.id"
                class="group flex cursor-pointer flex-col overflow-hidden rounded-[14px] border border-black/[0.05] bg-[#f7f9fb] transition hover:-translate-y-1 hover:bg-white hover:shadow-[0_18px_40px_-30px_rgba(0,0,0,0.4)] dark:border-white/10 dark:bg-secondary/40 dark:hover:bg-secondary"
                @click="goToPost(post.slug)"
              >
                <img
                  v-if="post.thumbnail"
                  :src="getImageUrl(post.thumbnail)"
                  :alt="getLocalizedText(post.title)"
                  loading="lazy"
                  class="aspect-[16/9] w-full object-cover"
                />
                <div v-else class="aspect-[16/9] w-full bg-[linear-gradient(135deg,#111827,#273852)]"></div>
                <div class="flex flex-1 flex-col p-4">
                  <time class="text-[11px] text-muted-foreground">{{ formatDate(post.published_at) }}</time>
                  <h3 class="mt-2 line-clamp-2 text-[15px] font-semibold leading-[1.45] text-foreground">{{ getLocalizedText(post.title) }}</h3>
                  <span class="mt-auto inline-flex items-center gap-1 pt-4 text-[12px] font-semibold text-[#df3328] dark:text-[#ff8981]">
                    {{ t('blog.readMore') }}
                    <ArrowRight class="h-3.5 w-3.5" />
                  </span>
                </div>
              </article>
            </div>

            <div v-else class="grid gap-4 md:grid-cols-2">
              <RouterLink
                v-if="blogEnabled"
                to="/blog"
                class="flex min-h-[230px] flex-col justify-between rounded-[14px] border border-black/[0.05] bg-[#f7f9fb] p-7 transition hover:-translate-y-1 dark:border-white/10 dark:bg-secondary/40"
              >
                <div>
                  <p class="text-[11px] font-bold uppercase tracking-[0.16em] text-[#df3328] dark:text-[#ff8981]">Blog</p>
                  <h3 class="mt-3 text-[26px] font-bold tracking-[-0.04em] text-foreground">{{ t('nav.blog') }}</h3>
                  <p class="mt-3 text-[13px] leading-[1.65] text-muted-foreground">{{ t('blog.subtitle') }}</p>
                </div>
                <span class="inline-flex items-center gap-1 text-[13px] font-semibold text-[#df3328] dark:text-[#ff8981]">{{ t('common.learnMore') }} <ArrowRight class="h-4 w-4" /></span>
              </RouterLink>
              <RouterLink
                v-if="noticeEnabled"
                to="/notice"
                class="flex min-h-[230px] flex-col justify-between rounded-[14px] bg-[#111216] p-7 text-white ring-1 ring-transparent transition hover:-translate-y-1 dark:bg-[linear-gradient(145deg,#1d1113,#101013)] dark:ring-[#ff8981]/15"
              >
                <div>
                  <p class="text-[11px] font-bold uppercase tracking-[0.16em] text-[#ff8981]">Notice</p>
                  <h3 class="mt-3 text-[26px] font-bold tracking-[-0.04em]">{{ t('nav.notice') }}</h3>
                  <p class="mt-3 text-[13px] leading-[1.65] text-white/60">{{ t('notice.subtitle') }}</p>
                </div>
                <span class="inline-flex items-center gap-1 text-[13px] font-semibold text-[#ff8981]">{{ t('common.learnMore') }} <ArrowRight class="h-4 w-4" /></span>
              </RouterLink>
            </div>
          </div>
        </section>
      </template>
    </template>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />

    <AnnouncementModal
      v-if="activeAnnouncement"
      :announcement="activeAnnouncement"
      :visible="announcementVisible"
      @update:visible="announcementVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ArrowUpRight,
  ArrowRight,
  BadgeCheck,
  ChevronLeft,
  ChevronRight,
  Flame,
  Headphones,
  PackageOpen,
  Search,
  ShieldCheck,
  X,
  Zap,
} from 'lucide-vue-next'
import { categoryAPI, postAPI, productAPI } from '../api'
import { getFirstImageUrl, getImageUrl } from '../utils/image'
import { useLocalized } from '../composables/useProduct'
import { useBannerCarousel } from '../composables/useBannerCarousel'
import { useProductList } from '../composables/useProductList'
import { useProductListGroups } from '../composables/useProductListGroups'
import { usePageSeo } from '../composables/usePageSeo'
import { useAppStore } from '../stores/app'
import ProductCard from '../components/ProductCard.vue'
import ProductListItem from '../components/ProductListItem.vue'
import ProductQuickBuy from '../components/ProductQuickBuy.vue'
import CategorySidebar from '../components/CategorySidebar.vue'
import PaginationNav from '../components/PaginationNav.vue'
import EmptyState from '../components/EmptyState.vue'
import AnnouncementModal from '../components/AnnouncementModal.vue'
import CategoryGlyph from '../components/storefront/CategoryGlyph.vue'
import { useAnnouncement, type HomeAnnouncement } from '../composables/useAnnouncement'
import { buildCategoryGroups, createCategoryMap, normalizeCategoryParentId, type PublicCategory } from '../utils/category'

const router = useRouter()
const { t } = useI18n()
const { getLocalizedText, formatPrice, siteCurrency } = useLocalized()
const appStore = useAppStore()

const heroBadgeClass = 'inline-flex items-center gap-2 rounded-md border border-white/25 bg-black/55 px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wider text-white backdrop-blur-sm'

const templateMode = computed(() => appStore.config?.template_mode || 'card')
const navBuiltin = computed(() => (appStore.config?.nav_config as { builtin?: Record<string, boolean> } | undefined)?.builtin)
const blogEnabled = computed(() => navBuiltin.value?.blog !== false)
const noticeEnabled = computed(() => navBuiltin.value?.notice !== false)
const latestSectionVisible = computed(() => blogEnabled.value || noticeEnabled.value)

const products = ref<any[]>([])
const homeCategories = ref<PublicCategory[]>([])
const posts = ref<any[]>([])
const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)

const homeCategoryGroups = computed(() => buildCategoryGroups(homeCategories.value))
const homeCategoryMap = computed(() => createCategoryMap(homeCategories.value))
const featuredHeroProducts = computed(() => products.value.slice(0, 5))
const activeHeroProductIndex = ref(0)
const activeHeroProduct = computed(() => featuredHeroProducts.value[activeHeroProductIndex.value] ?? null)
const activeHeroProductImage = computed(() => {
  if (!activeHeroProduct.value) return ''
  return getFirstImageUrl(activeHeroProduct.value.images) || getImageUrl(activeHeroProduct.value.category?.icon)
})
const trendingProducts = computed(() => products.value.slice(0, 5))

const categoryMatches = (product: any, groupId: number) => {
  const categoryId = Number(product.category?.id || product.category_id || 0)
  if (!categoryId) return false
  if (categoryId === groupId) return true
  const category = homeCategoryMap.value.get(categoryId)
  return Boolean(category && normalizeCategoryParentId(category.parent_id) === groupId)
}

const homeCategoryStats = computed(() => homeCategoryGroups.value.map((group) => {
  const items = products.value.filter((product) => categoryMatches(product, group.id))
  const prices = items
    .map((product) => Number(product.promotion_price_amount ?? product.price_amount))
    .filter((price) => Number.isFinite(price) && price > 0)
  const fallbackImage = getImageUrl(group.icon)
  return {
    group,
    count: items.length,
    minPrice: prices.length ? Math.min(...prices) : null,
    image: fallbackImage || (items[0] ? getFirstImageUrl(items[0].images) : ''),
  }
}))

const platformTiles = computed(() => {
  const tiles = [
    {
      key: 'all',
      label: t('products.allCategories'),
      to: '/products',
      count: products.value.length,
    },
    ...homeCategoryStats.value.map((stat) => ({
      key: `category-${stat.group.id}`,
      label: catName(stat.group),
      to: `/categories/${stat.group.slug}`,
      count: stat.count,
    })),
  ]
  return tiles.slice(0, 8)
})

const aboutFeatures = computed(() => [
  {
    icon: Zap,
    chipClass: 'bg-[#fff0ed] text-[#df3328] ring-[#df3328]/10 dark:bg-[#46201d] dark:text-[#ff8981] dark:ring-[#ff8981]/15',
    title: t('home.about.features.auto.title'),
    description: t('home.about.features.auto.description'),
  },
  {
    icon: ShieldCheck,
    chipClass: 'bg-[#eef7ff] text-[#1677c8] ring-[#1677c8]/10 dark:bg-[#14324d] dark:text-[#7cc7ff] dark:ring-[#7cc7ff]/15',
    title: t('home.about.features.safe.title'),
    description: t('home.about.features.safe.description'),
  },
  {
    icon: Headphones,
    chipClass: 'bg-[#eefaf3] text-[#128a57] ring-[#128a57]/10 dark:bg-[#123b2a] dark:text-[#72dfa8] dark:ring-[#72dfa8]/15',
    title: t('home.about.features.support.title'),
    description: t('home.about.features.support.description'),
  },
  {
    icon: BadgeCheck,
    chipClass: 'bg-[#fffaf0] text-[#b77900] ring-[#b77900]/10 dark:bg-[#3a2d14] dark:text-[#f4c967] dark:ring-[#f4c967]/15',
    title: t('home.about.features.pricing.title'),
    description: t('home.about.features.pricing.description'),
  },
])

const catName = (category: PublicCategory) => getLocalizedText(category.name) || category.slug || ''

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

const {
  banners,
  bannerLoading,
  currentBannerIndex,
  bannerCount,
  showHeroSection,
  heroImage,
  heroBadge,
  heroTitle,
  heroSubtitle,
  hasHeroLink,
  heroPrimaryButtonText,
  loadBanners,
  handleNextHeroBanner,
  handlePrevHeroBanner,
  selectHeroBanner,
  goToHeroLink,
  onBannerTouchStart,
  onBannerTouchEnd,
  stopHeroAutoPlay,
} = useBannerCarousel()

let heroProductAutoPlayTimer: ReturnType<typeof setInterval> | null = null
let heroProductTouchStartX = 0

const prefersReducedMotion = () => (
  typeof window !== 'undefined'
  && typeof window.matchMedia === 'function'
  && window.matchMedia('(prefers-reduced-motion: reduce)').matches
)

const stopHeroProductAutoPlay = () => {
  if (heroProductAutoPlayTimer) {
    clearInterval(heroProductAutoPlayTimer)
    heroProductAutoPlayTimer = null
  }
}

const goToHeroProduct = (index: number) => {
  const total = featuredHeroProducts.value.length
  if (total === 0) return
  activeHeroProductIndex.value = ((index % total) + total) % total
}

const nextHeroProduct = () => goToHeroProduct(activeHeroProductIndex.value + 1)
const prevHeroProduct = () => goToHeroProduct(activeHeroProductIndex.value - 1)

const startHeroProductAutoPlay = () => {
  stopHeroProductAutoPlay()
  if (featuredHeroProducts.value.length <= 1 || prefersReducedMotion()) return
  heroProductAutoPlayTimer = setInterval(nextHeroProduct, 6000)
}

const handleNextHeroProduct = () => {
  nextHeroProduct()
  startHeroProductAutoPlay()
}

const handlePrevHeroProduct = () => {
  prevHeroProduct()
  startHeroProductAutoPlay()
}

const selectHeroProduct = (index: number) => {
  goToHeroProduct(index)
  startHeroProductAutoPlay()
}

const onHeroProductTouchStart = (event: TouchEvent) => {
  heroProductTouchStartX = event.touches[0]?.clientX ?? 0
}

const onHeroProductTouchEnd = (event: TouchEvent) => {
  const distance = heroProductTouchStartX - (event.changedTouches[0]?.clientX ?? 0)
  if (Math.abs(distance) <= 50) return
  if (distance > 0) {
    handleNextHeroProduct()
  } else {
    handlePrevHeroProduct()
  }
}

watch(featuredHeroProducts, (items) => {
  if (items.length === 0) {
    activeHeroProductIndex.value = 0
    stopHeroProductAutoPlay()
    return
  }
  if (activeHeroProductIndex.value >= items.length) {
    activeHeroProductIndex.value = 0
  }
  startHeroProductAutoPlay()
}, { immediate: true })

const {
  loading: listLoading,
  products: listProducts,
  selectedCategory: listSelectedCategory,
  searchQuery: listSearchQuery,
  currentPage: listCurrentPage,
  totalPages: listTotalPages,
  showFilterDrawer: listShowFilterDrawer,
  expandedParentIds: listExpandedParentIds,
  categoryGroups: listCategoryGroups,
  categoryMap: listCategoryMap,
  selectCategory: listSelectCategory,
  toggleParentCategory: listToggleParentCategory,
  changePage: listChangePage,
  clearSearch: listClearSearch,
  onSearch: listOnSearch,
  initialize: listInitialize,
  cleanup: listCleanup,
} = useProductList({ pageSize: 20, homeRouteName: 'home' })

const listProductGroups = useProductListGroups(listProducts, listCategoryMap)

const route = useRoute()
const seoCategoryName = computed(() => {
  if (!listSelectedCategory.value) return ''
  const cat = listCategoryMap.value.get(listSelectedCategory.value)
  return cat ? getLocalizedText(cat.name) : ''
})

usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') {
      return seoCategoryName.value || t('nav.products')
    }
    if (route.name === 'products') return t('nav.products')
    return undefined
  },
})

const formatDate = (dateString: string) => {
  if (!dateString) return ''
  return new Date(dateString).toLocaleDateString()
}

const goToProduct = (slug: string) => {
  router.push(`/products/${slug}`)
}

const goToPost = (slug: string) => {
  router.push(`/blog/${slug}`)
}

const loadFeaturedProducts = async () => {
  try {
    const response = await productAPI.list({ page: 1, page_size: 15 })
    products.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load products:', error)
  }
}

const loadHomeCategories = async () => {
  try {
    const response = await categoryAPI.list()
    homeCategories.value = Array.isArray(response.data?.data) ? response.data.data : []
  } catch (error) {
    console.error('Failed to load home categories:', error)
  }
}

const loadLatestPosts = async () => {
  if (!latestSectionVisible.value) return
  try {
    const params: Record<string, unknown> = { page: 1, page_size: 5 }
    if (blogEnabled.value && !noticeEnabled.value) params.type = 'blog'
    if (!blogEnabled.value && noticeEnabled.value) params.type = 'notice'
    const response = await postAPI.list(params)
    posts.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load posts:', error)
  }
}

const showAnnouncementIfNeeded = () => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && announcement.display_mode !== 'bar' && shouldShow(announcement)) {
    activeAnnouncement.value = announcement
    announcementVisible.value = true
  }
}

const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)

onMounted(async () => {
  await appStore.loadConfig()
  if (templateMode.value === 'list') {
    await Promise.all([loadBanners(), listInitialize(), loadHomeCategories()])
  } else {
    await Promise.all([loadBanners(), loadFeaturedProducts(), loadHomeCategories(), loadLatestPosts()])
  }
  showAnnouncementIfNeeded()
})

onUnmounted(() => {
  stopHeroAutoPlay()
  stopHeroProductAutoPlay()
  listCleanup()
})
</script>

<style scoped>
.ab-hero {
  background:
    radial-gradient(circle at 84% 14%, rgba(226, 56, 47, 0.24), transparent 30%),
    radial-gradient(circle at 62% 82%, rgba(52, 111, 196, 0.16), transparent 34%),
    linear-gradient(112deg, #090a0d 0%, #12141a 54%, #1a1d24 100%);
}

.ab-hero::before {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgba(255, 255, 255, 0.14) 0.7px, transparent 0.8px);
  background-size: 20px 20px;
  content: "";
  mask-image: radial-gradient(ellipse at 58% 45%, black 0%, transparent 72%);
  opacity: 0.34;
  pointer-events: none;
}

.ab-hero::after {
  position: absolute;
  top: -18%;
  right: 10%;
  width: 38%;
  height: 58%;
  border-radius: 999px;
  background: radial-gradient(circle, rgba(255, 128, 112, 0.16), transparent 68%);
  content: "";
  filter: blur(18px);
  pointer-events: none;
}

.ab-hero-glow {
  position: absolute;
  right: 4%;
  bottom: -30%;
  width: 54%;
  height: 96%;
  border-radius: 999px;
  background: radial-gradient(circle, rgba(255, 106, 91, 0.18), transparent 66%);
  filter: blur(28px);
  pointer-events: none;
}

.ab-stage-halo {
  position: absolute;
  inset: 12% 8%;
  border-radius: 999px;
  background: radial-gradient(circle, rgba(255, 130, 114, 0.28), transparent 66%);
  filter: blur(26px);
  pointer-events: none;
}

.ab-product-plate {
  position: relative;
  display: flex;
  width: min(72%, 300px);
  aspect-ratio: 1;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 32px;
  background: #ffffff;
  box-shadow:
    0 34px 62px -28px rgba(0, 0, 0, 0.78),
    0 1px 0 rgba(255, 255, 255, 0.95) inset,
    0 0 0 1px rgba(255, 255, 255, 0.42);
  transform: rotate(-1.5deg);
  transition: transform 500ms cubic-bezier(0.2, 0.7, 0.2, 1), box-shadow 500ms ease;
}

.ab-product-plate::after {
  position: absolute;
  inset: 0;
  background: linear-gradient(140deg, rgba(255, 255, 255, 0.7), transparent 42%);
  content: "";
  pointer-events: none;
}

.group\/stage:hover .ab-product-plate {
  box-shadow:
    0 40px 72px -28px rgba(0, 0, 0, 0.82),
    0 1px 0 rgba(255, 255, 255, 0.95) inset,
    0 0 0 1px rgba(255, 255, 255, 0.5);
  transform: rotate(0deg) translateY(-3px);
}

.hero-product-fade-enter-active,
.hero-product-fade-leave-active {
  transition:
    opacity 260ms ease,
    transform 380ms cubic-bezier(0.2, 0.7, 0.2, 1);
}

.hero-product-fade-enter-from {
  opacity: 0;
  transform: translateX(14px);
}

.hero-product-fade-leave-to {
  opacity: 0;
  transform: translateX(-10px);
}

.banner-fade-enter-active,
.banner-fade-leave-active {
  transition: opacity 300ms ease;
}
.banner-fade-enter-from,
.banner-fade-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .hero-product-fade-enter-active,
  .hero-product-fade-leave-active {
    transition: opacity 120ms ease;
  }

  .hero-product-fade-enter-from,
  .hero-product-fade-leave-to {
    transform: none;
  }
}

@media (max-width: 639px) {
  .ab-product-plate {
    width: min(52%, 168px);
    border-radius: 24px;
  }
}
</style>
