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

async function bookSlotAsGuest(
  guest: Page,
  typeId: string,
  topic: string,
): Promise<string> {
  await guest.goto(`/book/${typeId}`)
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
  if (topic !== '') {
    await guest.getByLabel('Тема разговора').fill(topic)
  }
  const created = guest.waitForResponse(
    (response) =>
      response.url().endsWith('/api/bookings') &&
      response.request().method() === 'POST',
  )
  await guest
    .getByRole('button', { name: 'Подтвердить бронирование' })
    .click()
  expect((await created).status()).toBe(201)
  return dateAndTime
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

test('owner sees the conversation topic only on the booking that has one', async ({
  page: owner,
  browser,
  baseURL,
}) => {
  await owner.goto('/owner')
  await createMeetingType(owner)

  const guestContext = await browser.newContext({ baseURL })
  try {
    const guest = await guestContext.newPage()
    const topic = 'Обсуждение стратегии тестирования нового API'
    // Edge spaces are trimmed on save, so the owner sees the bare topic.
    const withTopic = await bookSlotAsGuest(
      guest,
      'project-review',
      `  ${topic}  `,
    )

    // The success screen keeps its former look: no topic and no editing.
    await expect(
      guest.getByRole('heading', { name: 'Вы записаны' }),
    ).toBeVisible()
    await expect(guest.getByText(topic)).toHaveCount(0)
    await expect(guest.getByLabel('Тема разговора')).toHaveCount(0)

    const withoutTopic = await bookSlotAsGuest(guest, 'project-review', '')
    expect(withoutTopic).not.toBe(withTopic)

    const [listed] = await Promise.all([
      owner.waitForResponse('**/api/bookings'),
      owner.reload(),
    ])
    expect(listed.status()).toBe(200)

    const cards = upcoming(owner).getByRole('listitem')
    await expect(cards).toHaveCount(2)
    const withTopicCard = cards.filter({ hasText: withTopic })
    const withoutTopicCard = cards.filter({ hasText: withoutTopic })
    await expect(withTopicCard).toHaveCount(1)
    await expect(withoutTopicCard).toHaveCount(1)

    // The topic appears with its label on the matching card only.
    await expect(
      withTopicCard.getByText(`Тема разговора: ${topic}`),
    ).toBeVisible()
    await expect(upcoming(owner).getByText('Тема разговора')).toHaveCount(1)
    await expect(withoutTopicCard.getByText('Тема разговора')).toHaveCount(0)

    // Upcoming order by start is unchanged: the earlier booking is first.
    await expect(cards.first().filter({ hasText: withTopic })).toHaveCount(1)
    await expect(cards.last().filter({ hasText: withoutTopic })).toHaveCount(1)

    // The saved topic is not editable from the owner card.
    await expect(upcoming(owner).getByRole('textbox')).toHaveCount(0)
    await expect(upcoming(owner).getByRole('button')).toHaveCount(0)
  } finally {
    await guestContext.close()
  }
})

test('topic markup is shown to the owner as literal text', async ({
  page: owner,
  browser,
  baseURL,
}) => {
  await owner.goto('/owner')
  await createMeetingType(owner)

  const guestContext = await browser.newContext({ baseURL })
  try {
    const guest = await guestContext.newPage()
    await bookSlotAsGuest(guest, 'project-review', '<b>Тема</b> разговора')

    const [listed] = await Promise.all([
      owner.waitForResponse('**/api/bookings'),
      owner.reload(),
    ])
    expect(listed.status()).toBe(200)
    const section = upcoming(owner)
    const card = section.getByRole('listitem')
    await expect(card).toHaveCount(1)
    await expect(
      card.getByText('Тема разговора: <b>Тема</b> разговора'),
    ).toBeVisible()
    // Nothing inside the topic is interpreted as HTML.
    await expect(section.locator('b, img, script')).toHaveCount(0)
  } finally {
    await guestContext.close()
  }
})

test('old records without a topic keep their look and history stays unchanged', async ({
  page: owner,
  browser,
  baseURL,
}) => {
  // A booking written straight to the database without a topic, the way
  // records looked before the topic existed.
  const fixtureStart = new Date(Date.now() + 30 * 60 * 1000)
    .toISOString()
    .replace(/\.\d{3}Z$/, 'Z')
  loadFixture('past-bookings', {
    bookingType: 'intro',
    bookingStart: fixtureStart,
  })

  const guestContext = await browser.newContext({ baseURL })
  try {
    const guest = await guestContext.newPage()
    const topic = 'Обсуждение релиза'
    await bookSlotAsGuest(guest, 'intro', topic)

    await owner.goto('/owner')
    const section = upcoming(owner)
    const cards = section.getByRole('listitem')
    await expect(cards).toHaveCount(2)

    // The fixture booking starts earlier, so it is listed first, and the
    // old-style record without a topic shows no label at all.
    await expect(
      cards.first().getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()
    await expect(cards.first().getByText('Тема разговора')).toHaveCount(0)
    await expect(
      cards.nth(1).getByText(`Тема разговора: ${topic}`),
    ).toBeVisible()
    await expect(section.getByText('Тема разговора')).toHaveCount(1)

    // The saved topic is not editable from the owner card.
    await expect(section.getByRole('textbox')).toHaveCount(0)
    await expect(section.getByRole('button')).toHaveCount(0)

    // Past history from the same database keeps its former look.
    const past = owner.getByRole('region', { name: 'Прошедшие встречи' })
    const pastRows = past.getByRole('listitem')
    await expect(pastRows).toHaveCount(20)
    await expect(pastRows.first()).toContainText('2020-')
    await expect(past.getByText('Тема разговора')).toHaveCount(0)
  } finally {
    await guestContext.close()
  }
})
