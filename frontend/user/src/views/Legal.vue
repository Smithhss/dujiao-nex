<template>
  <div class="legal-page min-h-screen bg-background text-foreground">
    <section class="legal-hero relative overflow-hidden">
      <div class="legal-hero-grid" aria-hidden="true"></div>
      <div class="legal-hero-glow" aria-hidden="true"></div>
      <div class="relative z-10 mx-auto w-full max-w-[1180px] px-4 pb-24 pt-10 sm:px-6 md:pt-14">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/[0.06] px-3.5 py-2 text-[12px] font-medium text-white/70 backdrop-blur-sm transition hover:border-white/25 hover:bg-white/10 hover:text-white"
        >
          <ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
          {{ t('legal.backHome') }}
        </RouterLink>

        <div class="mt-12 grid items-end gap-8 md:grid-cols-[minmax(0,1fr)_auto]">
          <div class="max-w-[760px]">
            <p class="text-[11px] font-semibold uppercase tracking-[0.24em] text-[#ff8178]">
              {{ t('legal.eyebrow') }}
            </p>
            <h1 class="mt-4 text-[38px] font-bold leading-[1.06] tracking-[-0.045em] text-white sm:text-[48px] md:text-[58px]">
              {{ title }}
            </h1>
            <p class="mt-5 max-w-[700px] text-[14px] leading-[1.8] text-white/62 sm:text-[15px]">
              {{ summary }}
            </p>
            <div class="mt-6 flex flex-wrap items-center gap-2.5 text-[11px] text-white/58">
              <span v-if="!configured" class="inline-flex items-center gap-1.5 rounded-full border border-white/12 bg-white/[0.06] px-3 py-1.5">
                <CalendarDays class="h-3.5 w-3.5 text-white/45" aria-hidden="true" />
                {{ t('legal.updated') }} {{ updated }}
              </span>
              <span class="inline-flex items-center gap-1.5 rounded-full border border-white/12 bg-white/[0.06] px-3 py-1.5">
                <ShieldCheck class="h-3.5 w-3.5 text-[#ff8c83]" aria-hidden="true" />
                {{ type === 'terms' ? t('legal.termsBadge') : t('legal.privacyBadge') }}
              </span>
            </div>
          </div>

          <div class="hidden items-center gap-3 md:flex">
            <span class="legal-hero-mark"><BrandMark size="lg" /></span>
            <span class="text-[11px] uppercase leading-[1.55] tracking-[0.18em] text-white/35">
              Clear rules<br />Safe transactions
            </span>
          </div>
        </div>
      </div>
    </section>

    <div class="relative z-10 mx-auto -mt-12 w-full max-w-[1180px] px-3 pb-16 sm:px-6 sm:pb-24">
      <div v-if="loading" class="rounded-[26px] border border-black/[0.06] bg-card p-8 shadow-[0_28px_70px_-34px_rgba(0,0,0,0.3)] dark:border-white/10 md:p-12">
        <div class="flex items-center gap-3 text-sm text-muted-foreground">
          <Loader2 class="h-5 w-5 animate-spin text-[#e2382f]" />
          {{ t('common.loading') }}
        </div>
        <div class="mt-8 space-y-3">
          <div class="h-4 w-2/3 animate-pulse rounded bg-muted"></div>
          <div class="h-4 w-full animate-pulse rounded bg-muted"></div>
          <div class="h-4 w-5/6 animate-pulse rounded bg-muted"></div>
        </div>
      </div>

      <div v-else class="grid gap-5" :class="sections.length ? 'lg:grid-cols-[250px_minmax(0,1fr)]' : 'grid-cols-1'">
        <aside v-if="sections.length" class="min-w-0">
          <div class="mb-4 flex gap-2 overflow-x-auto pb-1 lg:hidden" :aria-label="t('legal.toc')">
            <a
              v-for="section in sections"
              :key="`mobile-${section.id}`"
              :href="`#${section.id}`"
              class="whitespace-nowrap rounded-full border border-black/[0.08] bg-card px-3.5 py-2 text-[12px] font-medium text-muted-foreground shadow-sm transition hover:border-[#e2382f]/30 hover:text-foreground dark:border-white/10"
            >
              {{ section.title }}
            </a>
          </div>

          <nav class="legal-toc sticky top-[104px] hidden rounded-[22px] border border-black/[0.06] bg-card p-4 shadow-[0_24px_60px_-38px_rgba(0,0,0,0.35)] dark:border-white/10 lg:block">
            <div class="flex items-center gap-2 px-2 pb-3">
              <BookOpen class="h-4 w-4 text-[#e2382f]" aria-hidden="true" />
              <p class="text-[11px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">{{ t('legal.toc') }}</p>
            </div>
            <div class="space-y-0.5">
              <a
                v-for="(section, index) in sections"
                :key="section.id"
                :href="`#${section.id}`"
                class="group flex items-start gap-2.5 rounded-xl px-2.5 py-2.5 text-[12.5px] leading-[1.45] text-muted-foreground transition hover:bg-[#fff0ed] hover:text-[#b82921] dark:hover:bg-[#3a1c1a] dark:hover:text-[#ff8b83]"
              >
                <span class="mt-0.5 min-w-5 text-[10px] font-semibold tabular-nums text-muted-foreground/45 group-hover:text-[#e2382f]/70">
                  {{ String(index + 1).padStart(2, '0') }}
                </span>
                <span>{{ section.title }}</span>
              </a>
            </div>
          </nav>
        </aside>

        <article class="min-w-0 overflow-hidden rounded-[26px] border border-black/[0.06] bg-card shadow-[0_30px_80px_-38px_rgba(0,0,0,0.34)] dark:border-white/10">
          <div class="flex flex-wrap items-center justify-between gap-3 border-b border-black/[0.06] px-5 py-4 dark:border-white/10 sm:px-8 md:px-10">
            <span class="inline-flex items-center gap-2 text-[11px] font-semibold uppercase tracking-[0.15em] text-muted-foreground">
              <span class="h-1.5 w-1.5 rounded-full bg-[#e2382f]"></span>
              {{ configured ? t('legal.configuredLabel') : t('legal.standardLabel') }}
            </span>
            <span class="text-[11px] text-muted-foreground/70">
              {{ configured ? t('legal.configuredNote') : `${t('legal.updated')} ${updated}` }}
            </span>
          </div>

          <div v-if="configured" class="legal-content prose prose-gray theme-prose max-w-none px-5 py-7 dark:prose-invert sm:px-8 sm:py-9 md:px-10 md:py-11" v-html="content"></div>

          <div v-else class="legal-content px-5 py-7 sm:px-8 sm:py-9 md:px-10 md:py-11">
            <section
              v-for="section in sections"
              :id="section.id"
              :key="section.id"
              class="scroll-mt-24 border-b border-black/[0.06] py-8 first:pt-0 last:border-0 last:pb-0 dark:border-white/[0.08]"
            >
              <h2 class="text-[21px] font-bold tracking-[-0.025em] text-foreground sm:text-[23px]">{{ section.title }}</h2>
              <div class="mt-4 space-y-3.5">
                <p v-for="(paragraph, index) in section.paragraphs" :key="index" class="text-[14.5px] leading-[1.9] text-muted-foreground sm:text-[15px]">
                  {{ paragraph }}
                </p>
              </div>
              <ul v-if="section.bullets?.length" class="mt-4 space-y-2.5">
                <li
                  v-for="(bullet, index) in section.bullets"
                  :key="index"
                  class="flex gap-3 text-[14px] leading-[1.8] text-muted-foreground sm:text-[14.5px]"
                >
                  <span class="mt-[0.68em] h-1.5 w-1.5 flex-none rounded-full bg-[#e2382f]/65"></span>
                  <span>{{ bullet }}</span>
                </li>
              </ul>
            </section>
          </div>

          <div class="mx-5 mb-5 rounded-[20px] bg-[#f6f7f8] p-5 dark:bg-white/[0.045] sm:mx-8 sm:mb-8 sm:p-6 md:mx-10 md:mb-10">
            <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
              <div class="flex gap-3.5">
                <span class="grid h-10 w-10 flex-none place-items-center rounded-full bg-white text-[#e2382f] shadow-sm dark:bg-white/10 dark:text-[#ff8178]">
                  <LifeBuoy class="h-5 w-5" aria-hidden="true" />
                </span>
                <div>
                  <p class="text-[14px] font-semibold text-foreground">{{ t('legal.helpTitle') }}</p>
                  <p class="mt-1 text-[12.5px] leading-[1.65] text-muted-foreground">{{ t('legal.helpBody') }}</p>
                </div>
              </div>
              <RouterLink
                to="/about"
                class="inline-flex h-10 flex-none items-center justify-center gap-1.5 rounded-full bg-[#17191c] px-4 text-[12.5px] font-semibold text-white transition hover:bg-[#2a2c31] dark:bg-white dark:text-[#17191c] dark:hover:bg-white/90"
              >
                {{ t('legal.helpAction') }}
                <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
              </RouterLink>
            </div>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowLeft, ArrowRight, BookOpen, CalendarDays, LifeBuoy, Loader2, ShieldCheck } from 'lucide-vue-next'
