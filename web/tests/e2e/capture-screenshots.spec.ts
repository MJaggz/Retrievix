import { expect, request, test } from '@playwright/test'
import type { APIRequestContext } from '@playwright/test'

const screenshotDirectory = '../docs/screenshots'
const apiBase = 'http://127.0.0.1:8080/api/v1'

const demoDocuments = [
  {
    title: 'Concurrency Playbook',
    body: 'A practical guide to bounded worker pools, goroutines, channels, cancellation, and safe concurrent document ingestion.',
    format: 'md',
  },
  {
    title: 'Search Relevance Notes',
    body: 'BM25 balances term frequency, inverse document frequency, and document length normalization for relevant ranking.',
    format: 'md',
  },
  {
    title: 'Indexing Architecture Brief',
    body: 'The inverted index maps normalized terms to posting lists with frequencies, document IDs, and token positions.',
    format: 'txt',
  },
  {
    title: 'Persistence and Recovery Guide',
    body: 'SQLite stores document metadata while atomic index snapshots support restart recovery and deterministic updates.',
    format: 'md',
  },
]

test.describe.configure({ mode: 'serial' })

test('capture the Retrievix visual showcase @screenshot', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  const api = await request.newContext()
  await seedDemoDocuments(api)
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Find signal in every document.' })).toBeVisible()

  await page.screenshot({ path: `${screenshotDirectory}/01-search-interface.png`, fullPage: true })

  await page.getByLabel('Search documents').fill('concurrent')
  await page.getByRole('button', { name: 'Search', exact: true }).last().click()
  await expect(page.getByRole('heading', { name: 'Concurrency Playbook' })).toBeVisible()
  await expect(page.locator('mark').first()).toBeVisible()
  await page.screenshot({ path: `${screenshotDirectory}/02-ranked-search-results.png`, fullPage: true })

  await page.getByRole('button', { name: 'Documents', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Document management' })).toBeVisible()
  await page.screenshot({ path: `${screenshotDirectory}/03-document-upload-interface.png`, fullPage: true })

  await page.getByLabel('Title').fill('Demo Operations Checklist')
  await page.getByLabel('Content').fill('Operational checklist for monitoring search latency, ingestion throughput, and index health.')
  await page.getByRole('button', { name: 'Add to index' }).click()
  await expect(page.getByRole('heading', { name: 'Demo Operations Checklist' }).first()).toBeVisible()
  await page.getByRole('button', { name: 'Close preview' }).click()
  await page.screenshot({ path: `${screenshotDirectory}/04-document-management.png`, fullPage: true })

  await page.getByRole('button', { name: 'Search', exact: true }).first().click()
  await page.getByLabel('Search documents').fill('search')
  await page.getByRole('button', { name: 'Search', exact: true }).last().click()
  await expect(page.getByRole('heading', { name: 'Ranked results' })).toBeVisible()
  await page.screenshot({ path: `${screenshotDirectory}/05-performance-analytics.png`, fullPage: true })
  await api.dispose()
})

async function seedDemoDocuments(api: APIRequestContext) {
  for (const document of demoDocuments) {
    const response = await api.post(`${apiBase}/documents`, { data: document })
    expect(response.ok()).toBeTruthy()
  }
}
