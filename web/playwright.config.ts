import { defineConfig, devices } from '@playwright/test'

const screenshotDatabase = process.env.RETRIEVIX_PLAYWRIGHT_DB || '/tmp/retrievix-playwright.db'
const screenshotIndex = process.env.RETRIEVIX_PLAYWRIGHT_INDEX || '/tmp/retrievix-playwright-index.json'

export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: true,
  reporter: 'list',
  use: { baseURL: 'http://127.0.0.1:4173', trace: 'on-first-retry', ...devices['Desktop Chrome'] },
  webServer: [
    {
      command: 'go run ./cmd/retrievix',
      cwd: '..',
      url: 'http://127.0.0.1:8080/api/v1/health',
      timeout: 120_000,
      reuseExistingServer: !process.env.CI,
      env: { RETRIEVIX_DATABASE_PATH: screenshotDatabase, RETRIEVIX_INDEX_PATH: screenshotIndex },
    },
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 4173',
      url: 'http://127.0.0.1:4173',
      timeout: 120_000,
      reuseExistingServer: !process.env.CI,
    },
  ],
})
