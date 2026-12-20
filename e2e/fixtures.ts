import { execFileSync } from 'node:child_process'
import { resolve } from 'node:path'

export type FixtureName = 'empty' | 'catalog' | 'empty-window' | 'past-bookings'

type FixtureOptions = {
  bookingType?: string
  bookingStart?: string
}

export function loadFixture(
  fixture: FixtureName,
  options: FixtureOptions = {},
): void {
  const databasePath = process.env.E2E_DB_PATH
  if (!databasePath) {
    throw new Error('E2E_DB_PATH is required')
  }
  const args = [
    'run',
    './cmd/testfixture',
    '-db',
    databasePath,
    '-fixture',
    fixture,
  ]
  if (options.bookingType !== undefined || options.bookingStart !== undefined) {
    if (!options.bookingType || !options.bookingStart) {
      throw new Error('bookingType and bookingStart must be provided together')
    }
    args.push(
      '-booking-type',
      options.bookingType,
      '-booking-start',
      options.bookingStart,
    )
  }
  execFileSync('go', args, {
    cwd: resolve(import.meta.dirname, '../backend'),
    stdio: 'pipe',
  })
}
