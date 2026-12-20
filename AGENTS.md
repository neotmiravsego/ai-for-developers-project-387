# AGENTS.md

«Календарь звонков»: Go-бэкенд в `backend/`, React + TypeScript + Vite во `frontend/`. TypeSpec-контракт — `contract/`, браузерные тесты — `e2e/`. Инструменты и задачи — mise (`mise.toml`), ручной запуск — `README.md`, тестирование — `docs/testing.md`.

## Команды

- Из корня: `docker build -t calendar-calls:local .`, затем `docker run --rm -p 127.0.0.1:8080:8080 calendar-calls:local`. Для сохранения SQLite добавьте `-v calendar-data:/data` перед именем образа; для тестов используйте отдельный volume.

- `mise install` — Go 1.24.13, Node 22.24.0, golangci-lint 2.16.0 и зависимости (postinstall-хук).
- `mise run install` — зависимости backend/frontend/contract/e2e и Chromium.
- `mise run generate` — TypeSpec → OpenAPI 3.0.0 → TypeScript SDK + Go-артефакты.
- `mise run contract:check` — полная генерация во временной копии и сравнение всех генерируемых файлов без Git index и изменений worktree.
- `mise run check` — последовательно `contract:check`; параллельно `pre-commit`, `typecheck:e2e`, `test:backend`, `build:frontend`; затем `test:e2e`.
- `mise run format:fix` — gofmt и Prettier.
- `mise daemons start|stop` — бэкенд на `:8080`, фронтенд на `:5173`.
- Один Go-тест: `cd backend && go test -run TestHealthEndpoint ./internal/httpapi`. Из корня `go test ./...` не работает — там нет `go.mod`.
- Отдельного frontend typecheck нет: `npm run build` включает `tsc -b`; E2E проверяется через `mise run typecheck:e2e`.

## Design First

Источник истины API — `contract/src/main.tsp`. Одновременно с появлением генерации фиксируются пути артефактов:

- `contract/openapi.yaml`;
- `backend/internal/api/api.gen.go`;
- `frontend/src/api/generated/`.

**Ручное редактирование всех трёх путей запрещено.** Меняются только TypeSpec и конфигурации генераторов, затем выполняется `mise run generate`. Генерируемый Go-файл участвует в gofmt/сборке/тестах и исключён только из golangci-lint. SDK участвует в `tsc -b`/production-сборке и исключён только из Prettier/oxlint. Настройки TypeScript не ослабляются.

Маршруты API регистрирует сгенерированный `HandlerWithOptions`, операции реализуют `StrictServerInterface`. Время в Go/SDK-типах — строки с числовым смещением; конвертации в браузере нет.

## Устройство

- `backend/cmd/server/main.go` — entrypoint: `PORT` (по умолчанию 8080), `DB_PATH` (по умолчанию `data/calendar.db`), открытие SQLite и сборка приложения.
- `backend/internal/httpapi/router.go` — `NewRouter(meetingTypes, bookings, schedule, now, frontend ...*os.Root) http.Handler`, единая точка сборки; `nil` clock означает `time.Now`. Без `STATIC_DIR` работает только JSON API и отдельный Vite. В Docker `STATIC_DIR=/app/dist` (сборка Vite с читаемым `index.html`), `DB_PATH=/data/calendar.db` вне статики. `static.go` исключает `/api` и `/api/*` из SPA fallback.
- `backend/internal/domain/` — доменные типы и интерфейсы, независимые от HTTP/SQLite/сгенерированного кода; `availability.go` содержит окно 14 дат, сетку слотов, DST-разрешение и предикат пересечения.
- `backend/internal/storage/` — SQLite `modernc.org/sqlite` v1.46.0; схема применяется идемпотентно, включает `meeting_types` и `bookings` с FK и составными индексами, рабочих демоданных нет.
- `backend/cmd/testfixture` — отдельный Go-helper только для явно переданной тестовой БД; production HTTP-эндпоинтов для фикстур нет.
- `frontend/src/api/runtime.ts` — `baseUrl: ""`, `throwOnError: false`; пути OpenAPI уже содержат `/api`, поэтому `/api/api` недопустимо.
- `frontend/src/api/client.ts` — вызовы сгенерированного SDK, `unwrap`, `ApiClientError`. Ручные DTO, `fetch`, `XMLHttpRequest` и дублирующие API-клиенты запрещены.
- `frontend/src/pages/BookPage.tsx` — каталог через `listMeetingTypes`; лендинг API не вызывает.
- `frontend/src/pages/OwnerPage.tsx` — форма создания и каталог типов; `UpcomingBookingsSection` отдельно загружает предстоящие через `listUpcomingBookings`, включая идущие (`end > now`).
- `frontend/src/pages/AvailabilityPage.tsx` — `/book/:typeId`: параллельные `listMeetingTypes` и `getAvailability`, все 14 дней, недоступные дни, слоты с `UTC±HH:MM` из ответа без `Date`-конвертации, подтверждение и успех без нового маршрута, обновление слотов после `409 slot_taken`/`422` для `start`.
- `frontend/src/pages/PastBookingsSection.tsx` — независимая секция `/owner`; ошибка следующей страницы сохраняет записи и курсор для повтора.
- `frontend/vite.config.ts` — dev-proxy `/api`; `VITE_API_TARGET` позволяет E2E выбрать изолированный backend.
- `e2e/` — самостоятельные package-lock и strict/noEmit tsconfig, Chromium, один worker, реальные Go/Vite и временная SQLite.

