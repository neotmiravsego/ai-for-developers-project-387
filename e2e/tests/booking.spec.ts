import { expect, test, type Page } from '@playwright/test'
import type {
  ApiError,
  Booking,
  BookingList,
} from '../../frontend/src/api/generated/types.gen.js'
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

test('guest can set an optional conversation topic on the confirmation step', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book')
  await page.getByRole('link', { name: /Знакомство/ }).click()
  await chooseDay(page)

  // The topic field appears only after a slot is chosen.
  await expect(page.getByLabel('Тема разговора')).toHaveCount(0)
  await page.locator('[data-slot-start]').first().click()
  const topicField = page.getByLabel('Тема разговора')
  await expect(topicField).toBeVisible()
  await expect(topicField).toHaveValue('')
  await expect(topicField).toHaveAccessibleDescription(
    'Необязательно, до 200 символов.',
  )

  // Going back to slot selection removes the field again.
  await page.getByRole('button', { name: 'Изменить время' }).click()
  await expect(page.getByLabel('Тема разговора')).toHaveCount(0)

  await page.locator('[data-slot-start]').nth(1).click()
  await expect(topicField).toBeVisible()

  // The spec example with edge spaces: the topic is stored trimmed.
  const expectedTopic = 'Обсуждение стратегии тестирования нового API'
  await topicField.fill(`  ${expectedTopic}  `)
  const response = waitForBooking(page)
  await confirmButton(page).click()
  const booked = await response
  expect(booked.status()).toBe(201)
  const body = (await booked.json()) as Booking
  expect(body.topic).toBe(expectedTopic)

  // The success screen stays as before: no topic and no editing controls.
  await expect(page.getByRole('heading', { name: 'Вы записаны' })).toBeVisible()
  await expect(page.getByText('Знакомство', { exact: true })).toBeVisible()
  await expect(page.getByText(expectedTopic)).toHaveCount(0)
  await expect(page.getByLabel('Тема разговора')).toHaveCount(0)
  await expect(page.getByRole('textbox')).toHaveCount(0)
  await expect(page.getByRole('button')).toHaveCount(0)
})

test('guest can book without a topic, and a whitespace-only topic means none', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book/intro')
  await chooseDay(page)

  // An untouched field books exactly as before.
  await page.locator('[data-slot-start]').first().click()
  const empty = waitForBooking(page)
  await confirmButton(page).click()
  const emptyResponse = await empty
  expect(emptyResponse.status()).toBe(201)
  const emptyBody = (await emptyResponse.json()) as Booking
  expect(emptyBody.topic).toBe(null)

  // A whitespace-only topic is treated as no topic.
  await page.goto('/book/intro')
  await chooseDay(page)
  await page.locator('[data-slot-start]').nth(1).click()
  await page.getByLabel('Тема разговора').fill('   ')
  const spaces = waitForBooking(page)
  await confirmButton(page).click()
  const spacesResponse = await spaces
  expect(spacesResponse.status()).toBe(201)
  const spacesBody = (await spacesResponse.json()) as Booking
  expect(spacesBody.topic).toBe(null)

  await expect(page.getByRole('heading', { name: 'Вы записаны' })).toBeVisible()
  await expect(page.getByRole('button')).toHaveCount(0)
})

test('a 201-character topic gets a field error without a booking', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book/intro')
  await chooseDay(page)
  const slotButton = page.locator('[data-slot-start]').first()
  const slotStart = await slotButton.getAttribute('data-slot-start')
  if (!slotStart) throw new Error('No start on slot button')
  await slotButton.click()

  const topicField = page.getByLabel('Тема разговора')
  await topicField.fill('ё'.repeat(201))
  const rejected = waitForBooking(page)
  await confirmButton(page).click()
  const rejectedResponse = await rejected
  expect(rejectedResponse.status()).toBe(422)
  const errorBody = (await rejectedResponse.json()) as ApiError
  expect(errorBody.code).toBe('validation_failed')
  expect(errorBody.fields?.topic).toBe(
    'Тема должна содержать не более 200 символов',
  )

  // The guest stays on the confirmation step with the field error.
  await expect(
    page.getByText('Тема должна содержать не более 200 символов', {
      exact: true,
    }),
  ).toBeVisible()
  await expect(topicField).toHaveAccessibleDescription(
    /Необязательно, до 200 символов\.[\s\S]*Тема должна содержать не более 200 символов/,
  )
  await expect(topicField).toHaveValue('ё'.repeat(201))
  await expect(confirmButton(page)).toBeEnabled()

  // No booking was created: a fresh availability response still has the slot.
  await page.reload()
  await chooseDay(page)
  await expect(page.locator(`[data-slot-start="${slotStart}"]`)).toBeVisible()
  await page.locator(`[data-slot-start="${slotStart}"]`).click()

  // Edge spaces are trimmed before the limit check, so 200 characters pass.
  await topicField.fill(`  ${'ё'.repeat(200)}  `)
  const accepted = waitForBooking(page)
  await confirmButton(page).click()
  const acceptedResponse = await accepted
  expect(acceptedResponse.status()).toBe(201)
  const acceptedBody = (await acceptedResponse.json()) as Booking
  expect(acceptedBody.topic).toBe('ё'.repeat(200))
  await expect(page.getByRole('heading', { name: 'Вы записаны' })).toBeVisible()
})

