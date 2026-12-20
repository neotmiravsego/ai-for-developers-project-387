import { expect, test, type Page } from '@playwright/test'
import { loadFixture } from '../fixtures.js'

async function createType(page: Page, id: string, name: string) {
  await page.goto('/owner')
  await page.getByLabel('Идентификатор').fill(id)
  await page.getByLabel('Название').fill(name)
  await page.getByLabel('Длительность, минут').fill('30')
  await page.getByRole('button', { name: 'Создать тип встречи' }).click()
  await expect(page.getByText('Тип встречи создан')).toBeVisible()
}

async function chooseDay(page: Page): Promise<string> {
  const days = page.locator('[data-date]:enabled')
  const day = days.nth(1)
  await day.click()
  const date = await day.getAttribute('data-date')
  if (!date) throw new Error('No date on day button')
  return date
}

function waitForBooking(page: Page) {
  return page.waitForResponse(
    (response) =>
      response.url().endsWith('/api/bookings') &&
      response.request().method() === 'POST',
  )
}

function confirmButton(page: Page) {
  return page.getByRole('button', { name: 'Подтвердить бронирование' })
}

test.beforeEach(() => {
  loadFixture('empty')
})

test('guest can change time, reload, and confirm a booking without a follow-up read', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book')
  await page.getByRole('link', { name: /Знакомство/ }).click()
  await chooseDay(page)
  await page.locator('[data-slot-start]').first().click()
  await expect(confirmButton(page)).toBeVisible({ timeout: 3000 })
  await page.getByRole('button', { name: 'Изменить время' }).click()
  await page.locator('[data-slot-start]').nth(1).click()
  await expect(confirmButton(page)).toBeVisible()
  await page.reload()
  await expect(page.locator('[data-slot-start]').first()).toBeVisible()
  await expect(confirmButton(page)).toHaveCount(0)

  const date = await chooseDay(page)
  const slot = page.locator('[data-slot-start]').nth(2)
  const timeLabel = await slot.innerText()
  await slot.click()
  await expect(page.getByText(timeLabel, { exact: false })).toBeVisible()

  const apiRequests: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname.startsWith('/api/'))
      apiRequests.push(request.method())
  })
  let release!: () => void
  const gate = new Promise<void>((resolve) => {
    release = resolve
  })
  await page.route('**/api/bookings', async (route) => {
    await gate
    await route.continue()
  })
  const response = waitForBooking(page)
  try {
    await confirmButton(page).click()
    await expect(confirmButton(page)).toBeDisabled()
  } finally {
    release()
  }
  expect((await response).status()).toBe(201)
  await expect(page.getByRole('heading', { name: 'Вы записаны' })).toBeVisible()
  await expect(page.getByText('Знакомство', { exact: true })).toBeVisible()
  const [year, month, day] = date.split('-')
  await expect(
    page.getByText(`${day}.${month}.${year} — ${timeLabel}`),
  ).toBeVisible()
  await expect(page.getByRole('link', { name: 'В каталог' })).toHaveAttribute(
    'href',
    '/book',
  )
  await expect(page.getByRole('link', { name: 'На главную' })).toHaveAttribute(
    'href',
    '/',
  )
  expect(apiRequests).toEqual(['POST'])
})

test('stale availability in another guest context gets 409 and refreshes across types', async ({
  page,
  browser,
  baseURL,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await createType(page, 'review', 'Разбор')
  const context = await browser.newContext({ baseURL })
  try {
    const other = await context.newPage()
    await Promise.all([page.goto('/book/intro'), other.goto('/book/review')])
    const date = await chooseDay(page)
    await other.locator(`[data-date="${date}"]`).click()
    const start = await page
      .locator('[data-slot-start]')
      .nth(2)
      .getAttribute('data-slot-start')
    const selector = `[data-slot-start="${start}"]`
    await page.locator(selector).click()
    await other.locator(selector).click()

    const success = waitForBooking(page)
    await confirmButton(page).click()
    expect((await success).status()).toBe(201)
    await expect(
      page.getByRole('heading', { name: 'Вы записаны' }),
    ).toBeVisible()

    const conflict = waitForBooking(other)
    const refreshed = other.waitForResponse(
      '**/api/meeting-types/review/availability',
    )
    await confirmButton(other).click()
    expect((await conflict).status()).toBe(409)
    expect((await refreshed).status()).toBe(200)
    await expect(other.getByRole('alert')).toHaveText(
      'Это время уже занято. Выберите другое.',
    )
    await other.locator(`[data-date="${date}"]`).click()
    await expect(other.locator('[data-slot-start]').first()).toBeVisible()
    await expect(other.locator(selector)).toHaveCount(0)
  } finally {
    await context.close()
  }
})

test('stale start returns to refreshed availability after a real 422', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book/intro')
  await chooseDay(page)
  await page.locator('[data-slot-start]').first().click()
  await page.route(
    '**/api/bookings',
    async (route) => {
      // Exercise the real validation response without changing the backend clock.
      await route.continue({
        postData: { meetingTypeId: 'intro', start: '2000-01-03T10:00:00Z' },
      })
    },
    { times: 1 },
  )
  const response = waitForBooking(page)
  const refreshed = page.waitForResponse(
    '**/api/meeting-types/intro/availability',
  )
  await confirmButton(page).click()
  expect((await response).status()).toBe(422)
  expect((await refreshed).status()).toBe(200)
  await expect(page.getByRole('alert')).toHaveText(
    'Выбранное время больше недоступно. Выберите другое.',
  )
  await expect(page.locator('[data-slot-start]').first()).toBeVisible()
  await expect(confirmButton(page)).toHaveCount(0)
})

test('failed network submission gives the guest control without retrying', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book/intro')
  await chooseDay(page)
  await page.locator('[data-slot-start]').first().click()
  let submissions = 0
  await page.route('**/api/bookings', async (route) => {
    submissions += 1
    await route.abort()
  })
  await confirmButton(page).click()
  await expect(page.getByRole('alert')).toContainText(
    'Не удалось подтвердить запись.',
  )
  await expect(confirmButton(page)).toBeEnabled()
  await page.getByRole('button', { name: 'Изменить время' }).click()
  await expect(page.locator('[data-slot-start]').first()).toBeVisible()
  expect(submissions).toBe(1)
})
