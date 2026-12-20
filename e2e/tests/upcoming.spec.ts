import { expect, test, type Page } from '@playwright/test'
import { loadFixture } from '../fixtures.js'

const meetingName = 'Обсуждение проекта'

function upcoming(page: Page) {
  return page.getByRole('region', { name: 'Предстоящие встречи' })
}

async function createMeetingType(page: Page) {
  await page.getByLabel('Идентификатор').fill('project-review')
  await page.getByLabel('Название').fill(meetingName)
  await page.getByLabel('Длительность, минут').fill('30')
  await page.getByRole('button', { name: 'Создать тип встречи' }).click()
  await expect(page.getByText('Тип встречи создан')).toBeVisible()
}

test.beforeEach(() => {
  loadFixture('empty')
})

test('owner publishes a meeting type and sees the booking made by a guest', async ({
  page: owner,
  browser,
  baseURL,
}) => {
  await owner.goto('/owner')
  await createMeetingType(owner)

  const guestContext = await browser.newContext({ baseURL })
  try {
    const guest = await guestContext.newPage()
    await guest.goto('/book')
    await guest.getByRole('link', { name: /Обсуждение проекта/ }).click()
    await guest
      .locator(
        '.day-list li:not(:first-child):not(:last-child) [data-date]:enabled',
      )
      .first()
      .click()
    const slot = guest.locator('[data-slot-start]').first()
    const start = await slot.getAttribute('data-slot-start')
    if (!start) throw new Error('No start on slot button')
    const [year, month, day] = start.slice(0, 10).split('-')
    const dateAndTime = `${day}.${month}.${year} — ${await slot.innerText()}`
    await slot.click()

    const created = guest.waitForResponse(
      (response) =>
        response.url().endsWith('/api/bookings') &&
        response.request().method() === 'POST',
    )
    await guest
      .getByRole('button', { name: 'Подтвердить бронирование' })
      .click()
    expect((await created).status()).toBe(201)
    await expect(
      guest.getByRole('heading', { name: 'Вы записаны' }),
    ).toBeVisible()

    const [listed] = await Promise.all([
      owner.waitForResponse('**/api/bookings'),
      owner.reload(),
    ])
    expect(listed.status()).toBe(200)
    const entry = upcoming(owner).getByRole('listitem')
    await expect(
      entry.getByRole('heading', { name: meetingName }),
    ).toBeVisible()
    await expect(entry.getByText(dateAndTime)).toBeVisible()
  } finally {
    await guestContext.close()
  }
})

test('upcoming failure leaves the catalog and form usable and can be retried', async ({
  page,
}) => {
  let release!: () => void
  const gate = new Promise<void>((resolve) => {
    release = resolve
  })
  await page.route('**/api/bookings', async (route) => {
    await gate
    await route.abort()
  })

  await page.goto('/owner')
  const section = upcoming(page)
  try {
    await expect(section.getByRole('status')).toContainText('Загружаем')
    await expect(page.getByText('Типов встреч пока нет.')).toBeVisible()
  } finally {
    release()
  }
  await expect(section.getByRole('alert')).toBeVisible()
  await createMeetingType(page)
  await expect(
    page.getByRole('region', { name: 'Типы встреч' }).getByText(meetingName),
  ).toBeVisible()
  await expect(section.getByRole('alert')).toBeVisible()

  await page.unroute('**/api/bookings')
  await section.getByRole('button', { name: 'Повторить' }).click()
  await expect(section.getByText('Предстоящих встреч пока нет')).toBeVisible()
  await expect(section.getByRole('alert')).toHaveCount(0)
})
