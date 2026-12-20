import { expect, test } from '@playwright/test'
import { loadFixture } from '../fixtures.js'

const endpoint = '/api/bookings/past'
const moreRequest = /\/api\/bookings\/past\?cursor=/

test.use({ timezoneId: 'America/New_York' })

test('Owner appends past bookings and can retry a failed page without losing rows', async ({
  page,
}) => {
  loadFixture('past-bookings')
  const firstPage = page.waitForResponse(
    (response) => new URL(response.url()).pathname === endpoint,
  )
  await page.goto('/owner')
  expect((await firstPage).status()).toBe(200)
  const past = page.getByRole('region', { name: 'Прошедшие встречи' })
  const rows = past.getByRole('listitem')
  const more = past.getByRole('button', { name: 'Показать ещё' })
  await expect(rows).toHaveCount(20)
  await expect(rows.first()).toContainText('2020-01-21')
  await expect(rows.first()).toContainText('13:00')
  await expect(rows.first()).toContainText('UTC+03:00')
  await expect(rows.last()).toContainText('2020-01-02')
  const firstRows = await rows.allTextContents()

  let releaseFailure = () => {}
  const holdFailure = new Promise<void>((resolve) => {
    releaseFailure = resolve
  })
  await page.route(
    moreRequest,
    async (route) => {
      await holdFailure
      await route.abort()
    },
    { times: 1 },
  )
  try {
    await more.click()
    await expect(more).toBeDisabled()
    await expect(rows).toHaveCount(20)
  } finally {
    releaseFailure()
  }
  await expect(past.getByRole('alert')).toContainText('Не удалось загрузить')
  await expect(more).toBeEnabled()
  expect(await rows.allTextContents()).toEqual(firstRows)

  const nextPage = page.waitForResponse(moreRequest)
  await more.click()
  expect((await nextPage).status()).toBe(200)
  await expect(rows).toHaveCount(21)
  expect((await rows.allTextContents()).slice(0, 20)).toEqual(firstRows)
  await expect(rows.last()).toContainText('2020-01-01')
  await expect(more).toHaveCount(0)
  await expect(past.getByRole('alert')).toHaveCount(0)
})

test('Owner can create a meeting type while history is unavailable, then retry an empty history', async ({
  page,
}) => {
  loadFixture('empty')
  await page.route(`**${endpoint}`, (route) => route.abort())
  await page.goto('/owner')
  const past = page.getByRole('region', { name: 'Прошедшие встречи' })
  await expect(past.getByRole('alert')).toContainText('Не удалось загрузить')
  await page.getByLabel('Идентификатор').fill('independent')
  await page.getByLabel('Название').fill('Независимая секция')
  await page.getByRole('button', { name: 'Создать тип встречи' }).click()
  await expect(page.getByText('Тип встречи создан')).toBeVisible()
  await expect(
    page.getByRole('heading', { name: 'Независимая секция' }),
  ).toBeVisible()
  await expect(past.getByRole('alert')).toBeVisible()

  await page.unroute(`**${endpoint}`)
  await past.getByRole('button', { name: 'Повторить' }).click()
  await expect(past.getByText('Прошедших встреч пока нет')).toBeVisible()
  await expect(past.getByRole('button', { name: 'Показать ещё' })).toHaveCount(
    0,
  )
})
