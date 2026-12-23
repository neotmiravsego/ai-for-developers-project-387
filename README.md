# Календарь звонков (продолжение)

[![hexlet-check](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/neotmiravsego/ai-for-developers-project-387/actions)

**[Открыть Календарь звонков](https://ai-for-developers-project-386-0bcj.onrender.com)** · [Каталог гостя](https://ai-for-developers-project-386-0bcj.onrender.com/book) · [Панель владельца](https://ai-for-developers-project-386-0bcj.onrender.com/owner)

Демо обслуживает предыдущий проект. После 15 минут простоя Render Free останавливает экземпляр. Первый запрос может занять около минуты, а каталог после запуска может быть пустым.

Сервис бронирования календаря одного владельца. Владелец публикует типы встреч, а гость выбирает тип, день и свободное время без регистрации.

[Учебный проект Хекслета](https://ru.hexlet.io/programs/ai-for-developers) · [Как это должно работать](https://files.hexlet.app/a/2ipc5m)

## Быстрый запуск

```bash
git clone https://github.com/neotmiravsego/ai-for-developers-project-387.git
cd ai-for-developers-project-387
docker build -t calendar-calls:local .
docker run --rm -p 127.0.0.1:8080:8080 calendar-calls:local
```

Откройте [календарь](http://localhost:8080/) или [проверьте состояние API](http://localhost:8080/api/health). Для сохранения записей между запусками см. [Docker](#docker).

## История проекта

В этом репозитории автоматизируем работу агентов в GitHub. Новые обращения и спецификации публикуем в [Issues проекта 387](https://github.com/neotmiravsego/ai-for-developers-project-387/issues).

Основа — [снимок проекта 386](https://github.com/neotmiravsego/ai-for-developers-project-386/tree/ef118db72f0da29f0bc19bf92037318559f25ede) и [спецификация бронирования](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/2). Сохранены [словарь](GLOSSARY.md) и решения: [один владелец без авторизации](docs/adr/0001-one-owner-no-auth.md), [SQLite](docs/adr/0002-sqlite-pinned-driver.md), [генерация из контракта](docs/adr/0004-design-first-contract-chain.md).

## GitHub Actions

В [Actions](https://github.com/neotmiravsego/ai-for-developers-project-387/actions) доступны журналы запусков:

- `checks` проверяет PR в `main` и push в `main` командой `mise run check`, включая `mise run lint:workflows` (jactionlint 2.7.2, профиль `default`, ShellCheck 0.11.0).
- `hexlet-check` запускается при отправке веток и тегов. `release-please` готовит релиз при push в `main`.
- [OpenCode](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/workflows/opencode.yml) отвечает на новый комментарий в issue, PR или к строке diff (`issue_comment`, `pull_request_review_comment`). Начните комментарий с `/oc explain this issue` или `/opencode объясни эту задачу`. Нужны права записи. Боты и PR из форков исключены.

### Еженедельный аудит TODO/FIXME

[OpenCode TODO Audit](.github/workflows/todo-audit.yml) проверяет `main` по понедельникам в 06:17 UTC (09:17 по Москве). Одновременно выполняется один аудит, лимит — 15 минут. Для ручной проверки откройте [Actions → OpenCode TODO Audit](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/workflows/todo-audit.yml), нажмите **Run workflow** и выберите `main`. По умолчанию проверяется только проект. Флажок `training` добавляет отдельный вымышленный пример для проверки создания задачи.

Workflow собирает строки с TODO/FIXME и контекстом, проверяет квоту OpenCode Go и передаёт данные модели Hy4 Flash. Агент отсеивает ложные совпадения и ищет похожие открытые и закрытые задачи. [Скрипт публикации](.github/opencode/publish-audit.mjs) сверяет цитаты с исходными строками, повторно читает Issues и публикует результат через `gh`. Модель не получает токен GitHub. Если данные неполны, публикация останавливается, а в сводке запуска указан этап сбоя.

**Где смотреть результат.** В [журнале #20](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/20) остаются выводы и ссылки на прогоны. По каждой новой находке бот создаёт отдельную задачу. Владелец решает, брать ли её в работу.

Файлы формируются во временном каталоге раннера. Загруженный архив `todo-audit-<run_id>-<attempt>` доступен 30 дней в разделе **Artifacts** на странице запуска.

- После успешного анализа архив содержит исходные совпадения (`candidates.txt`), отчёт (`todo-audit.md`), ответ агента (`agent.json`), SHA и метаданные.
- При неполном анализе `agent.json` отсутствует. Этап сбоя указан в сводке и в `todo-audit.md`. Учебный файл `training.md` создаётся при сборе данных и сохраняется даже при последующем сбое анализа.
- Если запуск отменён до загрузки архива, шаг загрузки пропускается.

#### Проверка из main

23 декабря 2026 года три ручных запуска на [одной ревизии](https://github.com/neotmiravsego/ai-for-developers-project-387/commit/6464b64e95d3ba0a17c965228784b118a50f0149) завершились успешно.

| Запуск | Результат |
| --- | --- |
| [Обычный аудит](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/runs/51281592544) | Подтверждённых TODO/FIXME нет. Бот [записал вывод в журнал](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/20#issuecomment-7984710118). |
| [Первый учебный запуск](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/runs/51281799779) | Бот создал [учебную задачу #21](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/21) и [добавил ссылку в журнал](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/20#issuecomment-7984742097). Пример с пустым именем вымышленный. |
| [Повтор с тем же учебным отчётом](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/runs/51281990584) | Агент указал `issue: 21`. В журнале осталось два комментария, в учебной задаче — ни одного. Новых задач нет. |

#### Мой вывод

Для меня главное — проверять повторные запуски. Даже если агент забыл номер задачи, дубль не должен появиться. На GitHub агент нашёл #21, но в [локальном тесте](.github/opencode/test-audit-publish.sh) удалось воспроизвести другой случай. При повторе без номера ранее найденной закрытой задачи скрипт создавал ещё одну. Поэтому теперь журнал хранит связь между задачей и находкой. Для обычных находок идентификатор зависит от пути к файлу и текста комментария. Перенос строки и изменение пробелов не создают новую задачу. Проверить это без обращения к модели можно командой `bash .github/opencode/test-audit.sh`.

### Автоматический разбор новых обращений

[OpenCode Issue Triage](.github/workflows/triage.yml) запускается при создании issue (`issues: opened`) без команды `/oc`. Автор должен быть пользователем с ролью `OWNER`, `MEMBER` или `COLLABORATOR` и правом записи. Боты и обращения с метками `ready-for-agent`, `ready-for-human` или `wontfix` из [настроек трекера](docs/agents/triage-labels.md) пропускаются. Состояние и метки проверяются повторно перед публикацией.

Модель `opencode/deepseek-v4.1-flash-free` через скилл `triage` сверяет обращение с кодом и предлагает категорию, статус и следующий шаг. Если данных не хватает, агент задаёт вопросы в комментарии к issue. Решение принимает человек. Для повторного разбора после уточнений напишите `/oc разбери обращение по скиллу triage`.

Права задания — `contents: read` и `issues: write`. Модель читает проект без доступа к оболочке и GitHub-токену. Комментарий публикуется через `GITHUB_TOKEN`. На один номер issue выполняется один запуск одновременно, лимит задания — 15 минут. [Журнал запусков в Actions](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/workflows/triage.yml).

### OpenCode в обсуждениях

В [настройках Actions](https://github.com/neotmiravsego/ai-for-developers-project-387/settings/secrets/actions) владелец добавляет `OPENCODE_API_KEY` для модели и `AGENT_GITHUB_TOKEN` для веток и PR. Для второго нужен краткосрочный fine-grained token только для проекта 387 с правами записи Contents и Pull requests, без Actions и Workflows.

[Workflow](.github/workflows/opencode.yml) реагирует только на создание комментария (`types: [created]`). Автор — пользователь с ролью `OWNER`, `MEMBER` или `COLLABORATOR` и правом записи. Команду начинайте с `/oc ` или `/opencode `. Редактирование старого комментария не вызывает модель. Запуски по одному номеру идут последовательно; лимит задания — 15 минут, вызова модели — 420 секунд.

На чистом раннере `actions/setup-node` устанавливает Node 24, `npm ci` — OpenCode CLI 2.6.4 из [lock-файла](.github/opencode/package-lock.json). `opencode run --standalone --auto --archived --format json` для обычных команд по умолчанию вызывает `opencode-go/hy4-flash`. В ответ попадает последний текстовый блок. Агент читает описание, предыдущие комментарии обсуждения, код и при наличии контекст строки diff. Интерактивные вопросы и внешние каталоги, кроме `~/.agents/skills/*`, запрещены. Агент получает `GH_TOKEN` из `GITHUB_TOKEN` только при публикации через скиллы по командам ниже.

В Settings → Secrets and variables → Actions → Variables можно переопределить модель отдельно для каждой операции. Ключ `OPENCODE_API_KEY` остаётся в Secrets и должен принадлежать рабочему пространству с активной [подпиской Go](https://opencode.ai/docs/console/go/).

| Переменная | По умолчанию | Операции |
| --- | --- | --- |
| `OPENCODE_MODEL` | `opencode-go/hy4-flash` | Обычные команды в issue и PR |
| `OPENCODE_IMPLEMENT_MODEL` | `opencode-go/glm-5.3` | Реализация и внутреннее ревью |
| `OPENCODE_REVIEW_MODEL` | `opencode-go/glm-5.3` | Независимое авторевью |

Перед каждым вызовом CLI для `opencode-go/` workflow проверяет доступность пятичасовой, недельной и месячной квот. При отказе, недоступности сервиса или исчерпании лимита вызов пропускается. HTTP 401 означает проблему с ключом, 403 — отсутствие доступа к подписке. Один вызов CLI может выполнить несколько запросов и исчерпать квоту в процессе. Чтобы исключить списания с баланса после исчерпания подписки, отключите **Use balance** в настройках Go. Автотриаж и плановый аудит используют свои настройки.

Скиллы берутся из [`.agents/skills/`](.agents/skills/) основной ветки, чтобы на раннере и локально использовать одну ревизию. Трекер — [Issues проекта 387](https://github.com/neotmiravsego/ai-for-developers-project-387/issues), правила — [docs/agents](docs/agents/), полная проверка — `mise run check`.

| Пример комментария в issue | Результат |
| --- | --- |
| `/oc explain this issue` | Объяснение обращения в комментарии |
| `/opencode Прочитай docs/agents/ и назови трекер и команду проверок` | Проверка контекста проекта |
| `/oc to-spec Составь спецификацию по обсуждению` | Черновик спецификации или вопросы |
| `/oc to-spec Опубликуй спецификацию по согласованному поведению` | В исходном обращении: создать дочернюю спецификацию с основным, негативным и соседним сценариями |
| `/oc to-tickets` | В обсуждении спецификации: предложить граф тикетов с зависимостями |
| `/oc to-tickets Опубликуй согласованные тикеты` | В обсуждении спецификации: создать дочерние тикеты с зависимостями, сначала блокирующие |
| `/oc Загрузи implement-spec и объясни порядок реализации` | Разбор плана реализации без запуска исполнителей |

Сначала согласуйте поведение в исходном обращении. Попросите `to-spec` опубликовать спецификацию, затем в её обсуждении запросите и согласуйте разбиение через `to-tickets`. Агент использует всю переписку. Если объём меняется, он должен вернуться с вопросом. После публикации проверьте сценарии, ссылки и зависимости и подтвердите спецификацию и список тикетов комментарием в исходном обращении до начала реализации.

Публикация доступна только владельцу-администратору в открытом issue, когда сразу после имени скилла стоит `Опубликуй` или `опубликуй`. На этом шаге разрешены просмотр текущего issue через `gh issue view` и [создание дочернего issue](.github/opencode/create-issue.sh) через `gh issue create` с меткой `ready-for-agent`. Команды без этого слова оставляют результат в обсуждении. Ответы публикует `github-actions[bot]`. Журнал доступен в [Actions → OpenCode](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/workflows/opencode.yml).

Проверка подключения: [команда и ответ](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/2#issuecomment-7891747091), [прогон](https://github.com/neotmiravsego/ai-for-developers-project-387/actions/runs/50660390789), [проверка трекера и скиллов](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/2#issuecomment-7891773866).

В открытом issue владелец репозитория с правами администратора может отдельным комментарием `/opencode fix this` или `/oc fix this` запросить исправление интерфейса. Для PR нужны изменения существующих `frontend/src/pages/*.tsx` и `e2e/tests/*.spec.ts`. Только шаг публикации получает `AGENT_GITHUB_TOKEN` (Contents и Pull requests: Read and write для этого репозитория). Тесты выполняются в CI созданного PR, слияние остаётся за человеком.

В открытом PR из этого репозитория OpenCode читает исходники приложения на head SHA и полный diff. Вопросы (`/oc объясни этот тест`) не меняют код. Для правки владелец-администратор начинает комментарий с `/oc edit …`, `/oc Добавь …` или `/oc Исправь …` (также `/opencode`). Например: `/oc edit Добавь только E2E для ошибки 422`. В Files changed можно указать строку: агент получит путь, позицию и фрагмент diff, ответ появится в том же обсуждении.

В PR разрешены изменения существующих страниц, E2E и Go-файлов в `backend/internal/{domain,httpapi,storage}`, в том числе только тестов. Команда до 2000 символов. Публикация добавляет один дочерний коммит в ветку PR, если её SHA не изменился; основная, базовая и `release/*` исключены. При устаревшем комментарии выберите строку на новой версии и повторите запрос.

### Реализация согласованной спецификации

В исходном открытом issue владелец-администратор отправляет **новый** комментарий. Пример для [#6](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/6):

```text
/oc implement-spec #7 #8 #9 https://github.com/neotmiravsego/ai-for-developers-project-387/issues/6#issuecomment-7903794313
```

Этот режим рассчитан на доработку бронирования с изменением TypeSpec и одним или двумя тикетами. После номера спецификации перечислите все открытые дочерние тикеты в порядке зависимостей и дайте ссылку на комментарий владельца в исходном issue с номерами спецификации и тикетов. [Проверка контекста](.github/opencode/spec-context.sh) сверяет автора, связи и блокирующие задачи до запуска модели. Смысл согласования сверяют агент и человек.

[Исполнитель](.github/opencode/implement.sh) загружает `implement-spec` и создаёт отдельный worktree для каждого тикета. Для #8 сначала меняет TypeSpec и запускает генерацию, затем в отдельных сессиях обрабатывает домен и SQLite (15 минут), HTTP (9 минут), интерфейс и E2E (10 минут). Для #9 выделено 8 минут на Go и 10 минут на интерфейс и E2E. Каждый тикет даёт один коммит с Go-тестами и E2E в общей ветке `opencode/spec-…`.

На план отведено 5 минут, на контракт и описание PR — по 4 минуты, на внутреннее `code-review` и одну возможную правку — по 10 минут. Лимит шага составляет 90 минут, задания с подготовкой и публикацией — 105 минут. В журнале видны этап, лимит, прогресс каждые 25 событий CLI, итоговый код и длительность. При тайм-ауте публикация останавливается без автоматического повтора. Проверить порядок работы и отказ без модели можно командой `bash .github/opencode/test-implement.sh`.

Модель получает права на правку файлов только своего этапа. Shell и GitHub-токены ей не передаются. Только шаг публикации получает `AGENT_GITHUB_TOKEN`.

Проверки приложения выполняются на PR. Дополните описание ссылками на прогоны, отказ теста без нового поведения и успешный повтор. `Closes` закрывает задачи при слиянии. Ветка реализации и самостоятельное ревью появятся только после попадания инфраструктуры в `main`.

### Бюджет команд в PR

На PR выделены **три попытки**, общие для вопросов и правок в обсуждении и на строках diff. После проверки доступа шаг `Reserve PR attempt` отмечает допуск. [Счётчик](.github/opencode/budget.sh) до установки модели читает через `GITHUB_TOKEN` (`actions: read`) историю заданий, включая предыдущие `run_attempt`. Учитываются отмена после допуска, ошибка, тайм-аут и Re-run. Оба канала стоят в одной очереди. Отдельное авторевью и команды в issue в бюджет не входят.

Четвёртая команда завершается без вызова модели. Отдельный шаг пишет «Нужен человек», head SHA, ссылку на попытку и причину: `limit_exhausted` — лимит, `timeout` — тайм-аут модели, `infra` — подготовка или публикация, `agent_failed` — ошибка агента. При недоступной истории запрос блокируется. Проверьте логи перед следующим действием. Комментарии не управляют счётчиком; он зависит от сохранности истории Actions, имени запуска и шага допуска. Новый PR получает собственный бюджет.

Локальная проверка: `bash .github/opencode/test-budget.sh`. Для демонстрации в учебном PR после трёх допусков отправьте `/oc объясни изменение`, сохраните ссылку на отказ и проверьте, что шаг OpenCode пропущен.

### Независимое ревью PR

`OpenCode PR Review` запускается при открытии, обновлении, повторном открытии и переводе из Draft для PR владельца из веток этого репозитория. Для уже открытого PR: Actions → OpenCode PR Review → Run workflow → `main` → номер PR. Новый запуск отменяет предыдущий для того же номера.

Правила `AGENTS.md` и [`REVIEW.md`](REVIEW.md) берутся из основной ветки. Отдельный шаг собирает diff, обсуждения, связанные задачи (до 12), спецификацию и доступные результаты CI. Модель читает файлы без GitHub-токена и доступа к shell. Перед публикацией сводки через `GITHUB_TOKEN` workflow повторно сверяет head SHA. Решение о слиянии принимает человек.

[Авторевью](.github/workflows/opencode-review.yml) ограничено 25 минутами, вызов модели — 20 минутами. Ревьюер получает правила в запросе, читает diff и подборку материалов, затем уточняет детали в коде. В логе виден прогресс каждые 25 событий CLI. При тайм-ауте частичный ответ не публикуется. Замечания передавайте исполнителю вручную через `/oc edit …`. Для каждого зафиксируйте исправляющий коммит или причину отклонения. Одну подтверждённую проблему закрепите регрессионной проверкой.

[PR Browser Evidence](.github/workflows/pr-browser.yml) запускает E2E на точном head без секрета модели. В артефакте `browser-pr-…` откройте `result.txt`, `results.log`, `sha.txt` и trace основного и соседнего сценариев. Сравните SHA с `gh pr view N --json headRefOid` после последнего push. При несовпадении дождитесь нового прогона.

Перед слиянием включите для `main` обязательный статус `check` из `checks` в Settings → Rules → Rulesets. Если тариф не позволяет, зафиксируйте ограничение и результат `gh pr checks N` в PR. Сверьте Conventional Commits, результат ревью и актуальный SHA, запишите решение человека. Для release-please включите Settings → Actions → General → Workflow permissions → **Allow GitHub Actions to create and approve pull requests**.

## Стек

- Go 1.24.13 и стандартный `net/http`, модуль — `backend/`.
- React 19, TypeScript и Vite 8, приложение — `frontend/`.
- SQLite через `modernc.org/sqlite` v1.46.0, без cgo.
- Design First: TypeSpec 1.19.0 → OpenAPI 3.0.0 → `@hey-api/openapi-ts` 0.99.0 и `oapi-codegen` v2.7.0 (`std-http-server`, `strict-server`, runtime v1.8.0).
- Playwright 1.58.2 и Chromium для браузерных E2E.
- mise управляет версиями инструментов, командами и dev-серверами.

## Установка

Требуется [mise](https://mise.jdx.dev). Из корня репозитория:

```bash
mise install
```

`mise install` и его postinstall-хук выполняют `mise run install`: ставят зависимости backend, frontend, contract и e2e, а также Chromium. Системные зависимости Chromium в Linux CI устанавливаются отдельно.

## Запуск

```bash
mise daemons start
```

- backend: http://localhost:8080
- frontend: http://localhost:5173

Остановка фоновых процессов:

```bash
mise daemons stop
```

Можно запустить backend вручную:

```bash
cd backend
go run ./cmd/server
```

Переменные окружения:

| Переменная | Значение по умолчанию | Назначение |
| --- | --- | --- |
| `PORT` | `8080` | Порт backend |
| `STATIC_DIR` | не задана | Каталог production-сборки с `index.html`; без переменной Go обслуживает только API, frontend запускается через Vite |
| `DB_PATH` | `data/calendar.db` | Файл SQLite относительно рабочего каталога backend |
| `SCHEDULE_TZ` | `Europe/Moscow` | IANA-пояс владельца; `Local` и числовые смещения отклоняются |
| `WORK_START` | `09:00` | Начало рабочих часов, строго `HH:MM` |
| `WORK_END` | `18:00` | Конец рабочих часов, строго `HH:MM` |
| `WORK_DAYS` | `mon,tue,wed,thu,fri` | Уникальные токены `mon..sun` через запятую |
| `VITE_API_TARGET` | `http://localhost:8080` | Цель proxy `/api` у Vite; нужна только для изолированных запусков |

`DB_PATH` и конфигурация расписания читаются и валидируется до открытия БД и прослушивания порта. Отсутствующая переменная получает значение по умолчанию; явно пустая или некорректная останавливает запуск с именем переменной и причиной. Рабочая БД не заполняется демоданными. Фронтенд обращается к относительному `/api`, CORS не требуется.

## Docker

Из корня репозитория:

```bash
docker build -t calendar-calls:local .
docker run --rm -p 127.0.0.1:8080:8080 -v calendar-data:/data calendar-calls:local
```

Откройте http://localhost:8080/ и проверьте `curl http://localhost:8080/api/health`. Если порт занят, замените первое `8080` на свободный порт. Внутренний порт задаёт `PORT`. Node собирает React, Go компилируется без CGO. В итоговом образе один процесс Go (UID/GID 10001) обслуживает API и `STATIC_DIR=/app/dist`, включая прямые переходы на `/owner` и `/book/:typeId`.

SQLite создаётся по `DB_PATH=/data/calendar.db`. При повторном запуске подключите тот же именованный Docker volume `calendar-data` для сохранения записей. Без volume при удалении контейнера данные пропадут. Держите БД вне каталога статики.

## Публикация на Render

Приложение работает на одном [бесплатном Docker Web Service](https://render.com/docs/free) в Oregon. Render собирает `./Dockerfile` из корня ветки `main` (контекст `.`) и задаёт `PORT`. **При перезапуске, повторном деплое или остановке из-за простоя данные SQLite теряются.** Постоянного диска и внешней БД нет. Панель владельца открыта без авторизации — используйте только учебные данные.

### Render MCP в OpenCode

Перед запуском OpenCode из корня проекта передайте `RENDER_API_KEY` в окружение процесса через локальный менеджер секретов. Проектный `opencode.json` подключает `https://mcp.render.com/mcp` и подставляет `{env:RENDER_API_KEY}` в заголовок авторизации. Перезапустите OpenCode после изменения окружения, проверьте `opencode mcp list` и запросите `list_workspaces` для проверки доступа без изменения ресурсов. Не записывайте ключ в репозиторий, команды, Docker build args или окружение приложения. MCP нужен только OpenCode.

### Повторный деплой через MCP

1. Попросите агента найти существующий сервис `ai-for-developers-project-386` через `list_workspaces` и `list_services`. В `get_service` проверьте репозиторий, ветку `main`, Docker и тариф `free`.
2. Сравните последнюю выкладку (`list_deploys`, `get_deploy`) с SHA `main`: при включённом Auto Deploy нужная ревизия уже может быть опубликована. Перед повторным запуском убедитесь, что потеря данных допустима.
3. По подтверждению владельца вызовите `trigger_deploy` для найденного сервиса. По возвращённому ID дождитесь `live` через `get_deploy`, сверьте SHA и проверьте сборку и порт запуска в `list_logs`.
4. Откройте [проверку состояния](https://ai-for-developers-project-386-0bcj.onrender.com/api/health): ожидается HTTP 200 и `{"status":"ok"}`.

## API

Реализованы все семь операций контракта.

### `GET /api/health` — `getHealth`

```bash
curl -i http://localhost:8080/api/health
```

Ответ: `200`, `Content-Type: application/json; charset=utf-8`, тело `{"status":"ok"}`.

### `POST /api/meeting-types` — `createMeetingType`

```bash
curl -i -X POST http://localhost:8080/api/meeting-types \
  -H 'Content-Type: application/json' \
  -d '{"id":"intro","name":"  Знакомство  ","description":"Короткий звонок","durationMinutes":30}'
```

Ответ: `201` с нормализованным `MeetingType`: `name` и `description` обрезаны по краям, пустое или отсутствующее описание становится `""`, `id` не нормализуется. `id` — slug `^[a-z0-9]+(?:-[a-z0-9]+)*$` длиной 1–64; `durationMinutes` — 15–480, кратно 15 и не больше рабочего дня. Ошибки полей возвращают `422 validation_failed` со всеми ошибками в `fields`; занятый `id` — `409 meeting_type_exists` без `fields`; некорректный JSON, пустое тело или лишние токены — `400 invalid_json`. Неизвестные поля тела игнорируются.

### `GET /api/meeting-types` — `listMeetingTypes`

На чистой БД:

```bash
curl -i http://localhost:8080/api/meeting-types
```

Ответ: `200`, `Content-Type: application/json; charset=utf-8`, тело `{"items":[]}`. Каталог сортируется по внутренним `createdAt ASC, id ASC`; `createdAt` в ответ не входит.

### `GET /api/meeting-types/{id}/availability` — `getAvailability`

```bash
curl -i http://localhost:8080/api/meeting-types/intro/availability
```

Ответ: `200` с `AvailabilityResponse`: всегда 14 календарных дат `D+1…D+14` в поясе владельца (включая нерабочие и полностью занятые дни), `slots` всегда массив. Слоты стоят на общей 15-минутной сетке от `WORK_START` без округления, длятся `durationMinutes` выбранного типа, начинаются строго позже текущего момента запроса и не пересекают бронирования любых типов. Время — RFC 3339 с фактическим числовым смещением пояса владельца, секундная точность, `+00:00` вместо `Z`; на границах DST смещения начала и конца могут различаться. Несуществующий `id` возвращает `404 meeting_type_not_found`; неизвестные query-параметры игнорируются. `GET` не изменяет состояние.

Неизвестный маршрут возвращает JSON `404 not_found`, неподдерживаемый метод — JSON `405 method_not_allowed` с `Allow`. Техническая ошибка возвращает `500 internal_error` без SQL, stack trace и внутренних деталей.

### `POST /api/bookings` — `createBooking`

На `/book/:typeId` выберите слот, проверьте дату и время и подтвердите запись. За один запрос можно забронировать один слот; при конфликте или устаревшем времени страница обновляет доступность. Успех отображается из ответа без дополнительного запроса.

Для запроса через API возьмите `start` свободного слота из `GET /api/meeting-types/{id}/availability`. Тело содержит только `meetingTypeId` и `start` (RFC 3339 со смещением); `end` вычисляет сервер. Успех — `201` с `id`, `start`, `end` и вложенным `meetingType` после сохранения в SQLite. Интервал занят сразу для всех типов встреч; примыкание разрешено.

Ошибки: `400 invalid_json` для некорректного JSON или типа поля, `404 meeting_type_not_found` для неизвестного типа, `422 validation_failed` для недопустимых полей или старта, `409 slot_taken` для пересечения, `500 internal_error` при техническом сбое. Автоматических повторов нет: если ответ потерялся, доступность можно проверить, но принадлежность записи подтвердить нельзя.

### `GET /api/bookings` — `listUpcomingBookings`

Возвращает `200` с `{items: [...]}`: полные записи с вложенным `meetingType`, включая идущие встречи (`end > now`), в порядке `start ASC, id ASC`. Пустой результат — `items: []`. Параметры запроса, в том числе `limit` и `cursor`, игнорируются. При техническом сбое — `500 internal_error`.

### `GET /api/bookings/past` — `listPastBookings`

Возвращает прошедшие записи (`end <= now`) в порядке `start DESC, id DESC`. `limit` по умолчанию 20; сервер ограничивает значения выше 100. Чтобы продолжить, передайте `nextCursor` из ответа в параметре `cursor` без изменений. Ответ всегда содержит `items` и `nextCursor`; пустая страница — `{"items":[],"nextCursor":null}`, последняя страница также возвращает `nextCursor: null`. Ошибки запроса — `400 invalid_query` для `limit` и `400 invalid_cursor` для курсора.

## Design First и генерация

Источник истины API — `contract/src/main.tsp`. Цепочка воспроизводится одной командой:

```bash
mise run generate
```

Сгенерированные артефакты коммитятся, но **не редактируются вручную**:

- `contract/openapi.yaml`;
- `backend/internal/api/api.gen.go`;
- `frontend/src/api/generated/`.

После изменения TypeSpec или конфигурации генераторов нужно выполнить `mise run generate` и закоммитить все изменения. `mise run contract:check` выполняет полную генерацию во временной копии и сравнивает содержимое всех генерируемых путей, включая изменённые, новые и удалённые файлы. Рабочее дерево и Git index при этом не используются и не изменяются.

Frontend использует сгенерированный SDK. `frontend/src/api/runtime.ts` задаёт `baseUrl: ""` и `throwOnError: false`; `frontend/src/api/client.ts` извлекает результат и различает HTTP-, сетевые и неожиданные ответы. Рукописные DTO, `fetch` и дублирующие API-клиенты запрещены. Время и даты в Go- и TypeScript-типах контракта — строки без неявной конвертации; время сохраняет числовое смещение.

## Страницы

| Адрес | Поведение |
| --- | --- |
| `/` | Лендинг без API-вызовов |
| `/book` | Каталог типов: загрузка, ошибка с повтором, пустой и заполненный список |
| `/book/:typeId` | Доступность типа: все 14 дней окна, недоступные дни, слоты с подписью `UTC±HH:MM` без конвертации в пояс устройства, пустое окно, «Такого типа встреч нет» со ссылкой в каталог |
| `/owner` | Панель владельца: создание и список типов, независимые секции предстоящих и прошедших встреч; история с кнопкой «Показать ещё» и повтором без потери записей |
| остальные | Страница 404 |

## Команды

| Команда | Что делает |
| --- | --- |
| `mise run install` | Устанавливает все зависимости и Chromium |
| `mise run generate` | TypeSpec → OpenAPI → SDK + Go-артефакты |
| `mise run contract:check` | Проверяет воспроизводимость без изменения worktree |
| `mise run check` | Полная обязательная проверка, включая E2E |
| `mise run pre-commit` | Форматирование и линтеры без генерации и браузера |
| `mise run format:check` | gofmt и Prettier |
| `mise run format:fix` | Автоформатирование рукописного кода и генерируемого Go-файла |
| `mise run lint:backend` | golangci-lint; узкое исключение только для `api.gen.go` |
| `mise run lint:frontend` | oxlint для frontend и рукописного E2E; SDK исключён |
| `mise run test:backend` | Доменные/интеграционные/HTTP Go-тесты через `go test ./...` |
| `mise run build:frontend` | `tsc -b` и production-сборка, включая SDK |
| `mise run typecheck:e2e` | Строгая проверка отдельного E2E-пакета |
| `mise run test:e2e` | Chromium + реальные Go/Vite + временная SQLite |
| `mise run hooks:install` | Устанавливает git pre-commit хук |

Порядок `mise run check`: сначала последовательно `contract:check`; затем параллельно `pre-commit`, `typecheck:e2e`, `test:backend`, `build:frontend`; после их успеха — `test:e2e`. Браузер командой `check` не скачивается.

## Тестирование

Уровни, изоляция, диагностика и mutation-процедуры описаны в [docs/testing.md](docs/testing.md). Запущенные пользовательские серверы для проверок не нужны: E2E использует порты `18080`/`15173` и не переиспользует чужие процессы.

## CI

`.github/workflows/checks.yml` запускается для `push` в `main` и `pull_request` в `main`: обычные PR и Release PR проходят одинаковый полный `mise run check`. Workflow устанавливает инструменты через mise, ставит Linux-зависимости Chromium; trace и screenshots E2E загружаются как артефакты только при падении. `.github/workflows/hexlet-check.yml` не изменяется.

## Релизы

Приложение имеет единую версию: один корневой пакет `.` в manifest-режиме release-please, один корневой `CHANGELOG.md`, один тег `vX.Y.Z` и один GitHub Release. Независимых версий `backend/`, `frontend/`, `contract/` и `e2e/` нет. Первая версия — `0.1.0`, первый тег — `v0.1.0`. Версия приложения не меняет API-контракт и не требует регенерации его артефактов.

Используются SemVer и Conventional Commits: `feat` увеличивает minor, `fix` — patch, breaking-изменение через `!` или `BREAKING CHANGE:` — major; `docs`, `chore`, `refactor`, `test` и `ci` сами по себе релиз не создают. Общую интеграционную ветку объединяют в `main` без squash и без переписывания истории, сохраняя отдельные коммиты и ссылки `(#NN)`. Из проекта 386 перенесена версия `0.2.0` с историей релизов. `bootstrap-sha` указывает на последний коммит шаблона проекта 387.

`release-please` запускается только после `push` в `main` и использует встроенный `GITHUB_TOKEN`. Он создаёт и обновляет Release PR, версии в `frontend/package.json` и оба значения версии в `frontend/package-lock.json`, а после merge Release PR — тег и GitHub Release. `CHANGELOG.md`, manifest, теги и релизы вручную не создаются. PAT, новые секреты, auto-merge Release PR, деплой и публикация пакетов не настраиваются.

### Действия владельца

1. В **Settings → Actions → General** включить **Allow GitHub Actions to create and approve pull requests**. Это обязательная предпосылка создания Release PR через `GITHUB_TOKEN`.
2. После merge общей интеграционной ветки в `main` без squash дождаться Release PR. До этого момента его отсутствие ожидаемо и не блокирует разработку.
3. Для запусков от `GITHUB_TOKEN` со статусом **approval-required** владелец с правом write одобряет запуск проверок. После каждого обновления Release PR повторно проверить и одобрить запуск именно для актуальной ревизии; перед merge должен пройти полный `mise run check`.
4. Проверить новую версию и diff Release PR: обновлены CHANGELOG, manifest, `frontend/package.json`, `$.version` и `$.packages[''].version` в `frontend/package-lock.json`. Проверить `npm ci`, форматирование и полный `mise run check`.
5. Публикацию подтвердить отдельным ручным решением. Только после этого вручную выполнить **merge Release PR**; auto-merge не используется.
6. После merge проверить появление тега новой версии и соответствующего **GitHub Release**.

## Коммиты

Используются Conventional Commits: `type(scope): описание`. Коммит реализации содержит ссылку на тикет в конце заголовка, например `feat(contract): implement meeting type catalog (#18)`.

## Ручная проверка бронирования

1. В `/owner` создайте «Знакомство» на 30 минут и «Консультацию» на 60 минут с незанятыми идентификаторами.
2. В другом окне откройте `/book`, выберите «Консультацию» и свободный слот в окне из 14 дат. Подтвердите запись и сверьте дату и время в поясе владельца.
3. Обновите `/owner`: в предстоящих встречах должна появиться одна новая запись. Проверьте, что пересекающиеся слоты исчезли у обоих типов, а свободные соседние слоты остались.
4. Через публичный API отправьте два запроса `POST /api/bookings` с полями `meetingTypeId` и `start` (RFC 3339 со смещением владельца). Сначала повторите бронирование из шага 2, затем попробуйте записаться на «Знакомство» через 30 минут после начала той же консультации. На публичной приёмке это были `consultation` 10:00–11:00 и `introduction` 10:30–11:00 в один день (UTC+03:00). Оба запроса должны вернуть HTTP 409 с кодом `slot_taken`. Проверьте через `GET /api/bookings`, что за этот сценарий создана ровно одна запись — исходная консультация.

Правила валидации:

- слот длится столько, сколько выбранный тип встречи;
- одно и то же время нельзя занять дважды, даже разными типами встреч.
