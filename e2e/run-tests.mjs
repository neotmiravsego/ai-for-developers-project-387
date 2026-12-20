import { execFileSync, spawnSync } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const packageDirectory = dirname(fileURLToPath(import.meta.url))
const runDirectory = mkdtempSync(join(tmpdir(), 'calendar-e2e-'))
const executable = process.platform === 'win32' ? 'npx.cmd' : 'npx'

try {
  const databasePath = join(runDirectory, 'calendar.db')
  const env = {
    ...process.env,
    E2E_DB_PATH: databasePath,
    E2E_RUN_TOKEN: randomBytes(32).toString('hex'),
    SCHEDULE_TZ: 'Europe/Moscow',
    WORK_START: '09:00',
    WORK_END: '18:00',
    WORK_DAYS: 'mon,tue,wed,thu,fri',
  }
  execFileSync(
    'go',
    ['run', './cmd/testfixture', '-prepare', '-db', databasePath],
    {
      cwd: join(packageDirectory, '../backend'),
      env,
      stdio: 'inherit',
    },
  )
  const result = spawnSync(
    executable,
    ['playwright', 'test', ...process.argv.slice(2)],
    {
      cwd: packageDirectory,
      env,
      stdio: 'inherit',
    },
  )
  if (result.error) {
    throw result.error
  }
  process.exitCode = result.status ?? 1
} finally {
  rmSync(runDirectory, { recursive: true, force: true })
}
