import type { DocumentPage, DocumentRecord, IndexStats, IngestInput, Metrics, SearchPage, Suggestion } from '../types'

const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? '/api/v1').replace(/\/$/, '')

export class APIError extends Error {
  status: number
  constructor(message: string, status: number) { super(message); this.name = 'APIError'; this.status = status }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, { ...init, headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) } })
  const payload = (await response.json().catch(() => null)) as { data?: T; error?: { message?: string } } | null
  if (!response.ok) throw new APIError(payload?.error?.message ?? `Request failed with status ${response.status}`, response.status)
  return payload?.data as T
}

export const api = {
  listDocuments: (page = 1, perPage = 20) => request<DocumentPage>(`/documents?page=${page}&per_page=${perPage}`),
  ingest: (input: IngestInput) => request<DocumentRecord>('/documents', { method: 'POST', body: JSON.stringify(input) }),
  getDocument: (id: string) => request<DocumentRecord>(`/documents/${encodeURIComponent(id)}`),
  deleteDocument: (id: string) => request<{ deleted: boolean }>(`/documents/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  search: (query: string, page = 1, perPage = 10) => request<SearchPage>(`/search?q=${encodeURIComponent(query)}&page=${page}&per_page=${perPage}`),
  autocomplete: (prefix: string, limit = 6) => request<Suggestion[]>(`/autocomplete?q=${encodeURIComponent(prefix)}&limit=${limit}`),
  stats: () => request<IndexStats>('/index/stats'),
  metrics: () => request<Metrics>('/metrics'),
}