import BrandMark from '../components/storefront/BrandMark.vue'
import { useLegal } from '../composables/useLegal'

const { t } = useI18n()

const props = defineProps<{
  type: 'terms' | 'privacy'
}>()

const { loading, title, content, sections, summary, updated, configured } = useLegal(() => props.type)
</script>

<style scoped>
.legal-hero {
  background:
    radial-gradient(circle at 78% 24%, rgba(226, 56, 47, 0.24), transparent 29%),
    radial-gradient(circle at 56% 92%, rgba(79, 103, 151, 0.17), transparent 38%),
    linear-gradient(125deg, #0a0b0d 0%, #141518 52%, #1b1d22 100%);
}

.legal-hero-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.035) 1px, transparent 1px);
  background-size: 42px 42px;
  mask-image: radial-gradient(ellipse at 55% 35%, black 0%, transparent 76%);
  opacity: 0.72;
  pointer-events: none;
}

.legal-hero-glow {
  position: absolute;
  top: -34%;
  right: 8%;
  width: 42%;
  height: 85%;
  border-radius: 999px;
  background: radial-gradient(circle, rgba(255, 92, 80, 0.19), transparent 68%);
  filter: blur(26px);
  pointer-events: none;
}

.legal-hero-mark {
  display: grid;
  height: 52px;
  width: 52px;
  place-items: center;
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.06);
  box-shadow: 0 16px 34px -24px rgba(0, 0, 0, 0.8);
  backdrop-filter: blur(12px);
}

.legal-content :deep(h1),
.legal-content :deep(h2),
.legal-content :deep(h3) {
  scroll-margin-top: 6rem;
  color: var(--ui-text-primary);
  letter-spacing: -0.025em;
}

.legal-content :deep(h1) {
  font-size: 1.55rem;
}

.legal-content :deep(h2) {
  margin-top: 2.1rem;
  padding-bottom: 0.7rem;
  border-bottom: 1px solid color-mix(in srgb, var(--ui-border) 75%, transparent);
  font-size: 1.32rem;
}

.legal-content :deep(section:first-child h2) {
  margin-top: 0;
}

.legal-content :deep(h3) {
  margin-top: 1.6rem;
  font-size: 1.08rem;
}

.legal-content :deep(p),
.legal-content :deep(li) {
  color: var(--ui-text-muted);
  line-height: 1.9;
}

.legal-content :deep(a) {
  color: var(--ui-accent);
}

.legal-content :deep(ul) {
  padding-left: 1.1rem;
}

@media (max-width: 639px) {
  .legal-hero-grid {
    background-size: 34px 34px;
  }
}
</style>
