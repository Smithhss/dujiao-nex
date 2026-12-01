// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import ProductMappings from './ProductMappings.vue'

const api = vi.hoisted(() => ({
  getSiteConnections: vi.fn(),
  getCategories: vi.fn(),
  getProductMappings: vi.fn(),
  getProducts: vi.fn(),
  getUpstreamProducts: vi.fn(),
  bindExistingProductMapping: vi.fn(),
}))
const notify = vi.hoisted(() => ({
  error: vi.fn(),
  success: vi.fn(),
}))

vi.mock('@/api/admin', () => ({ adminAPI: api }))
vi.mock('@/utils/notify', () => ({
  notifyError: notify.error,
  notifySuccess: notify.success,
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/components/ui/button', async () => {
  const { h: createElement } = await import('vue')
  return {
    Button: {
      props: ['disabled'],
      emits: ['click'],
      setup(props: { disabled?: boolean }, { slots, emit }: any) {
        return () => createElement('button', {
          type: 'button',
          disabled: props.disabled,
          onClick: (event: Event) => emit('click', event),
        }, slots.default?.())
      },
    },
  }
})
vi.mock('@/components/ui/input', async () => {
  const { h: createElement } = await import('vue')
  return {
    Input: {
      props: ['modelValue', 'type', 'placeholder'],
      emits: ['update:modelValue'],
      setup(props: { modelValue?: string; type?: string; placeholder?: string }, { emit }: any) {
        return () => createElement('input', {
          value: props.modelValue,
          type: props.type || 'text',
          placeholder: props.placeholder,
          onInput: (event: Event) => emit('update:modelValue', (event.target as HTMLInputElement).value),
        })
      },
    },
  }
})
vi.mock('@/components/ui/label', async () => {
  const { h: createElement } = await import('vue')
  const stub = { setup: (_: unknown, { slots }: any) => () => createElement('label', slots.default?.()) }
  return { Label: stub }
})
vi.mock('@/components/ui/dialog', async () => {
  const { h: createElement } = await import('vue')
  const Dialog = {
    props: ['open'],
    setup(props: { open?: boolean }, { slots }: any) {
      return () => props.open ? createElement('div', { role: 'dialog' }, slots.default?.()) : null
    },
  }
  const stub = { setup: (_: unknown, { slots }: any) => () => createElement('div', slots.default?.()) }
  return { Dialog, DialogScrollContent: stub, DialogHeader: stub, DialogTitle: stub }
})
vi.mock('@/components/ui/select', async () => {
  const { h: createElement } = await import('vue')
  return {
    Select: {
      props: ['modelValue', 'disabled'],
      emits: ['update:modelValue'],
      setup(props: { modelValue?: string; disabled?: boolean }, { slots, emit }: any) {
        return () => createElement('select', {
          value: props.modelValue,
          disabled: props.disabled,
          onChange: (event: Event) => emit('update:modelValue', (event.target as HTMLSelectElement).value),
        }, slots.default?.())
      },
    },
    SelectContent: { setup: (_: unknown, { slots }: any) => () => slots.default?.() },
    SelectItem: {
      props: ['value'],
      setup(props: { value?: string }, { slots }: any) {
        return () => createElement('option', { value: props.value }, slots.default?.())
      },
    },
    SelectTrigger: { setup: () => () => null },
    SelectValue: { setup: () => () => null },
  }
})
vi.mock('@/components/ui/checkbox', () => ({ Checkbox: { render: () => null } }))
vi.mock('@/components/ui/switch', () => ({ Switch: { render: () => null } }))
vi.mock('@/components/TableSkeleton.vue', () => ({ default: { render: () => null } }))
vi.mock('@/components/ListPagination.vue', () => ({ default: { render: () => null } }))

const flush = async () => {
  await Promise.resolve()
  await nextTick()
  await Promise.resolve()
  await nextTick()
}

let app: App | undefined
let host: HTMLDivElement

const findButton = (text: string) => {
  const button = Array.from(host.querySelectorAll('button')).find((item) => item.textContent?.trim() === text)
  if (!button) throw new Error(`button not found: ${text}`)
  return button
}

const setInput = (input: HTMLInputElement, value: string) => {
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

const setSelect = (select: HTMLSelectElement, value: string) => {
  select.value = value
  if (select.value !== value) {
    throw new Error(`option ${value} not found in ${Array.from(select.options).map((item) => item.value).join(',')}`)
  }
  select.dispatchEvent(new Event('change', { bubbles: true }))
}

const openBindDialog = async () => {
  findButton('productMappings.bindButton').click()
  await flush()
  const dialog = host.querySelector<HTMLElement>('[role="dialog"]')
  if (!dialog) throw new Error('bind dialog not found')
  return dialog
}

const fillRequiredBindFields = async () => {
  const dialog = await openBindDialog()
  const selects = dialog.querySelectorAll<HTMLSelectElement>('select')
  const connectionSelect = selects.item(0)
  const localProductSelect = selects.item(1)
  const upstreamProductSelect = selects.item(2)
  if (!connectionSelect || !localProductSelect || !upstreamProductSelect) {
    throw new Error(`expected 3 bind selects, got ${selects.length}`)
  }
  setSelect(connectionSelect, '1')
  await flush()
  await flush()
  setSelect(localProductSelect, '15')
  setSelect(upstreamProductSelect, '202')
  await flush()
  return dialog
}

beforeEach(() => {
  vi.clearAllMocks()
  api.getSiteConnections.mockResolvedValue({ data: { data: [{ id: 1, name: 'primary' }] } })
  api.getCategories.mockResolvedValue({ data: { data: [] } })
  api.getProductMappings.mockResolvedValue({
    data: {
      data: [],
      pagination: { page: 1, page_size: 20, total: 0, total_page: 1 },
    },
  })
  api.getProducts.mockResolvedValue({
    data: { data: [{ id: 15, title: { 'zh-CN': 'existing product' } }] },
  })
  api.getUpstreamProducts.mockResolvedValue({
    data: {
      data: {
        items: [{ id: 202, title: { 'zh-CN': 'upstream product' }, price_amount: '10.00', is_active: true }],
        total: 1,
      },
    },
  })
  api.bindExistingProductMapping.mockResolvedValue({ data: { data: { id: 30 } } })
  notify.error.mockReset()
  notify.success.mockReset()
  host = document.createElement('div')
  document.body.append(host)
})

afterEach(() => {
  app?.unmount()
  app = undefined
  host.remove()
})

const mountPage = async () => {
  app = createApp(ProductMappings)
  app.mount(host)
  await flush()
}

describe('product mapping multi-source binding', () => {
  it('requires all references before calling the API', async () => {
    await mountPage()
    const dialog = await openBindDialog()

    findButton('productMappings.bind.submit').click()
    await flush()

    expect(notify.error).toHaveBeenCalledWith('productMappings.bind.required')
    expect(api.bindExistingProductMapping).not.toHaveBeenCalled()
    expect(dialog.isConnected).toBe(true)
  })

  it('rejects a non-positive priority', async () => {
    await mountPage()
    const dialog = await fillRequiredBindFields()
    const priorityInput = dialog.querySelector<HTMLInputElement>('input[type="number"]')
    if (!priorityInput) throw new Error('priority input not found')
    setInput(priorityInput, '0')

    findButton('productMappings.bind.submit').click()
    await flush()

    expect(notify.error).toHaveBeenCalledWith('productMappings.bind.invalidPriority')
    expect(api.bindExistingProductMapping).not.toHaveBeenCalled()
  })

  it('submits the source binding, closes the dialog, and refreshes mappings', async () => {
    await mountPage()
    const dialog = await fillRequiredBindFields()
    const priorityInput = dialog.querySelector<HTMLInputElement>('input[type="number"]')
    if (!priorityInput) throw new Error('priority input not found')
    setInput(priorityInput, '20')

    findButton('productMappings.bind.submit').click()
    await flush()

    expect(api.bindExistingProductMapping).toHaveBeenCalledWith({
      connection_id: 1,
      local_product_id: 15,
      upstream_product_id: 202,
      priority: 20,
    })
    expect(notify.success).toHaveBeenCalledWith('productMappings.bind.success')
    expect(host.querySelector('[role="dialog"]')).toBeNull()
    expect(api.getProductMappings).toHaveBeenCalledTimes(2)
  })
})
