import { defineConfig } from '@playwright/test';

// The user under test is chosen with SAUCE_USER (standard_user | problem_user | error_user)
const user = process.env.SAUCE_USER || 'standard_user';

export default defineConfig({
  testDir: './tests',
  timeout: 30_000,
  retries: 0,
  workers: 1,
  outputDir: `test-results/${user}`,
  reporter: [
    ['list'],
    ['html', { outputFolder: `reports/${user}`, open: 'never' }],
    ['json', { outputFile: `reports/${user}-results.json` }],
  ],
  use: {
    baseURL: 'https://www.saucedemo.com',
    headless: true,
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
});
