# Frontend «Календарь звонков»

React + TypeScript + Vite. Общие команды запускаются из корня репозитория через mise и описаны в [корневом README](../README.md).

- `/` — лендинг без API-вызовов;
- `/book` — каталог типов встреч через сгенерированный SDK;
- `/book/:typeId` — доступность типа на 14 дат, выбор и подтверждение слота, результат бронирования;
- `/owner` — создание типов встреч, каталог, предстоящие и прошедшие записи;
- остальные адреса — 404.

`src/api/generated/` генерируется командой `mise run generate` и не редактируется вручную. Рукописная интеграция ограничена `src/api/runtime.ts` и `src/api/client.ts`; ручные DTO и прямые HTTP-клиенты не используются.

## Операции API

| SDK | HTTP | Назначение |
| --- | --- | --- |
| `getHealth` | `GET /api/health` | Проверка backend; страницы её не вызывают |
| `listMeetingTypes` | `GET /api/meeting-types` | Каталог и данные выбранного типа |
| `createMeetingType` | `POST /api/meeting-types` | Создание типа на `/owner` |
| `getAvailability` | `GET /api/meeting-types/{id}/availability` | Свободные слоты на `/book/:typeId` |
| `createBooking` | `POST /api/bookings` | Подтверждение записи на `/book/:typeId` |
| `listUpcomingBookings` | `GET /api/bookings` | Предстоящие и идущие записи на `/owner` |
| `listPastBookings` | `GET /api/bookings/past` | История с курсорной пагинацией на `/owner` |

Время показывается в поясе владельца, без пересчёта в пояс устройства.
