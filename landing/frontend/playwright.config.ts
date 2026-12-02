import { fileURLToPath } from 'node:url'

import { defineConfig, devices } from '@playwright/test'

export const BASE_URL = 'http://127.0.0.1:5175'
const BACKEND_URL = 'http://127.0.0.1:8082'

export default defineConfig({
  testDir: './e2e',
  // Tanpa database, tapi rate limit /go per IP dipakai bersama, jadi tetap berurutan.
  fullyParallel: false,
  workers: 1,
  forbidOnly: true,
  retries: 0,
  timeout: 60_000,
  reporter: [['list'], ['html', { open: 'never', outputFolder: 'playwright-report' }]],
  outputDir: 'test-results',
  use: {
    ...devices['Desktop Chrome'],
    baseURL: BASE_URL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    {
      command: 'go run ./cmd/server',
      cwd: '../backend',
      url: `${BACKEND_URL}/api/health`,
      // Port terpakai berarti backend dev dengan katalog asli. Jangan dipakai ulang.
      reuseExistingServer: false,
      timeout: 180_000,
      stdout: 'ignore',
      stderr: 'pipe',
      env: {
        APP_ENV: 'development',
        HTTP_ADDR: '127.0.0.1:8082',
        // Katalog uji: sebagian produk punya link, rundown terisi dua baris.
        CATALOG_PATH: fileURLToPath(new URL('./e2e/fixtures/catalog.json', import.meta.url)),
        TRUSTED_PROXIES: '',
      },
    },
    {
      command: 'npx vite',
      url: BASE_URL,
      reuseExistingServer: false,
      timeout: 120_000,
      stdout: 'ignore',
    },
  ],
})
