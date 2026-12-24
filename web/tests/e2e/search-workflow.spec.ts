import { expect, test } from '@playwright/test'

test('ingests a document and searches it through the live backend', async ({ page }) => {
  const uniqueText = `playwright retrievix workflow ${Date.now()}`
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Find signal in every document.' })).toBeVisible()

  await page.getByLabel('Title').fill('Playwright workflow document')
  await page.getByLabel('Content').fill(uniqueText)
  await page.getByRole('button', { name: 'Add to index' }).click()
  await expect(page.getByRole('heading', { name: 'Playwright workflow document' }).first()).toBeVisible()
  await page.getByRole('button', { name: 'Close preview' }).click()

  await page.getByRole('button', { name: 'Search', exact: true }).first().click()
  await page.getByLabel('Search documents').fill(uniqueText)
  await page.getByRole('button', { name: 'Search', exact: true }).last().click()
  await expect(page.getByRole('heading', { name: 'Playwright workflow document' }).first()).toBeVisible()
  await expect(page.locator('mark').first()).toBeVisible()
})
