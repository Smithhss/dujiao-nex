<template>
  <div class="product-detail-page min-h-screen bg-[#f7f9fb] text-foreground dark:bg-background">
    <div v-if="loading" class="mx-auto w-full max-w-[1340px] px-4 pb-20 pt-[76px]">
      <div class="mb-8 h-4 w-56 animate-pulse rounded bg-secondary"></div>
      <div class="grid gap-6 lg:grid-cols-[minmax(0,1.1fr)_minmax(380px,0.9fr)]">
        <div class="aspect-[4/3] animate-pulse rounded-[18px] bg-card"></div>
        <div class="space-y-5 rounded-[18px] border border-black/[0.05] bg-card p-6 dark:border-white/10 md:p-7">
          <div class="h-4 w-24 animate-pulse rounded bg-secondary"></div>
          <div class="h-10 w-4/5 animate-pulse rounded bg-secondary"></div>
          <div class="h-5 w-48 animate-pulse rounded bg-secondary"></div>
          <div class="h-28 w-full animate-pulse rounded-xl bg-secondary"></div>
          <div class="h-12 w-full animate-pulse rounded-lg bg-secondary"></div>
        </div>
      </div>
    </div>

    <template v-else-if="product">
      <section class="border-b border-black/[0.05] bg-card dark:border-white/10">
        <div class="mx-auto w-full max-w-[1340px] px-4 pb-9 pt-[64px] md:pb-12">
          <nav class="flex flex-wrap items-center gap-2 text-[12px] text-muted-foreground" aria-label="Breadcrumb">
            <RouterLink to="/" class="transition-colors hover:text-foreground">{{ t('nav.home') }}</RouterLink>
            <ChevronRight class="h-3.5 w-3.5" />
            <RouterLink to="/products" class="transition-colors hover:text-foreground">{{ t('nav.products') }}</RouterLink>
            <ChevronRight class="h-3.5 w-3.5" />
            <span class="min-w-0 truncate text-foreground">{{ getLocalizedText(product.title) }}</span>
          </nav>

          <div class="mt-7 grid gap-6 lg:grid-cols-[minmax(0,1.1fr)_minmax(380px,0.9fr)] lg:items-start lg:gap-8">
            <div class="min-w-0">
              <div class="relative grid aspect-[4/3] place-items-center overflow-hidden rounded-[20px] border border-black/[0.05] bg-[radial-gradient(circle_at_50%_34%,#ffffff_0%,#f7f8fa_58%,#eef1f4_100%)] dark:border-white/10 dark:bg-[radial-gradient(circle_at_50%_34%,#303338_0%,#24262b_58%,#1c1e22_100%)]">
                <div class="detail-image-plate relative flex h-[76%] w-[76%] max-w-[480px] items-center justify-center overflow-hidden rounded-[26px] bg-white shadow-[0_24px_48px_-30px_rgba(15,18,22,0.4),0_1px_0_rgba(255,255,255,0.9)_inset] ring-1 ring-black/[0.045]" style="background: #ffffff !important">
                  <img
                    v-if="currentImage"
                    :src="currentImage"
                    :alt="getLocalizedText(product.title)"
                    class="h-full w-full object-contain p-5 sm:p-8 lg:p-10"
                  />
                  <Package v-else class="h-20 w-20 text-[#a1a7ae]" :stroke-width="1.1" />
                </div>
              </div>

              <div v-if="images.length > 1" class="mt-3 flex gap-2 overflow-x-auto pb-1">
                <button
                  v-for="(image, idx) in images"
                  :key="`${image}-${idx}`"
                  type="button"
                  class="detail-thumb-plate h-[64px] w-[78px] flex-none overflow-hidden rounded-[10px] border-2 bg-white p-2 transition-colors dark:bg-[#f5f6f7]"
                  style="background: #ffffff !important"
                  :class="image === currentImage ? 'border-[#1a1a1a] dark:border-white' : 'border-transparent hover:border-black/20 dark:hover:border-white/30'"
                  @click="currentImage = image"
                >
                  <img :src="image" :alt="`${getLocalizedText(product.title)} ${idx + 1}`" loading="lazy" class="h-full w-full object-contain" />
                </button>
              </div>

              <div class="mt-5 grid gap-3 sm:grid-cols-3">
                <div class="flex items-center gap-3 rounded-[12px] border border-black/[0.05] bg-[linear-gradient(135deg,#ffffff,#f8fafb)] px-4 py-3 shadow-[0_10px_22px_-22px_rgba(0,0,0,0.35)] dark:border-white/10 dark:bg-[linear-gradient(135deg,#23252a,#1a1c20)]">
                  <span class="grid h-9 w-9 flex-none place-items-center rounded-full bg-[#eef7ff] text-[#1677c8] dark:bg-[#14324d]">
                    <Zap class="h-4 w-4" />
                  </span>
                  <span class="text-[12px] font-semibold leading-[1.4] text-foreground">
                    {{ t('home.about.features.auto.title') }}
                  </span>
                </div>
                <div class="flex items-center gap-3 rounded-[12px] border border-black/[0.05] bg-[linear-gradient(135deg,#ffffff,#f8fafb)] px-4 py-3 shadow-[0_10px_22px_-22px_rgba(0,0,0,0.35)] dark:border-white/10 dark:bg-[linear-gradient(135deg,#23252a,#1a1c20)]">
                  <span class="grid h-9 w-9 flex-none place-items-center rounded-full bg-[#fff0ed] text-[#df3328] dark:bg-[#46201d]">
                    <ShieldCheck class="h-4 w-4" />
                  </span>
                  <span class="text-[12px] font-semibold leading-[1.4] text-foreground">
                    {{ t('home.about.features.safe.title') }}
                  </span>
                </div>
                <div class="flex items-center gap-3 rounded-[12px] border border-black/[0.05] bg-[linear-gradient(135deg,#ffffff,#f8fafb)] px-4 py-3 shadow-[0_10px_22px_-22px_rgba(0,0,0,0.35)] dark:border-white/10 dark:bg-[linear-gradient(135deg,#23252a,#1a1c20)]">
                  <span class="grid h-9 w-9 flex-none place-items-center rounded-full bg-[#eefaf3] text-[#128a57] dark:bg-[#123b2a]">
                    <Headphones class="h-4 w-4" />
                  </span>
                  <span class="text-[12px] font-semibold leading-[1.4] text-foreground">
                    {{ t('home.about.features.support.title') }}
                  </span>
                </div>
              </div>
            </div>

            <div class="min-w-0 lg:sticky lg:top-[88px]">
              <div class="rounded-[18px] border border-black/[0.05] bg-card p-5 shadow-[0_18px_44px_-38px_rgba(0,0,0,0.45)] dark:border-white/10 md:p-7">
                <div class="flex flex-wrap items-center gap-2 text-[12px]">
                  <span v-if="categoryName" class="rounded-full bg-[#eef7ff] px-2.5 py-1 font-semibold text-[#1677c8] dark:bg-[#14324d] dark:text-[#7dbbf2]">
                    {{ categoryName }}
                  </span>
                  <span v-for="(tag, i) in product.tags || []" :key="`tag-${i}`" class="rounded-full bg-secondary px-2.5 py-1 text-muted-foreground">
                    {{ tag }}
                  </span>
                </div>

                <h1 class="mt-4 text-[28px] font-bold leading-[1.12] tracking-[-0.04em] text-foreground [text-wrap:balance] md:text-[38px]">
                  {{ getLocalizedText(product.title) }}
                </h1>

                <div class="mt-4 flex flex-wrap items-center gap-x-3 gap-y-2 text-[12px] text-muted-foreground">
                  <span class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1" :class="stockPillTone">
                    {{ getStockStatusLabel(product) }}
                  </span>
                  <span class="inline-flex items-center gap-1.5">
                    <component :is="product.fulfillment_type === 'auto' ? Zap : Pencil" class="h-3.5 w-3.5" />
                    {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
                  </span>
                  <span class="inline-flex items-center gap-1.5">
                    <component :is="product.purchase_type === 'guest' ? UserPlus : Lock" class="h-3.5 w-3.5" />
                    {{ getPurchaseTypeLabel(product.purchase_type) }}
                  </span>
                </div>

                <p v-if="getLocalizedText(product.description)" class="mt-4 line-clamp-3 text-[13px] leading-[1.65] text-muted-foreground">
                  {{ getLocalizedText(product.description) }}
                </p>

                <div class="mt-5 rounded-[14px] bg-[#f7f9fb] px-4 py-4 dark:bg-secondary/40">
                  <div v-if="(selectedSku && hasSkuPromotionPrice(selectedSku)) || (!selectedSku && hasPromotionPrice(product))" class="mb-2 flex flex-wrap gap-2 text-[11px] font-semibold">
                    <span class="rounded-full bg-[#fff0ed] px-2 py-0.5 text-[#df3328] dark:bg-[#46201d] dark:text-[#ff8981]">{{ t('products.promotionTag') }}</span>
                    <span v-if="showSelectedSkuMemberBadge" class="rounded-full bg-[#fff7e5] px-2 py-0.5 text-[color:var(--gold-strong)]">{{ t('products.memberPriceTag') }}</span>
                    <span v-if="hasSelectedSkuWholesalePrice" class="rounded-full bg-[#eefaf3] px-2 py-0.5 text-[#128a57] dark:bg-[#123b2a]">{{ t('products.wholesaleTag') }}</span>
                  </div>

                  <template v-if="selectedSku && hasSelectedSkuWholesalePrice">
                    <div class="flex flex-wrap items-baseline gap-3">
                      <span class="text-[32px] font-bold tracking-[-0.045em] tabular-nums md:text-[38px]" :class="selectedSkuWholesaleFinalIsMember ? 'text-[color:var(--gold-strong)]' : 'text-[#df3328] dark:text-[#ff8981]'">
                        {{ formatPrice(selectedSkuWholesaleFinalPrice!, siteCurrency) }}
                      </span>
                      <span class="text-[14px] text-muted-foreground line-through">{{ formatPrice(selectedSku.price_amount, siteCurrency) }}</span>
                    </div>
                    <p class="mt-1.5 text-[12px] text-muted-foreground">
                      {{ selectedSkuWholesaleFinalIsMember ? t('products.memberPriceTag') : t('products.wholesaleTag') }} ·
                      {{ t('products.saveAmount') }} {{ formatPrice(Number(selectedSku.price_amount) - Number(selectedSkuWholesaleFinalPrice), siteCurrency) }}
                    </p>
                  </template>
                  <template v-else-if="selectedSku && hasSkuPromotionPrice(selectedSku)">
                    <div class="flex flex-wrap items-baseline gap-3">
                      <span class="text-[32px] font-bold tracking-[-0.045em] tabular-nums md:text-[38px]" :class="selectedSkuPromotionFinalIsMember ? 'text-[color:var(--gold-strong)]' : 'text-[#df3328] dark:text-[#ff8981]'">
                        {{ formatPrice(selectedSkuPromotionFinalIsMember ? selectedSkuPromotionFinalPrice! : selectedSkuPromotionPrice!, siteCurrency) }}
                      </span>
                      <span class="text-[14px] text-muted-foreground line-through">{{ formatPrice(selectedSku.price_amount, siteCurrency) }}</span>
                    </div>
                    <p class="mt-1.5 text-[12px] text-muted-foreground">
                      {{ t('products.saveAmount') }}
                      {{ formatPrice(selectedSkuPromotionFinalIsMember ? Number(selectedSku.price_amount) - Number(selectedSkuPromotionFinalPrice) : getSkuPromotionSaveAmount(selectedSku), siteCurrency) }}
                    </p>
                  </template>
                  <template v-else-if="selectedSku && hasMemberPrice">
                    <div class="flex flex-wrap items-baseline gap-3">
                      <span class="text-[32px] font-bold tracking-[-0.045em] tabular-nums text-[color:var(--gold-strong)] md:text-[38px]">
                        {{ formatPrice(selectedSkuMemberPrice!, siteCurrency) }}
                      </span>
                      <span class="text-[14px] text-muted-foreground line-through">{{ formatPrice(selectedSku.price_amount, siteCurrency) }}</span>
                    </div>
                    <p class="mt-1.5 text-[12px] text-muted-foreground">
                      {{ t('products.memberPriceTag') }} · {{ t('products.saveAmount') }}
                      {{ formatPrice(Number(selectedSku.price_amount) - selectedSkuMemberPrice!, siteCurrency) }}
                    </p>
                  </template>
                  <div v-else-if="selectedSku" class="text-[32px] font-bold tracking-[-0.045em] tabular-nums text-[#df3328] dark:text-[#ff8981] md:text-[38px]">
                    {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                  </div>
                  <template v-else-if="hasPromotionPrice(product)">
                    <div class="flex flex-wrap items-baseline gap-3">
                      <span class="text-[32px] font-bold tracking-[-0.045em] tabular-nums text-[#df3328] dark:text-[#ff8981] md:text-[38px]">
                        {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
                      </span>
                      <span class="text-[14px] text-muted-foreground line-through">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
                    </div>
                    <p class="mt-1.5 text-[12px] text-muted-foreground">
                      {{ t('products.saveAmount') }} {{ formatPrice(getPromotionSaveAmount(product), siteCurrency) }}
                    </p>
                  </template>
                  <div v-else class="text-[32px] font-bold tracking-[-0.045em] tabular-nums text-[#df3328] dark:text-[#ff8981] md:text-[38px]">
                    {{ formatPrice(product.price_amount, siteCurrency) }}
                  </div>
                </div>

                <div v-if="activeSkus.length" class="mt-6">
                  <h2 class="text-[12px] font-semibold text-foreground">{{ t('productDetail.skuTitle') }}</h2>
                  <div class="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
                    <button
                      v-for="sku in activeSkus"
                      :key="sku.id"
                      type="button"
                      class="flex min-h-[58px] flex-col items-start rounded-[10px] border px-3.5 py-2.5 text-left text-[13px] transition-colors"
                      :class="[
                        normalizeSkuId(sku.id) === selectedSkuId
                          ? 'border-[#1a1a1a] bg-white ring-1 ring-[#1a1a1a] dark:border-white dark:bg-secondary'
                          : 'border-black/[0.08] bg-white hover:border-black/30 dark:border-white/10 dark:bg-secondary/50 dark:hover:border-white/30',
                        !isSkuPurchasable(sku) ? 'cursor-not-allowed opacity-45' : '',
                      ]"
                      :disabled="!isSkuPurchasable(sku)"
                      @click="selectedSkuId = normalizeSkuId(sku.id)"
                    >
                      <span class="font-semibold leading-[1.35] text-foreground">{{ skuDisplayText(sku) }}</span>
                      <span class="mt-0.5 text-[11px] text-muted-foreground">{{ skuStockText(sku) }}</span>
                    </button>
                  </div>
                  <p v-if="requiresSKUSelection" class="mt-2 text-[12px] text-warning">{{ t('productDetail.skuRequired') }}</p>
                </div>

                <div class="mt-5 flex items-center justify-between gap-4">
                  <h2 class="text-[12px] font-semibold text-foreground">{{ t('productDetail.quantity') }}</h2>
                  <div class="inline-flex items-center rounded-[9px] border border-black/[0.08] bg-white p-0.5 dark:border-white/10 dark:bg-secondary/50">
                    <button
                      type="button"
                      class="grid h-8 w-8 place-items-center rounded-[7px] text-foreground transition hover:bg-secondary disabled:opacity-30"
                      :aria-label="t('productDetail.quantity')"
                      :disabled="quantity <= quantityEffectiveMin"
                      @click="quantity = Math.max(quantityEffectiveMin, quantity - 1)"
                    >
                      <Minus class="h-4 w-4" />
                    </button>
                    <input
                      inputmode="numeric"
                      class="h-8 w-11 bg-transparent text-center text-[14px] font-semibold tabular-nums outline-none"
                      :value="quantity"
                      :aria-label="t('productDetail.quantity')"
                      @change="handleQuantityInput($event)"
                      @keydown.enter.prevent="($event.target as HTMLInputElement)?.blur()"
                    />
                    <button
                      type="button"
                      class="grid h-8 w-8 place-items-center rounded-[7px] text-foreground transition hover:bg-secondary disabled:opacity-30"
                      :aria-label="t('productDetail.quantity')"
                      :disabled="quantityEffectiveLimit !== null && quantity >= quantityEffectiveLimit"
                      @click="quantity = quantity + 1"
                    >
                      <Plus class="h-4 w-4" />
                    </button>
                  </div>
                </div>

                <div v-if="selectedSkuWholesaleRules.length" class="mt-4 rounded-[10px] border border-[#d7f1e4] bg-[#f4fcf8] px-4 py-3 dark:border-[#22503c] dark:bg-[#123b2a]/45">
                  <h2 class="text-[12px] font-semibold text-[#128a57] dark:text-[#72dfa8]">{{ t('products.wholesaleRulesTitle') }}</h2>
                  <div class="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-[12px] text-muted-foreground">
                    <span v-for="tier in selectedSkuWholesaleRules" :key="`${tier.sku_id || tier.sku_code || 'all'}-${tier.min_quantity}`">
                      {{ formatWholesaleTier(tier) }}
                    </span>
                  </div>
                </div>

                <div v-if="hasPromotionRules(product)" class="mt-3 rounded-[10px] border border-[#f3dfb8] bg-[#fffaf0] px-4 py-3 dark:border-[#5c4820] dark:bg-[#3a2d14]/45">
                  <h2 class="flex items-center gap-1.5 text-[12px] font-semibold text-[color:var(--gold-strong)]">
                    <Tag class="h-3.5 w-3.5" />
                    {{ t('products.promotionRulesTitle') }}
                  </h2>
                  <ul class="mt-1.5 grid gap-1 text-[12px] text-muted-foreground">
                    <li v-for="rule in getPromotionRules(product)" :key="rule.id">{{ formatPromotionRule(rule) }}</li>
                  </ul>
                </div>

                <div v-if="cannotPurchaseReason" class="mt-4 rounded-[10px] bg-destructive/10 px-4 py-3 text-[12px] font-medium text-destructive">
                  {{ cannotPurchaseReason }}
                </div>
                <div v-if="purchaseWarning" class="mt-4 rounded-[10px] bg-warning/10 px-4 py-3 text-[12px] font-medium text-warning">
                  {{ purchaseWarning }}
                </div>

                <div ref="purchaseActionsRef" class="mt-5 flex flex-col gap-2.5">
                  <Button v-if="requiresLogin" class="h-12 w-full rounded-[9px] bg-[#1a1a1a] text-[15px] font-semibold text-white shadow-[0_14px_26px_-16px_rgba(0,0,0,0.55)] hover:bg-[#333] dark:bg-white dark:text-[#111] dark:hover:bg-white/85" @click="goLogin">
                    {{ t('productDetail.loginToBuy') }}
                  </Button>
                  <template v-else>
                    <Button class="h-12 w-full rounded-[9px] bg-[#1a1a1a] text-[15px] font-semibold text-white shadow-[0_14px_26px_-16px_rgba(0,0,0,0.55)] hover:bg-[#333] dark:bg-white dark:text-[#111] dark:hover:bg-white/85" :disabled="!canPurchase" @click="buyNow">
                      <Zap class="h-4 w-4" />
                      {{ t('productDetail.buyNow') }}
                    </Button>
                    <Button variant="outline" class="h-11 w-full rounded-[9px] border-black/15 bg-white text-[14px] font-semibold shadow-[0_8px_18px_-18px_rgba(0,0,0,0.4)] dark:border-white/20 dark:bg-transparent" :disabled="!canPurchase" @click="addToCart">
                      <ShoppingCart class="h-4 w-4" />
                      {{ t('productDetail.addToCart') }}
                    </Button>
                  </template>
                </div>

                <div class="mt-4 flex items-start gap-2.5 text-[12px] leading-[1.55] text-muted-foreground">
                  <TicketCheck class="mt-0.5 h-[17px] w-[17px] flex-none text-[#128a57]" />
                  <span>{{ t('productDetail.deliveryReassurance') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <div class="mx-auto w-full max-w-[1340px] px-4 pb-16">
        <section v-if="getLocalizedText(product.description) || product.content" class="mt-9 rounded-[18px] border border-black/[0.05] bg-card p-6 dark:border-white/10 md:p-10">
          <div class="grid gap-7 lg:grid-cols-[220px_minmax(0,1fr)] lg:gap-12">
            <div>
              <p class="text-[11px] font-bold uppercase tracking-[0.18em] text-[#df3328]">{{ t('productDetail.details') }}</p>
              <h2 class="mt-2 text-[28px] font-bold leading-[1.15] tracking-[-0.04em] text-foreground md:text-[34px]">
                {{ getLocalizedText(product.title) }}
              </h2>
            </div>
            <div class="theme-prose prose prose-neutral max-w-none dark:prose-invert prose-a:text-[#1677c8] prose-headings:font-semibold prose-headings:tracking-[-0.02em] prose-img:my-8">
              <p v-if="getLocalizedText(product.description)" class="text-[15px] leading-[1.75]">{{ getLocalizedText(product.description) }}</p>
              <div v-if="product.content" v-html="processHtmlForDisplay(getLocalizedText(product.content))"></div>
            </div>
          </div>
        </section>

        <section v-if="relatedPosts.length" class="mt-10">
          <div class="mb-5 flex items-end justify-between gap-4">
            <h2 class="text-[26px] font-bold tracking-[-0.04em] text-foreground md:text-[32px]">
              {{ t('productDetail.relatedPosts') }}
            </h2>
            <RouterLink to="/blog" class="text-[13px] font-semibold text-[#1677c8] hover:underline">{{ t('nav.blog') }}</RouterLink>
          </div>
          <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            <RouterLink
              v-for="post in relatedPosts"
              :key="post.id"
              :to="`/blog/${post.slug}`"
              class="group flex flex-col overflow-hidden rounded-[14px] border border-black/[0.05] bg-card transition hover:-translate-y-1 hover:shadow-[0_18px_40px_-30px_rgba(0,0,0,0.4)] dark:border-white/10"
            >
              <img
                v-if="post.thumbnail"
                :src="getImageUrl(post.thumbnail)"
                :alt="getLocalizedText(post.title)"
                loading="lazy"
                class="aspect-[16/9] w-full object-cover"
              />
              <div v-else class="aspect-[16/9] w-full bg-[linear-gradient(135deg,#111827,#273852)]"></div>
              <div class="flex flex-1 flex-col p-5">
                <time class="text-[11px] text-muted-foreground">{{ formatRelatedPostDate(post.published_at) }}</time>
                <h3 class="mt-2 line-clamp-2 text-[17px] font-semibold leading-[1.35] tracking-[-0.02em]">
                  {{ getLocalizedText(post.title) }}
                </h3>
                <p v-if="post.summary" class="mt-2 line-clamp-2 text-[12px] leading-[1.55] text-muted-foreground">
                  {{ getLocalizedText(post.summary) }}
                </p>
                <span class="mt-auto inline-flex items-center gap-1 pt-4 text-[12px] font-semibold text-[#1677c8]">
                  {{ t('blog.readMore') }}
                  <ChevronRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
                </span>
              </div>
            </RouterLink>
          </div>
        </section>

        <div class="mt-10 text-center">
          <RouterLink to="/products" class="inline-flex items-center gap-1.5 text-[13px] font-semibold text-[#1677c8] transition hover:underline">
            <ArrowLeft class="h-4 w-4" />
            {{ t('productDetail.backToProducts') }}
          </RouterLink>
        </div>
      </div>

      <ProductMobileBar
        :visible="showMobileBar && !!product && !loading"
        :requires-login="requiresLogin"
        :can-purchase="canPurchase"
        :show-member-price="mobileBarShowMemberPrice"
        :member-price-display="mobileBarMemberPriceDisplay"
        :show-sku-promotion-price="mobileBarShowSkuPromotionPrice"
        :sku-promotion-price-display="mobileBarSkuPromotionPriceDisplay"
        :show-sku-price="mobileBarShowSkuPrice"
        :sku-price-display="mobileBarSkuPriceDisplay"
        :show-product-promotion-price="mobileBarShowProductPromotionPrice"
        :product-promotion-price-display="mobileBarProductPromotionPriceDisplay"
        :product-price-display="mobileBarProductPriceDisplay"
        @add-to-cart="addToCart"
        @buy-now="buyNow"
        @go-login="goLogin"
      />
    </template>

    <div v-else class="mx-auto flex min-h-[60vh] w-full max-w-[620px] flex-col items-center justify-center px-5 text-center">
      <Package class="h-14 w-14 text-muted-foreground" :stroke-width="1.2" />
      <p class="mt-5 text-[21px] font-semibold text-foreground">{{ t('productDetail.notFound') }}</p>
      <div class="mt-6 flex flex-wrap justify-center gap-3">
        <Button class="rounded-full" @click="loadProduct">
          <RotateCw class="h-4 w-4" />
          {{ t('errorBoundary.retry') }}
        </Button>
        <Button variant="outline" as-child class="rounded-full">
          <RouterLink to="/products">{{ t('productDetail.backToProducts') }}</RouterLink>
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeft, ChevronRight, Headphones, Lock, Minus, Package, Pencil, Plus,
  RotateCw, ShieldCheck, ShoppingCart, Tag, TicketCheck, UserPlus, Zap,
} from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { processHtmlForDisplay } from '../utils/content'
import { useProductDetail } from '../composables/useProductDetail'
import ProductMobileBar from '../components/product/ProductMobileBar.vue'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

const purchaseActionsRef = ref<HTMLElement | null>(null)
const showMobileBar = ref(false)
let observer: IntersectionObserver | null = null

const setupMobileBarObserver = () => {
  if (observer) observer.disconnect()
  if (!purchaseActionsRef.value) return
  observer = new IntersectionObserver(
    (entries) => {
      const entry = entries[0]
      if (entry) showMobileBar.value = !entry.isIntersecting
    },
    { threshold: 0.1 },
  )
  observer.observe(purchaseActionsRef.value)
}

const {
  getLocalizedText, siteCurrency, formatPrice,
  getPurchaseTypeLabel, getFulfillmentTypeLabel, getStockBadgeVariant, getStockStatusLabel,
  hasPromotionPrice, getPromotionPriceAmount, getPromotionSaveAmount,
  hasSkuPromotionPrice, getSkuPromotionSaveAmount,
  hasPromotionRules, getPromotionRules,
  formatPromotionRule, formatWholesaleTier, formatRelatedPostDate, normalizeSkuId,
  loading, product, relatedPosts, currentImage, selectedSkuId, quantity, purchaseWarning,
  activeSkus, selectedSku,
  selectedSkuMemberPrice, hasMemberPrice,
  hasSelectedSkuWholesalePrice, selectedSkuWholesaleFinalIsMember, selectedSkuWholesaleFinalPrice,
  selectedSkuWholesaleRules,
  selectedSkuPromotionPrice, selectedSkuPromotionFinalIsMember, selectedSkuPromotionFinalPrice,
  showSelectedSkuMemberBadge,
  isSkuPurchasable, skuDisplayText, skuStockText,
  quantityEffectiveLimit, quantityEffectiveMin, handleQuantityInput,
  requiresLogin, requiresSKUSelection, canPurchase, cannotPurchaseReason,
  categoryName, images,
  addToCart, buyNow, goLogin, loadProduct,
  mobileBarShowMemberPrice, mobileBarMemberPriceDisplay,
  mobileBarShowSkuPromotionPrice, mobileBarSkuPromotionPriceDisplay,
  mobileBarShowSkuPrice, mobileBarSkuPriceDisplay,
  mobileBarShowProductPromotionPrice, mobileBarProductPromotionPriceDisplay, mobileBarProductPriceDisplay,
} = useProductDetail()

watch(
  [loading, product],
  ([isLoading, current]) => {
    if (!isLoading && current) void nextTick(() => setupMobileBarObserver())
  },
  { immediate: true },
)

const stockPillTone = computed(() => {
  const variant = getStockBadgeVariant(product.value?.stock_status)
  if (variant === 'destructive') return 'bg-secondary text-muted-foreground'
  if (variant === 'warning') return 'bg-[color:var(--gold-soft)] text-[color:var(--gold-strong)]'
  return 'bg-[color:var(--teal-soft)] text-[color:var(--teal-strong)]'
})

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
})
</script>
