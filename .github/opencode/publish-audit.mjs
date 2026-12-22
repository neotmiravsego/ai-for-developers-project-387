import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'

const env = process.env
const repo = env.GITHUB_REPOSITORY
const base = `${env.GITHUB_SERVER_URL}/${repo}`
const run = `${base}/actions/runs/${env.GITHUB_RUN_ID}/attempts/${env.GITHUB_RUN_ATTEMPT}`
const training =
  env.GITHUB_EVENT_NAME === 'workflow_dispatch' && env.TRAINING === 'true'
const journalMarker = '<!-- calendar-audit:journal:v1 -->'
const report = (name) =>
  readFileSync(`${env.RUNNER_TEMP}/reports/${name}`, 'utf8')
const meta = JSON.parse(report('metadata.json'))
if (
  env.GITHUB_REF !== 'refs/heads/main' ||
  !['schedule', 'workflow_dispatch'].includes(env.GITHUB_EVENT_NAME) ||
  meta.status !== 'complete' ||
  meta.sha !== env.GITHUB_SHA ||
  meta.url !== run ||
  meta.event !== env.GITHUB_EVENT_NAME ||
  meta.training !== training
)
  throw new Error('Отчёт не соответствует текущему запуску из main')

const answer = JSON.parse(report('agent.json'))
if (answer.status !== 'complete' || (answer.training !== null) !== training)
  throw new Error('Отчёт неполный или режим проверки изменился')

function gh(args, input) {
  return execFileSync('gh', args, {
    input,
    encoding: 'utf8',
    maxBuffer: 32 * 1024 * 1024,
  }).trim()
}

function list(endpoint) {
  const pages = JSON.parse(
    gh(['api', '--paginate', '--slurp', `repos/${repo}/${endpoint}`]),
  )
  if (!Array.isArray(pages) || !pages.length || !pages.every(Array.isArray))
    throw new Error('Не удалось получить все страницы GitHub')
  const rows = pages.flat()
  if (
    rows.some(
      (row) =>
        !row.user?.login || (row.body !== null && typeof row.body !== 'string'),
    )
  )
    throw new Error('Неполные данные GitHub')
  return rows
}

function create(title, body) {
  const url = gh(
    ['issue', 'create', '--repo', repo, '--title', title, '--body-file', '-'],
    body,
  )
  const number = Number(url.split('/').pop())
  if (
    !Number.isSafeInteger(number) ||
    number < 1 ||
    url !== `${base}/issues/${number}`
  )
    throw new Error('GitHub не вернул ссылку на созданную задачу')
  return number
}

const digest = (data) =>
  createHash('sha256').update(JSON.stringify(data)).digest('hex')