test('a taken slot keeps the 409 flow when the guest typed a topic', async ({
  page,
  browser,
  baseURL,
}) => {
  await createType(page, 'intro', 'Знакомство')
  const context = await browser.newContext({ baseURL })
  try {
    const other = await context.newPage()
    await Promise.all([page.goto('/book/intro'), other.goto('/book/intro')])
    const date = await chooseDay(page)
    await other.locator(`[data-date="${date}"]`).click()
    const start = await page
      .locator('[data-slot-start]')
      .nth(2)
      .getAttribute('data-slot-start')
    if (!start) throw new Error('No start on slot button')
    const selector = `[data-slot-start="${start}"]`
    await page.locator(selector).click()
    await other.locator(selector).click()

    const keptTopic = 'Обсуждение релиза'
    await page.getByLabel('Тема разговора').fill(keptTopic)
    const success = waitForBooking(page)
    await confirmButton(page).click()
    const successResponse = await success
    expect(successResponse.status()).toBe(201)
    const successBody = (await successResponse.json()) as Booking
    expect(successBody.topic).toBe(keptTopic)

    await other.getByLabel('Тема разговора').fill('Опоздавший вопрос')
    const conflict = waitForBooking(other)
    const refreshed = other.waitForResponse(
      '**/api/meeting-types/intro/availability',
    )
    await confirmButton(other).click()
    const conflictResponse = await conflict
    expect(conflictResponse.status()).toBe(409)
    const conflictBody = (await conflictResponse.json()) as ApiError
    expect(conflictBody.code).toBe('slot_taken')
    expect((await refreshed).status()).toBe(200)
    await expect(other.getByRole('alert')).toHaveText(
      'Это время уже занято. Выберите другое.',
    )

    // The taken slot disappears after the refresh.
    await other.locator(`[data-date="${date}"]`).click()
    await expect(other.locator(selector)).toHaveCount(0)

    // No second booking exists; the first one keeps its topic.
    const upcoming = other.waitForResponse(
      (response) =>
        response.url().endsWith('/api/bookings') &&
        response.request().method() === 'GET',
    )
    await other.goto('/owner')
    const upcomingResponse = await upcoming
    expect(upcomingResponse.status()).toBe(200)
    const upcomingBody = (await upcomingResponse.json()) as BookingList
    expect(upcomingBody.items).toHaveLength(1)
    expect(upcomingBody.items[0]?.topic).toBe(keptTopic)
  } finally {
    await context.close()
  }
})

test('guest corrects the topic after 422 without reloading', async ({
  page,
}) => {
  await createType(page, 'intro', 'Знакомство')
  await page.goto('/book/intro')
  await chooseDay(page)
  const slot = page.locator('[data-slot-start]').first()
  const start = await slot.getAttribute('data-slot-start')
  if (!start) throw new Error('No start on slot button')
  await slot.click()

  const field = page.getByLabel('Тема разговора')
  await field.fill('ё'.repeat(201))
  const rejected = waitForBooking(page)
  await confirmButton(page).click()
  expect((await rejected).status()).toBe(422)
  await expect(
    page.getByRole('heading', { name: 'Подтверждение бронирования' }),
  ).toBeVisible()
  await expect(
    page.getByText('Тема должна содержать не более 200 символов', {
      exact: true,
    }),
  ).toBeVisible()
  await expect(field).toHaveAttribute('aria-invalid', 'true')
  await expect(field).toHaveValue('ё'.repeat(201))

  await field.fill('Новая тема')
  await expect(field).not.toHaveAttribute('aria-invalid', 'true')
  await expect(
    page.getByText('Тема должна содержать не более 200 символов', {
      exact: true,
    }),
  ).toHaveCount(0)
  await expect(field).toHaveAccessibleDescription(
    'Необязательно, до 200 символов.',
  )

  const accepted = waitForBooking(page)
  await confirmButton(page).click()
  const response = await accepted
  expect(response.status()).toBe(201)
  expect(await response.json()).toMatchObject({ start, topic: 'Новая тема' })
  await expect(page.getByRole('heading', { name: 'Вы записаны' })).toBeVisible()
})
