<template>
  <footer class="ab-site-footer bg-[#07080a] pb-14 text-white/60 lg:pb-0">
    <div class="mx-auto w-full max-w-[1180px] px-5 sm:px-6">
      <div class="grid gap-10 py-12 lg:grid-cols-[1.15fr_2fr] lg:gap-16 lg:py-14">
        <div>
          <RouterLink to="/" class="inline-flex items-center gap-3">
            <img v-if="brandLogo" :src="brandLogo" :alt="brandSiteName" class="h-10 w-10 rounded-[11px] object-contain ring-1 ring-white/10" />
            <BrandMark v-else size="lg" />
            <span class="text-[22px] font-bold tracking-[-0.03em] text-white">{{ brandSiteName }}</span>
          </RouterLink>

          <p class="mt-5 max-w-[340px] text-[12px] leading-[1.75] text-white/62">
            {{ brandDescription || t('footer.description') }}
          </p>

          <div v-if="contactLinks.length" class="mt-7">
            <p class="text-[11px] font-semibold uppercase tracking-[0.16em] text-white/45">{{ t('footer.contact') }}</p>
            <div class="mt-3 flex flex-wrap gap-2">
              <a
                v-for="link in contactLinks"
                :key="`footer-contact-${link.label}`"
                :href="link.href"
                target="_blank"
                rel="noopener noreferrer"
                class="rounded-full border border-white/10 bg-white/[0.03] px-3 py-1.5 text-[11px] text-white/65 transition hover:border-white/25 hover:bg-white/[0.06] hover:text-white"
              >
                {{ link.label }}
              </a>
            </div>
          </div>
        </div>

        <nav class="grid grid-cols-2 gap-x-8 gap-y-8 sm:grid-cols-4" :aria-label="t('footer.navigation')">
          <section
            v-for="section in footerSections.filter((item) => item.title !== t('footer.contact'))"
            :key="section.title"
          >
            <h3 class="text-[12px] font-semibold text-white">{{ section.title }}</h3>
            <ul class="mt-3 space-y-2">
              <li v-for="item in section.links" :key="`${section.title}-${item.label}-${item.to || item.href}`">
                <RouterLink
                  v-if="item.to"
                  :to="item.to"
                  class="text-[12px] leading-5 text-white/58 transition hover:text-white"
                >
                  {{ item.label }}
                </RouterLink>
                <a
                  v-else
                  :href="item.href"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-[12px] leading-5 text-white/58 transition hover:text-white"
                >
                  {{ item.label }}
                </a>
              </li>
            </ul>
          </section>
        </nav>
      </div>

      <div class="flex flex-col gap-3 border-t border-white/10 py-6 text-[11px] text-white/52 md:flex-row md:items-center md:justify-between">
        <p>Copyright © {{ currentYear }} {{ brandSiteName }}. {{ t('footer.rights') }}.</p>
        <div class="flex flex-wrap">
          <RouterLink to="/privacy" class="border-r border-white/12 pr-3 transition hover:text-white">
            {{ t('footer.privacy') }}
          </RouterLink>
          <RouterLink to="/terms" class="border-r border-white/12 px-3 transition hover:text-white">
            {{ t('footer.terms') }}
          </RouterLink>
          <a
            v-for="link in footerLinks"
            :key="`legal-${link.name}`"
            :href="link.url"
            target="_blank"
            rel="noopener noreferrer"
            class="border-r border-white/12 px-3 last:border-r-0 transition hover:text-white"
          >
            {{ link.name }}
          </a>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { getLocalizedText } from '../utils/resellerSiteConfig'
import { getImageUrl } from '../utils/image'
import BrandMark from './storefront/BrandMark.vue'

type FooterLink = {
  label: string
  to?: string
  href?: string
}

const { t } = useI18n()
const appStore = useAppStore()

const config = computed(() => appStore.config)

const brandSiteName = computed(() => {
  const siteName = config.value?.brand?.site_name
  return typeof siteName === 'string' && siteName.trim() ? siteName.trim() : 'Dujiao-Next'
})

const brandLogo = computed(() => {
  const raw = String(config.value?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const brandDescription = computed(() => {
  const desc = config.value?.brand?.site_description
  if (desc && typeof desc === 'object') {
    const value = desc[appStore.locale] || desc['zh-CN'] || ''
    return typeof value === 'string' ? value.trim() : ''
  }
  return ''
})

const isListMode = computed(() => config.value?.template_mode === 'list')
const navConfig = computed(() => config.value?.nav_config as { builtin?: Record<string, boolean> } | undefined)
const builtinNav = computed(() => navConfig.value?.builtin)

const shopLinks = computed<FooterLink[]>(() => {
  const links: FooterLink[] = [{ label: t('nav.home'), to: '/' }]
  if (!isListMode.value) {
    links.push({ label: t('nav.products'), to: '/products' })
  }
  links.push({ label: t('navbar.cart'), to: '/cart' })
  return links
})

const accountLinks = computed<FooterLink[]>(() => [
  { label: t('navbar.personalCenter'), to: '/me' },
  { label: t('navbar.guestOrders'), to: '/guest/orders' },
])

const supportLinks = computed<FooterLink[]>(() => {
  const links: FooterLink[] = []
  if (builtinNav.value?.about !== false) {
    links.push({ label: t('nav.about'), to: '/about' })
  }
  if (builtinNav.value?.notice !== false) {
    links.push({ label: t('nav.notice'), to: '/notice' })
  }
  if (builtinNav.value?.blog !== false) {
    links.push({ label: t('nav.blog'), to: '/blog' })
  }
  return links
})

const contactLinks = computed<FooterLink[]>(() => {
  const links: FooterLink[] = []
  const telegram = String(config.value?.contact?.telegram || '').trim()
  const whatsapp = String(config.value?.contact?.whatsapp || '').trim()
  if (telegram) links.push({ label: 'Telegram', href: telegram })
  if (whatsapp) links.push({ label: 'WhatsApp', href: whatsapp })
  return links
})

const footerLinks = computed(() => {
  const links = config.value?.footer_links
  if (!Array.isArray(links)) return []
  return links
    .map((item: any) => ({
      name: typeof item?.name === 'string' ? item.name.trim() : getLocalizedText(item?.name, appStore.locale),
      url: String(item?.url || '').trim(),
    }))
    .filter((item) => item.name && item.url)
})

const legalLinks = computed<FooterLink[]>(() => [
  { label: t('footer.privacy'), to: '/privacy' },
  { label: t('footer.terms'), to: '/terms' },
])

const footerSections = computed(() => [
  { title: t('footer.shop'), links: shopLinks.value },
  { title: t('footer.account'), links: accountLinks.value },
  { title: t('footer.support'), links: supportLinks.value },
  { title: t('footer.contact'), links: contactLinks.value },
  { title: t('footer.legal'), links: legalLinks.value },
].filter((section) => section.links.length > 0))

const currentYear = new Date().getFullYear()
</script>
