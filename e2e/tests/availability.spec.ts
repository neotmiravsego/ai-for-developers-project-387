import { expect, test } from '@playwright/test'
import type {
  AvailabilityDay,
  AvailabilityResponse,
} from '../../frontend/src/api/generated/types.gen.js'
import { loadFixture } from '../fixtures.js'

function findAvailableDay(
  days: AvailabilityDay[],
  index: number,
): AvailabilityDay {
  const availableDays = days.filter((day) => day.slots.length > 0)
  if (availableDays.length === 0) {
    throw new Error('availability response has no days with slots')
  }
  return availableDays[Math.min(index, availableDays.length - 1)]
}

test.describe('guest availability with device timezone conversion guard', () => {
  test.use({ timezoneId: 'America/New_York' })

  test.beforeEach(() => {
    loadFixture('catalog')
  })

  test('opens a meeting type and shows all fourteen days without browser conversion', async ({
    page,
  }) => {
    await page.goto('/book')
    await expect(
      page.getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()

    const availabilityPromise = page.waitForResponse(
      (response) =>
        response.url().endsWith('/api/meeting-types/intro/availability') &&
        response.request().method() === 'GET',
    )
    await page.getByRole('link', { name: /Знакомство/ }).click()
    const response = await availabilityPromise

    expect(response.status()).toBe(200)
    expect(response.url()).not.toContain('/api/api/')
    const body = (await response.json()) as AvailabilityResponse
    expect(body.days).toHaveLength(14)

    await expect(page.locator('[data-date]')).toHaveCount(14)
    for (const day of body.days) {
      const dayButton = page.locator(`[data-date="${day.date}"]`)
      if (day.slots.length === 0) {
        await expect(dayButton).toBeDisabled()
      } else {
        await expect(dayButton).toBeEnabled()
      }
    }

    const chosenDay = findAvailableDay(body.days, 1)
    await page.locator(`[data-date="${chosenDay.date}"]`).click()
    const chosenSlot = chosenDay.slots[0]
    const slotButton = page.locator(`[data-slot-start="${chosenSlot.start}"]`)
    await expect(slotButton).toBeVisible()

    const startTime = chosenSlot.start.slice(11, 16)
    const startOffset = chosenSlot.start.slice(19)
    const slotText = await slotButton.innerText()
    expect(slotText).toContain(startTime)
    expect(slotText).toContain(`UTC${startOffset}`)
    expect(slotText).not.toContain('UTC-05:00')

    const convertedTime = new Intl.DateTimeFormat('en-GB', {
      timeZone: 'America/New_York',
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }).format(new Date(chosenSlot.start))
    expect(slotText).not.toContain(convertedTime)
  })

  test('shows an unknown meeting type state with a link to the catalog', async ({
    page,
  }) => {
    const availabilityPromise = page.waitForResponse(
      (response) =>
        response.url().endsWith('/api/meeting-types/unknown/availability') &&
        response.request().method() === 'GET',
    )
    await page.goto('/book/unknown')
    const response = await availabilityPromise

    expect(response.status()).toBe(404)
    expect(await response.json()).toMatchObject({
      code: 'meeting_type_not_found',
    })
    await expect(
      page.getByRole('heading', { name: 'Такого типа встреч нет' }),
    ).toBeVisible()
    const catalogLink = page.getByRole('link', { name: 'В каталог' })
    await expect(catalogLink).toBeVisible()
    await catalogLink.click()
    await expect(page).toHaveURL(/\/book$/)
    await expect(
      page.getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()
  })
})

test.describe('guest availability with fixture occupancy', () => {
  test.beforeEach(() => {
    loadFixture('catalog')
  })

  test('hides a slot occupied by a fixture booking after reload', async ({
    page,
  }) => {
    const availabilityPath = '/api/meeting-types/intro/availability'
    const initialPromise = page.waitForResponse(
      (response) =>
        response.url().endsWith(availabilityPath) &&
        response.request().method() === 'GET',
    )
    await page.goto('/book/intro')
    const initialResponse = await initialPromise
    expect(initialResponse.status()).toBe(200)
    const initialBody = (await initialResponse.json()) as AvailabilityResponse

    const chosenDay = findAvailableDay(initialBody.days, 1)
    const slots = chosenDay.slots
    const chosenSlot = slots[Math.min(2, slots.length - 1)]

    loadFixture('catalog', {
      bookingType: 'intro',
      bookingStart: chosenSlot.start,
    })

    // A response from the old document can still arrive during reload.
    const refreshedRequestPromise = page
      .waitForEvent('framenavigated', (frame) => frame === page.mainFrame())
      .then(() =>
        page.waitForRequest(
          (request) =>
            request.url().endsWith(availabilityPath) &&
            request.method() === 'GET',
        ),
      )
    await page.reload()
    const refreshedRequest = await refreshedRequestPromise
    const refreshedResponse = await refreshedRequest.response()
    if (!refreshedResponse) {
      throw new Error('reloaded availability request received no response')
    }
    expect(refreshedResponse.status()).toBe(200)
    const refreshedBody =
      (await refreshedResponse.json()) as AvailabilityResponse

    const refreshedDay = refreshedBody.days.find(
      (day) => day.date === chosenDay.date,
    )
    expect(refreshedDay).toBeDefined()
    expect(
      refreshedDay?.slots.some((slot) => slot.start === chosenSlot.start),
    ).toBe(false)

    await page.locator(`[data-date="${chosenDay.date}"]`).click()
    await expect(
      page.locator(`[data-slot-start="${chosenSlot.start}"]`),
    ).toHaveCount(0)
  })
})

test.describe('empty availability window', () => {
  test.beforeEach(() => {
    loadFixture('empty-window')
  })

  test('shows a clear message when the whole window has no slots', async ({
    page,
  }) => {
    const availabilityPromise = page.waitForResponse(
      (response) =>
        response.url().endsWith('/api/meeting-types/intro/availability') &&
        response.request().method() === 'GET',
    )
    await page.goto('/book/intro')
    const response = await availabilityPromise

    expect(response.status()).toBe(200)
    const body = (await response.json()) as AvailabilityResponse
    expect(body.days).toHaveLength(14)
    for (const day of body.days) {
      expect(day.slots).toEqual([])
    }
    await expect(page.locator('[data-date]')).toHaveCount(14)
    await expect(
      page.getByText('В ближайшие 14 дней нет свободного времени.'),
    ).toBeVisible()
  })
})
