import { expect, test } from '@playwright/test'
import { loadFixture } from '../fixtures.js'

test.describe('empty meeting type catalog', () => {
  test.beforeEach(() => {
    loadFixture('empty')
  })

  test('shows the empty state from the real API', async ({ page }) => {
    const responsePromise = page.waitForResponse(
      (response) =>
        response.url().endsWith('/api/meeting-types') &&
        response.request().method() === 'GET',
    )
    await page.goto('/book')
    const response = await responsePromise

    expect(response.status()).toBe(200)
    expect(response.url()).not.toContain('/api/api/')
    expect(await response.json()).toEqual({ items: [] })
    await expect(
      page.getByRole('heading', { name: 'Пока нет типов встреч' }),
    ).toBeVisible()
    await expect(
      page.getByText('Владелец ещё не опубликовал варианты встреч.'),
    ).toBeVisible()
  })
})

test.describe('filled meeting type catalog', () => {
  test.beforeEach(() => {
    loadFixture('catalog')
  })

  test('shows the fixture through the real application', async ({ page }) => {
    const responsePromise = page.waitForResponse(
      (response) =>
        response.url().endsWith('/api/meeting-types') &&
        response.request().method() === 'GET',
    )
    await page.goto('/book')
    const response = await responsePromise

    expect(response.status()).toBe(200)
    expect(response.url()).not.toContain('/api/api/')
    expect(await response.json()).toEqual({
      items: [
        {
          id: 'intro',
          name: 'Знакомство',
          description: '',
          durationMinutes: 30,
        },
      ],
    })
    await expect(
      page.getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()
    await expect(page.getByText('30 минут')).toBeVisible()
  })
})
