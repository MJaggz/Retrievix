import { describe, expect, it, vi } from 'vitest'
import { api, APIError } from './client'

describe('typed API client', () => {
  it('unwraps the documented data envelope', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({ data: { documents: [], page: 1, per_page: 20, has_more: false } }), { status: 200 })))
    await expect(api.listDocuments()).resolves.toEqual({ documents: [], page: 1, per_page: 20, has_more: false })
  })

  it('turns structured API errors into APIError', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({ error: { code: 'invalid_request', message: 'bad query' } }), { status: 400 })))
    await expect(api.search('')).rejects.toMatchObject<Partial<APIError>>({ status: 400, message: 'bad query' })
  })
})
