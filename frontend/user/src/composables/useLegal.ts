import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { usePageSeo } from './usePageSeo'
import { getDefaultLegal, type LegalSection } from '../data/defaultLegal'
import { processHtmlForDisplay } from '../utils/content'

type ConfiguredLegal = {
  html: string
  sections: LegalSection[]
}

const normalizeHeadingId = (value: string, index: number) => {
  const slug = value
    .toLowerCase()
    .trim()
    .replace(/[^\p{Letter}\p{Number}]+/gu, '-')
    .replace(/^-+|-+$/g, '')
  return slug || `section-${index + 1}`
}

const prepareConfiguredLegal = (html: string): ConfiguredLegal => {
  const safeHtml = processHtmlForDisplay(html)
  if (typeof DOMParser === 'undefined') {
    return { html: safeHtml, sections: [] }
  }

  const document = new DOMParser().parseFromString(`<article>${safeHtml}</article>`, 'text/html')
  const root = document.querySelector('article')
  if (!root) return { html: safeHtml, sections: [] }

  const usedIds = new Map<string, number>()
  const sections = Array.from(root.querySelectorAll<HTMLHeadingElement>('h1, h2, h3')).map((heading, index) => {
    const title = heading.textContent?.trim() || ''
    const baseId = normalizeHeadingId(title, index)
    const seen = usedIds.get(baseId) || 0
    usedIds.set(baseId, seen + 1)
    const id = seen === 0 ? baseId : `${baseId}-${seen + 1}`
    heading.id = id
    return { id, title, paragraphs: [] }
  })

  return {
    html: root.innerHTML,
    sections: sections.filter((section) => section.title),
  }
}

/**
 * 条款/隐私页共享逻辑（classic + vault 双模板共用）。
 * 完整保留原 views/Legal.vue 的行为，仅抽离为 composable。
 * type 以 getter 传入以保持响应性（来源于组件 props）。
 */
export function useLegal(type: () => 'terms' | 'privacy') {
  const { t } = useI18n()
  const appStore = useAppStore()

  usePageSeo({
    title: () => type() === 'terms' ? t('footer.terms') : t('footer.privacy'),
    canonicalPath: () => type() === 'terms' ? '/terms' : '/privacy',
  })

  const loading = computed(() => appStore.loading)
  const locale = computed(() => appStore.locale)

  const title = computed(() => {
    return type() === 'terms' ? t('footer.terms') : t('footer.privacy')
  })

  const configuredContent = computed(() => {
    const config = appStore.config
    if (!config?.legal) return ''

    const legal = config.legal
    const lang = locale.value

    if (type() === 'terms' && legal.terms) {
      return String(legal.terms[lang] || '').trim()
    } else if (type() === 'privacy' && legal.privacy) {
      return String(legal.privacy[lang] || '').trim()
    }
    return ''
  })

  const fallbackDocument = computed(() => getDefaultLegal(type(), locale.value))
  const configuredDocument = computed<ConfiguredLegal | null>(() => {
    if (!configuredContent.value) return null
    return prepareConfiguredLegal(configuredContent.value)
  })
  const configured = computed(() => Boolean(configuredDocument.value))
  const content = computed(() => configuredDocument.value?.html || '')
  const sections = computed(() => configuredDocument.value?.sections.length
    ? configuredDocument.value.sections
    : configuredDocument.value
      ? []
      : fallbackDocument.value.sections)
  const summary = computed(() => fallbackDocument.value.summary)
  const updated = computed(() => fallbackDocument.value.updated)

  return {
    loading,
    title,
    content,
    sections,
    summary,
    updated,
    configured,
  }
}