const isBot = (row) => row.user.login === 'github-actions[bot]'
const starts = (row, marker) => isBot(row) && row.body?.startsWith(marker)
// Keep untrusted prose on a single line. Only the template supplies links and markers.
const plain = (value) =>
  value
    .replace(/\s+/gu, ' ')
    .trim()
    .replaceAll('@', '＠')
    .replaceAll('#', '＃')
    .replace(/[\\`*_[\]<>~|]/gu, '\\$&')

const issues = list('issues?state=all&per_page=100').filter(
  (row) => !row.pull_request,
)
if (
  issues.some(
    (row) =>
      !Number.isSafeInteger(row.number) ||
      row.number < 1 ||
      !['open', 'closed'].includes(row.state),
  )
)
  throw new Error('Неполный индекс задач')
const journals = issues.filter((row) => starts(row, journalMarker))
if (journals.length > 1 || journals[0]?.state === 'closed')
  throw new Error('Проверьте журнал аудита. Нужен один открытый журнал')
const journal = journals[0]?.number
const resultPrefix = `<!-- calendar-audit:result:${training ? 'training' : 'regular'}:`
const previous = journal
  ? list(`issues/${journal}/comments?per_page=100`)
      .filter((row) => starts(row, resultPrefix))
      .at(-1)
  : null

// Plan every publication before the first write. A line number or a model paraphrase
// can change between runs while the original comment stays the same.
const candidates = report('candidates.txt').split('\n')
const example = training ? report('training.md').split('\n') : []
const tasks = new Map()
function plan(item, demo) {
  const line = (demo ? example : candidates).find(
    (text) => text.startsWith(item.source + ':') && text.includes(item.quote),
  )
  if (!line || !/\b(TODO|FIXME)\b/i.test(item.quote))
    throw new Error('Не найдена исходная строка')
  const file = item.source.replace(/:\d+$/, '')
  const key = demo
    ? 'training-empty-name-v1'
    : digest([file, line.slice(item.source.length + 1).trim()])
  const marker = `<!-- calendar-audit:finding:${key} -->`
  const existing = issues.find((row) => starts(row, marker))
  const match = issues.find((row) => row.number === item.issue)
  if (item.issue !== null && !match)
    throw new Error('Связанная задача отсутствует в актуальном списке')
  if (
    !demo &&
    match &&
    (match.number === journal ||
      starts(match, '<!-- calendar-audit:finding:training-'))
  )
    throw new Error(
      'Журнал или учебная задача ошибочно указаны как реальная находка',
    )
  const number = existing?.number ?? (demo ? undefined : match?.number)
  if (tasks.has(key) && !number) return
  const title = demo
    ? '[Учебная задача] Проверка пустого имени'
    : `[Аудит] ${plain(item.problem).slice(0, 150)}`
  const note = demo
    ? '**Учебная задача.** Вымышленный пример. Дефект приложения не подтверждён, исправление не требуется.'
    : 'Входящая находка. Решение о реализации принимает владелец.'
  const body = [
    marker,
    note,
    `## Календарь звонков · ${plain(item.source)}`,
    `> ${plain(item.quote)}`,
    plain(item.problem),
    plain(item.impact),
    `**Приоритет** — ${plain(item.priority)}`,
    `**Предлагаемое действие** — ${plain(item.action)}`,
    `[Запуск и отчёт аудита](${run}) · ревизия ${meta.sha}`,
  ].join('\n\n')
  if (body.length > 60000) throw new Error('Описание задачи слишком длинное')
  tasks.set(key, { demo, title, body, number })
}
for (const item of answer.findings) plan(item, false)
if (training) plan(answer.training, true)

const logNumber =
  journal ??
  create(
    'Журнал аудита TODO/FIXME · Календарь звонков',
    `${journalMarker}\n\nЗдесь агент отмечает изменения результатов аудита. Каждая новая находка получает отдельную задачу. Повторные проверки без изменений доступны в [Actions](${base}/actions/workflows/todo-audit.yml).`,
  )
console.log(`[Журнал аудита](${base}/issues/${logNumber})\n`)
const links = []
for (const task of tasks.values()) {
  task.number ??= create(task.title, task.body)
  const link = `- ${task.demo ? 'Учебная задача' : 'Находка'} [#${task.number}](${base}/issues/${task.number})`
  links.push(link)
  console.log(link)
}
const fingerprint = digest([...tasks].map(([key, t]) => [key, t.number]).sort())
const marker = `${resultPrefix}${fingerprint} -->`
if (previous?.body.startsWith(marker)) {
  console.log('\nРезультат не изменился. Повторный комментарий пропущен.')
} else {
  const body = [
    marker,
    `## Календарь звонков · ${meta.date}`,
    plain(answer.summary).slice(0, 3000),
    links.join('\n'),
    training ? 'Учебный пример не входит в число дефектов приложения.' : '',
    `[Запуск и отчёт](${run}) · ревизия ${meta.sha}`,
  ]
    .filter(Boolean)
    .join('\n\n')
  gh(
    ['issue', 'comment', String(logNumber), '--repo', repo, '--body-file', '-'],
    body,
  )
}
