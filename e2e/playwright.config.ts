import { defineConfig } from '@playwright/test'

const backendPort = 18080
const frontendPort = 15173
const databasePath = process.env.E2E_DB_PATH

if (!databasePath) {
  throw new Error('E2E_DB_PATH is required; start tests with npm test.')
}

export default defineConfig({
  testDir: './tests',
  outputDir: './test-results',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: 'list',
  use: {
    baseURL: `http://127.0.0.1:${frontendPort}`,
    browserName: 'chromium',
    channel: 'chromium',
    headless: true,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    video: 'off',
  },
  webServer: [
    {
      name: 'Go backend',
      command: 'cd ../backend && go run ./cmd/server',
      env: { PORT: String(backendPort), DB_PATH: databasePath },
      url: `http://127.0.0.1:${backendPort}/api/health`,
      timeout: 120_000,
      reuseExistingServer: false,
      stdout: 'pipe',
      stderr: 'pipe',
    },
    {
      name: 'Vite frontend',
      command: `cd ../frontend && VITE_API_TARGET=http://127.0.0.1:${backendPort} npm run dev -- --host 127.0.0.1 --port ${frontendPort} --strictPort`,
      url: `http://127.0.0.1:${frontendPort}`,
      timeout: 120_000,
      reuseExistingServer: false,
      stdout: 'pipe',
      stderr: 'pipe',
    },
  ],
})
