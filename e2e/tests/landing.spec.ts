import { expect, test } from '@playwright/test'
import { loadFixture } from '../fixtures.js'

test.beforeEach(() => {
  loadFixture('empty')
})

test('landing renders without API calls', async ({ page }) => {
  const apiRequests: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname.startsWith('/api/')) {
      apiRequests.push(request.url())
    }
  })

  await page.goto('/')

  await expect(
    page.getByRole('heading', { name: 'Календарь звонков', exact: true }),
  ).toBeVisible()
  const navigation = page.getByRole('navigation', {
    name: 'Основная навигация',
  })
  await expect(
    navigation.getByRole('link', { name: 'Записаться' }),
  ).toBeVisible()
  await expect(
    navigation.getByRole('link', { name: 'Панель владельца' }),
  ).toBeVisible()
  expect(apiRequests).toEqual([])
})
