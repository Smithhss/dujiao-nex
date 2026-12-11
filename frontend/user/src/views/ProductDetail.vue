<template>
  <div class="product-detail-page min-h-screen bg-white text-foreground dark:bg-background">
    <div v-if="loading" class="mx-auto w-full max-w-[1440px] px-5 pb-20 pt-[76px] sm:px-8 lg:px-10">
      <div class="mb-8 h-4 w-56 animate-pulse rounded bg-secondary"></div>
      <div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_360px] lg:gap-14">
        <div class="aspect-[1.36/1] animate-pulse rounded-[28px] bg-[#f5f5f7] dark:bg-secondary/50"></div>
        <div class="space-y-5">
          <div class="h-4 w-24 animate-pulse rounded bg-secondary"></div>
          <div class="h-10 w-4/5 animate-pulse rounded bg-secondary"></div>
          <div class="h-5 w-48 animate-pulse rounded bg-secondary"></div>
          <div class="h-28 w-full animate-pulse rounded-xl bg-secondary"></div>
          <div class="h-12 w-full animate-pulse rounded-lg bg-secondary"></div>
        </div>
      </div>
    </div>

    <template v-else-if="product">
      <section class="bg-card dark:bg-card">
        <div class="mx-auto w-full max-w-[1440px] px-5 pb-12 pt-[60px] sm:px-8 md:pb-16 md:pt-[72px] lg:px-10">
          <nav class="flex flex-wrap items-center gap-2 text-[12px] text-muted-foreground" aria-label="Breadcrumb">
            <RouterLink to="/" class="transition-colors hover:text-foreground">{{ t('nav.home') }}</RouterLink>
            <ChevronRight class="h-3.5 w-3.5" />
            <RouterLink to="/products" class="transition-colors hover:text-foreground">{{ t('nav.products') }}</RouterLink>
            <ChevronRight class="h-3.5 w-3.5" />
            <span class="min-w-0 truncate text-foreground">{{ getLocalizedText(product.title) }}</span>
          </nav>

          <div class="mt-8 grid gap-9 lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start lg:gap-14">
            <div class="order-1 min-w-0 lg:order-1">
              <div class="relative grid aspect-[1.4/1] place-items-center overflow-hidden rounded-[24px] bg-[linear-gradient(180deg,#fafafc_0%,#f2f2f5_100%)] dark:bg-[linear-gradient(180deg,#25272b_0%,#1c1e22_100%)]">
                <div class="detail-image-plate relative flex h-[74%] w-[74%] max-w-[480px] items-center justify-center overflow-hidden rounded-[24px] bg-white shadow-[0_26px_54px_-40px_rgba(15,18,22,0.45)] ring-1 ring-black/[0.04]" style="background: #ffffff !important">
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
                  class="detail-thumb-plate h-[58px] w-[72px] flex-none overflow-hidden rounded-[10px] border-2 bg-white p-2 transition-colors dark:bg-[#f5f6f7]"
                  style="background: #ffffff !important"
                  :class="image === currentImage ? 'border-[#1a1a1a] dark:border-white' : 'border-transparent hover:border-black/20 dark:hover:border-white/30'"
                  @click="currentImage = image"
                >
                  <img :src="image" :alt="`${getLocalizedText(product.title)} ${idx + 1}`" loading="lazy" class="h-full w-full object-contain" />
                </button>
              </div>

              <div class="mt-7 grid gap-4 sm:grid-cols-3">
                <div class="flex items-center gap-2.5 text-[12px] text-muted-foreground">
                  <span class="grid h-7 w-7 flex-none place-items-center rounded-full bg-secondary/70 text-foreground/70">
                    <Zap class="h-3.5 w-3.5" />
                  </span>
                  <span class="font-medium leading-[1.4] text-foreground">
                    {{ t('home.about.features.auto.title') }}
                  </span>
                </div>
                <div class="flex items-center gap-2.5 text-[12px] text-muted-foreground">
                  <span class="grid h-7 w-7 flex-none place-items-center rounded-full bg-secondary/70 text-foreground/70">
                    <ShieldCheck class="h-3.5 w-3.5" />
                  </span>
                  <span class="font-medium leading-[1.4] text-foreground">
                    {{ t('home.about.features.safe.title') }}
                  </span>
                </div>
                <div class="flex items-center gap-2.5 text-[12px] text-muted-foreground">
                  <span class="grid h-7 w-7 flex-none place-items-center rounded-full bg-secondary/70 text-foreground/70">
                    <Headphones class="h-3.5 w-3.5" />
                  </span>
                  <span class="font-medium leading-[1.4] text-foreground">
                    {{ t('home.about.features.support.title') }}
                  </span>
                </div>
              </div>
            </div>

            <div class="order-2 min-w-0 lg:sticky lg:top-[88px] lg:order-2">
              <div>
                <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px]">
                  <span v-if="categoryName" class="font-semibold uppercase tracking-[0.08em] text-muted-foreground">
                    {{ categoryName }}
                  </span>
                  <span v-for="(tag, i) in product.tags || []" :key="`tag-${i}`" class="text-muted-foreground">
                    {{ tag }}
                  </span>
                </div>

                <h1 class="mt-3 text-[30px] font-semibold leading-[1.1] tracking-[-0.045em] text-foreground [text-wrap:balance] md:text-[40px]">
                  {{ getLocalizedText(product.title) }}
                </h1>

                <div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-[12px] text-muted-foreground">
                  <span class="inline-flex items-center gap-1.5">
                    <span class="h-1.5 w-1.5 rounded-full bg-current opacity-60"></span>
                    {{ getStockStatusLabel(product) }}
                  </span>
                  <span class="inline-flex items-center gap-1.5">
                    <component :is="['auto', 'upstream'].includes(product.fulfillment_type) ? Zap : Pencil" class="h-3.5 w-3.5" />
                    {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
                  </span>
                  <span class="inline-flex items-center gap-1.5">
                    <component :is="product.purchase_type === 'guest' ? UserPlus : Lock" class="h-3.5 w-3.5" />
                    {{ getPurchaseTypeLabel(product.purchase_type) }}
                  </span>
                </div>

                <p v-if="getLocalizedText(product.description)" class="mt-4 line-clamp-3 text-[14px] leading-[1.65] text-muted-foreground">
                  {{ getLocalizedText(product.description) }}
                </p>

                <div class="mt-6 border-t border-black/[0.08] pt-5 dark:border-white/10">
                  <div v-if="(selectedSku && hasSkuPromotionPrice(selectedSku)) || (!selectedSku && hasPromotionPrice(product))" class="mb-2 flex flex-wrap gap-2 text-[11px] font-semibold">
                    <span class="text-[#df3328] dark:text-[#ff8981]">{{ t('products.promotionTag') }}</span>
                    <span v-if="showSelectedSkuMemberBadge" class="text-[color:var(--gold-strong)]">{{ t('products.memberPriceTag') }}</span>
                    <span v-if="hasSelectedSkuWholesalePrice" class="text-[#128a57] dark:text-[#72dfa8]">{{ t('products.wholesaleTag') }}</span>
                  </div>

                  <template v-if="selectedSku && hasSelectedSkuWholesalePrice">
                    <div class="flex flex-wrap items-baseline gap-3">
                      <span class="text-[32px] font-semibold tracking-[-0.045em] tabular-nums md:text-[36px]" :class="selectedSkuWholesaleFinalIsMember ? 'text-[color:var(--gold-strong)]' : 'text-[#df3328] dark:text-[#ff8981]'">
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
                      <span class="text-[32px] font-semibold tracking-[-0.045em] tabular-nums md:text-[36px]" :class="selectedSkuPromotionFinalIsMember ? 'text-[color:var(--gold-strong)]' : 'text-[#df3328] dark:text-[#ff8981]'">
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
                      <span class="text-[32px] font-semibold tracking-[-0.045em] tabular-nums text-[color:var(--gold-strong)] md:text-[36px]">
                        {{ formatPrice(selectedSkuMemberPrice!, siteCurrency) }}
                      </span>
                      <span class="text-[14px] text-muted-foreground line-through">{{ formatPrice(selectedSku.price_amount, siteCurrency) }}</span>
                    </div>
                    <p class="mt-1.5 text-[12px] text-muted-foreground">
                      {{ t('products.memberPriceTag') }} · {{ t('products.saveAmount') }}
                      {{ formatPrice(Number(selectedSku.price_amount) - selectedSkuMemberPrice!, siteCurrency) }}
                    </p>
                  </template>
                  <div v-else-if="selectedSku" class="text-[32px] font-semibold tracking-[-0.045em] tabular-nums text-foreground md:text-[36px]">
                    {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                  </div>
                  <template v-else-if="hasPromotionPrice(product)">
                    <div class="flex flex-wrap items-baseline gap-3">
                      <span class="text-[32px] font-semibold tracking-[-0.045em] tabular-nums text-[#df3328] dark:text-[#ff8981] md:text-[36px]">
                        {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
                      </span>
                      <span class="text-[14px] text-muted-foreground line-through">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
                    </div>
                    <p class="mt-1.5 text-[12px] text-muted-foreground">
                      {{ t('products.saveAmount') }} {{ formatPrice(getPromotionSaveAmount(product), siteCurrency) }}
                    </p>
                  </template>
                  <div v-else class="text-[32px] font-semibold tracking-[-0.045em] tabular-nums text-foreground md:text-[36px]">
                    {{ formatPrice(product.price_amount, siteCurrency) }}
                  </div>
                </div>

                <div v-if="activeSkus.length" class="mt-6 border-t border-black/[0.08] pt-5 dark:border-white/10">
                  <h2 class="text-[13px] font-semibold text-foreground">{{ t('productDetail.skuTitle') }}</h2>
                  <div class="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
                    <button
                      v-for="sku in activeSkus"
                      :key="sku.id"
                      type="button"
                      class="flex min-h-[62px] flex-col items-start rounded-[14px] border px-4 py-3 text-left text-[13px] transition-colors"
                      :class="[
                        normalizeSkuId(sku.id) === selectedSkuId
                          ? 'border-foreground bg-white ring-1 ring-foreground/10 dark:border-white dark:bg-secondary dark:ring-white/10'
                          : 'border-black/[0.1] bg-white hover:border-black/30 dark:border-white/10 dark:bg-secondary/50 dark:hover:border-white/30',
                        !isSkuPurchasable(sku) ? 'cursor-not-allowed opacity-45' : '',
                      ]"
                      :disabled="!isSkuPurchasable(sku)"
                      @click="selectedSkuId = normalizeSkuId(sku.id)"
                    >
                      <span class="line-clamp-2 font-semibold leading-[1.35] text-foreground" :title="skuDisplayText(sku)">{{ skuDisplayText(sku) }}</span>
                      <span class="mt-0.5 text-[11px] text-muted-foreground">{{ skuStockText(sku) }}</span>
                    </button>
                  </div>
                  <p v-if="requiresSKUSelection" class="mt-2 text-[12px] text-warning">{{ t('productDetail.skuRequired') }}</p>
                </div>

                <div class="mt-5 flex items-center justify-between gap-4 border-t border-black/[0.08] pt-5 dark:border-white/10">
                  <h2 class="text-[13px] font-semibold text-foreground">{{ t('productDetail.quantity') }}</h2>
                  <div class="inline-flex items-center rounded-[10px] border border-black/[0.1] bg-white p-0.5 dark:border-white/10 dark:bg-secondary/50">
                    <button
                      type="button"
                      class="grid h-8 w-8 place-items-center rounded-full text-foreground transition hover:bg-secondary disabled:opacity-30"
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
                      class="grid h-8 w-8 place-items-center rounded-full text-foreground transition hover:bg-secondary disabled:opacity-30"
                      :aria-label="t('productDetail.quantity')"
                      :disabled="quantityEffectiveLimit !== null && quantity >= quantityEffectiveLimit"
                      @click="quantity = quantity + 1"
                    >
                      <Plus class="h-4 w-4" />
                    </button>
                  </div>
                </div>

                <div v-if="selectedSkuWholesaleRules.length" class="mt-4 rounded-[12px] border border-black/[0.06] bg-[#f5f5f7] px-4 py-3 dark:border-white/10 dark:bg-secondary/40">
                  <h2 class="text-[12px] font-semibold text-[#128a57] dark:text-[#72dfa8]">{{ t('products.wholesaleRulesTitle') }}</h2>
                  <div class="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-[12px] text-muted-foreground">
                    <span v-for="tier in selectedSkuWholesaleRules" :key="`${tier.sku_id || tier.sku_code || 'all'}-${tier.min_quantity}`">
                      {{ formatWholesaleTier(tier) }}
                    </span>
                  </div>
                </div>

                <div v-if="hasPromotionRules(product)" class="mt-3 rounded-[12px] border border-black/[0.06] bg-[#f5f5f7] px-4 py-3 dark:border-white/10 dark:bg-secondary/40">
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

                <div ref="purchaseActionsRef" class="mt-6 flex flex-col gap-2.5">
                  <Button v-if="requiresLogin" class="h-12 w-full rounded-[12px] bg-[#1a1a1a] text-[15px] font-semibold text-white shadow-[0_14px_26px_-16px_rgba(0,0,0,0.55)] hover:bg-[#333] dark:bg-white dark:text-[#111] dark:hover:bg-white/85" @click="goLogin">
                    {{ t('productDetail.loginToBuy') }}
                  </Button>
                  <template v-else>
                    <Button class="h-12 w-full rounded-[12px] bg-[#1a1a1a] text-[15px] font-semibold text-white shadow-[0_14px_26px_-16px_rgba(0,0,0,0.55)] hover:bg-[#333] dark:bg-white dark:text-[#111] dark:hover:bg-white/85" :disabled="!canPurchase" @click="buyNow">
                      <Zap class="h-4 w-4" />
                      {{ t('productDetail.buyNow') }}
                    </Button>
                    <Button variant="outline" class="h-11 w-full rounded-[12px] border-black/15 bg-white text-[14px] font-semibold shadow-[0_8px_18px_-18px_rgba(0,0,0,0.4)] dark:border-white/20 dark:bg-transparent" :disabled="!canPurchase" @click="addToCart">
                      <ShoppingCart class="h-4 w-4" />
                      {{ t('productDetail.addToCart') }}
                    </Button>
                  </template>
                </div>

                <div class="mt-5 flex items-start gap-2.5 text-[12px] leading-[1.55] text-muted-foreground">
                  <TicketCheck class="mt-0.5 h-[17px] w-[17px] flex-none text-[#128a57]" />
                  <span>{{ t('productDetail.deliveryReassurance') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <div class="mx-auto w-full max-w-[1440px] px-5 pb-20 sm:px-8 lg:px-10">
        <section v-if="getLocalizedText(product.description) || product.content" class="mt-12 border-t border-black/[0.08] pt-12 dark:border-white/10">
          <div class="grid gap-7 lg:grid-cols-[220px_minmax(0,1fr)] lg:gap-12">
            <div>
              <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">{{ t('productDetail.details') }}</p>
              <h2 class="mt-2 text-[26px] font-semibold leading-[1.15] tracking-[-0.04em] text-foreground md:text-[32px]">
                {{ getLocalizedText(product.title) }}
              </h2>
            </div>
            <div class="theme-prose prose prose-neutral max-w-none dark:prose-invert prose-a:text-foreground prose-headings:font-semibold prose-headings:tracking-[-0.02em] prose-img:my-8">
              <p v-if="getLocalizedText(product.description)" class="text-[15px] leading-[1.75]">{{ getLocalizedText(product.description) }}</p>
              <div v-if="product.content" v-html="processHtmlForDisplay(getLocalizedText(product.content))"></div>
            </div>
          </div>
        </section>

        <section v-if="relatedPosts.length" class="mt-14">
          <div class="mb-5 flex items-end justify-between gap-4">
            <h2 class="text-[26px] font-semibold tracking-[-0.04em] text-foreground md:text-[32px]">
              {{ t('productDetail.relatedPosts') }}
            </h2>
            <RouterLink to="/blog" class="text-[13px] font-semibold text-muted-foreground transition hover:text-foreground hover:underline">{{ t('nav.blog') }}</RouterLink>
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
                <span class="mt-auto inline-flex items-center gap-1 pt-4 text-[12px] font-semibold text-foreground">
                  {{ t('blog.readMore') }}
                  <ChevronRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
                </span>
              </div>
            </RouterLink>
          </div>
        </section>

        <div class="mt-10 text-center">
          <RouterLink to="/products" class="inline-flex items-center gap-1.5 text-[13px] font-semibold text-muted-foreground transition hover:text-foreground hover:underline">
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
import { nextTick, onUnmounted, ref, watch } from 'vue'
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
  getPurchaseTypeLabel, getFulfillmentTypeLabel, getStockStatusLabel,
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

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
})
</script>