## Правила

- Коммиты — Conventional Commits: `type(scope): описание`. Типы: `feat`, `fix`, `docs`, `chore`, `refactor`, `test`, `ci`.
- Каждый коммит реализации содержит ссылку на тикет в конце заголовка `(#NN)`. История не переписывается, интеграция без squash.
- Реализация спецификации собирается в общей интеграционной ветке; исполнители работают в изолированных worktree.
- Неиспользуемый `*http.Request` — `_`, комментарий пакета обязателен (включая `package main`) — этого требует revive.
- `.github/workflows/hexlet-check.yml` не редактировать; общие проверки — `.github/workflows/checks.yml` и задачи mise.
- Закреплённые версии не обновлять без блокера. `golangci-lint` — бинарник из mise; `go run ...@v2.16.0` тянет Go ≥1.26. SQLite и oapi-codegen обновляются только согласованно с Go.
- CORS нет: фронтенд обращается только по относительному `/api`.
- Все production-вставки в `bookings` проходят через `BookingStore.CreateBooking`: `BEGIN IMMEDIATE`, один `now` после получения блокировки, проверка занятого интервала всех типов и `COMMIT`. Результат mutation-проверки — в `docs/testing.md`.
- Автоматические модульные, интеграционные и E2E-тесты проекта должны использовать изолированную временную БД.
- Запрещено напрямую изменять рабочую SQLite, применять к ней тестовые фикстуры, автоматически заполнять её демонстрационными данными при запуске или добавлять служебные production-эндпоинты.
- Для приёмочного тестирования публичного учебного экземпляра приложения разрешается с явного подтверждения владельца создавать синтетические типы встреч и бронирования через штатный пользовательский интерфейс и публичный HTTP API, включая автоматизированную проверку через Playwright.
- Приёмочная проверка может включать проверку доступности слотов, создание бронирования, отображение записи владельцу, повторное и пересекающееся бронирование.
- Запрещено изменять или удалять существующие пользовательские данные и использовать персональные данные в учебных сценариях.
- Не останавливать пользовательские серверы.
- Отправка отзывов через инструменты `submit_feedback` допускается только по явному запросу владельца.

## Релизы

- Единая версия приложения управляется release-please в manifest-режиме: один пакет `.`, один корневой `CHANGELOG.md`, один тег `vX.Y.Z` и один GitHub Release. Первая версия — `0.1.0`, первый тег — `v0.1.0`. Независимых версий компонентов, `version.txt` и корневого `package.json` нет.
- SemVer: `feat` → minor, `fix` → patch, `!`/`BREAKING CHANGE:` → major; `docs`, `chore`, `refactor`, `test`, `ci` сами по себе релиз не создают. Интеграционную ветку объединяют в `main` без squash и без переписывания истории. `bootstrap-sha` указывает на последнюю ревизию шаблона до переноса.
- `.github/workflows/release-please.yml` работает по `push` в `main` с встроенным `GITHUB_TOKEN`. Владелец предварительно включает **Allow GitHub Actions to create and approve pull requests** в Settings → Actions → General. PAT, новые секреты, auto-merge, деплой и публикация пакетов запрещены.
- Обычные PR и Release PR проходят одинаковый полный `mise run check`. Для запусков от `GITHUB_TOKEN` со статусом **approval-required** владелец с правом write одобряет проверки актуальной ревизии и повторяет это после обновления Release PR.
- Владелец сверяет новую версию с manifest, CHANGELOG, `frontend/package.json` и обоими значениями версии в `frontend/package-lock.json`, затем проверяет `npm ci`, форматирование и полный check.
- `CHANGELOG.md`, тег и GitHub Release вручную не создавать. После отдельного подтверждения публикации владелец вручную выполняет **merge Release PR**, затем проверяет тег новой версии и **GitHub Release**.
- Релизный процесс не изменяет TypeSpec, OpenAPI, SDK, Go-артефакты, `backend/go.mod` или версии инструментов и не должен нарушать `contract:check`.

## Agent skills

### Issue tracker

Issues and specs live in [project-387](https://github.com/neotmiravsego/ai-for-developers-project-387/issues); use the `gh` CLI. See `docs/agents/issue-tracker.md`. For inherited requirements, consult the [original specification](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/2) and `docs/adr/`.

### Triage labels

The default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` plus `docs/adr/` at the repo root. See `docs/agents/domain.md`.
