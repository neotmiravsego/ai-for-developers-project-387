import { expect, test } from '@playwright/test'
import { loadFixture } from '../fixtures.js'

test.describe('owner meeting type creation', () => {
  test.beforeEach(() => {
    loadFixture('empty')
  })

  test('creates a type visible in owner and guest catalogs', async ({
    page,
  }) => {
    await page.goto('/owner')

    await expect(page.getByText('Типов встреч пока нет.')).toBeVisible()

    await page.getByLabel('Идентификатор').fill('intro')
    await page.getByLabel('Название').fill('Знакомство')
    await page.getByLabel('Описание').fill('Короткий звонок')
    await page.getByLabel('Длительность, минут').fill('30')
    await page.getByRole('button', { name: 'Создать тип встречи' }).click()

    await expect(page.getByText('Тип встречи создан')).toBeVisible()
    await expect(
      page.getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()
    await expect(page.getByText('Короткий звонок')).toBeVisible()
    await expect(page.getByText('30 минут')).toBeVisible()
    await expect(page.getByLabel('Идентификатор')).toHaveValue('')

    await page.goto('/book')
    await expect(
      page.getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()
    await expect(page.getByText('Короткий звонок')).toBeVisible()
    await expect(page.getByText('30 минут')).toBeVisible()
  })

  test('describes the allowed duration range before submission', async ({
    page,
  }) => {
    await page.goto('/owner')

    const duration = page.getByLabel('Длительность, минут')
    const hint = 'От 15 до 480 минут с шагом 15 минут.'

    await expect(page.getByText(hint)).toBeVisible()
    await expect(duration).toHaveAccessibleDescription(hint)

    await duration.fill('20')

    await expect(page.getByText(hint)).toBeVisible()
    await expect(duration).toHaveAccessibleDescription(hint)
  })

  test('shows the duration hint together with a server 422 error', async ({
    page,
  }) => {
    const hint = 'От 15 до 480 минут с шагом 15 минут.'
    const serverError =
      'Длительность должна быть от 15 до 480 минут, кратна 15 и помещаться в рабочий день'

    await page.route('**/api/meeting-types', async (route) => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          status: 422,
          contentType: 'application/json',
          body: JSON.stringify({
            code: 'validation_failed',
            message: 'Ошибка валидации',
            fields: { durationMinutes: serverError },
          }),
        })
        return
      }
      await route.continue()
    })

    await page.goto('/owner')
    await page.getByLabel('Идентификатор').fill('intro')
    await page.getByLabel('Название').fill('Знакомство')
    await page.getByLabel('Длительность, минут').fill('30')
    await page.getByRole('button', { name: 'Создать тип встречи' }).click()

    await expect(page.getByText(hint, { exact: true })).toBeVisible()
    await expect(page.getByText(serverError, { exact: true })).toBeVisible()
    const duration = page.getByLabel('Длительность, минут')
    await expect(duration).toHaveAccessibleDescription(
      new RegExp(`${hint.replaceAll('.', '\\.')}[\\s\\S]*${serverError}`),
    )
  })

  test('accepts padded text at the Unicode code-point limits', async ({
    page,
  }) => {
    const name = '😀'.repeat(80)
    const description = '🚀'.repeat(500)
    await page.goto('/owner')
    await page.getByLabel('Идентификатор').fill('unicode')
    await page.getByLabel('Название').fill(` ${name} `)
    await page.getByLabel('Описание').fill(` ${description} `)
    await page.getByRole('button', { name: 'Создать тип встречи' }).click()
    await expect(page.getByText('Тип встречи создан')).toBeVisible()
    await expect(page.getByRole('heading', { name, exact: true })).toBeVisible()
    await expect(page.getByText(description, { exact: true })).toBeVisible()
  })
})

test.describe('owner meeting type conflict', () => {
  test.beforeEach(() => {
    loadFixture('catalog')
  })

  test('reports a duplicate id and keeps entered values', async ({ page }) => {
    await page.goto('/owner')
    await expect(
      page.getByRole('heading', { name: 'Знакомство' }),
    ).toBeVisible()

    await page.getByLabel('Идентификатор').fill('intro')
    await page.getByLabel('Название').fill('Другое знакомство')
    await page.getByLabel('Длительность, минут').fill('45')
    await page.getByRole('button', { name: 'Создать тип встречи' }).click()

    await expect(
      page.getByText('Тип встречи с таким идентификатором уже существует.'),
    ).toBeVisible()
    await expect(
      page.getByText('Используйте другой идентификатор.'),
    ).toBeVisible()
    await expect(page.getByLabel('Идентификатор')).toHaveValue('intro')
    await expect(page.getByLabel('Название')).toHaveValue('Другое знакомство')
    await expect(page.getByLabel('Длительность, минут')).toHaveValue('45')
  })
})
