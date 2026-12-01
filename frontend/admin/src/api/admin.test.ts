import { beforeEach, describe, expect, it, vi } from 'vitest'

const client = vi.hoisted(() => ({
  api: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

vi.mock('@/api/client', () => client)

import { adminAPI } from './admin'

describe('admin product mapping API', () => {
  beforeEach(() => {
    client.api.post.mockReset()
  })

  it('posts the exact payload for binding an existing product source', async () => {
    client.api.post.mockResolvedValue({ data: { ok: true } })

    await adminAPI.bindExistingProductMapping({
      connection_id: 1,
      local_product_id: 15,
      upstream_product_id: 202,
      priority: 20,
    })

    expect(client.api.post).toHaveBeenCalledWith('/admin/product-mappings/bind-existing', {
      connection_id: 1,
      local_product_id: 15,
      upstream_product_id: 202,
      priority: 20,
    })
  })
})
