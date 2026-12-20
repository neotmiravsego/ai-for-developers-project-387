import { useEffect, useState } from 'react'
import { getPastBookings } from '../api/client'
import type { PastBookingList } from '../api/generated'
import { formatBookingEndpoint } from './bookingTime'

type HistoryState =
  | { status: 'loading' | 'error' }
  | {
      status: 'ready'
      page: PastBookingList
      more: 'idle' | 'loading' | 'error'
    }

export function PastBookingsSection() {
  const [history, setHistory] = useState<HistoryState>({ status: 'loading' })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    getPastBookings(undefined, controller.signal)
      .then((page) => {
        if (!controller.signal.aborted) {
          setHistory({ status: 'ready', page, more: 'idle' })
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setHistory({ status: 'error' })
        }
      })
    return () => controller.abort()
  }, [attempt])

  function retry() {
    setHistory({ status: 'loading' })
    setAttempt((current) => current + 1)
  }

  async function loadMore() {
    if (history.status !== 'ready' || history.more === 'loading') {
      return
    }
    const { page } = history
    if (page.nextCursor === null) {
      return
    }
    setHistory({ ...history, more: 'loading' })
    try {
      const next = await getPastBookings(page.nextCursor)
      setHistory({
        status: 'ready',
        page: {
          items: [...page.items, ...next.items],
          nextCursor: next.nextCursor,
        },
        more: 'idle',
      })
    } catch {
      setHistory({ ...history, more: 'error' })
    }
  }

  return (
    <section className="owner-section" aria-labelledby="past-bookings-heading">
      <h2 id="past-bookings-heading">Прошедшие встречи</h2>
      {history.status === 'loading' && (
        <p role="status">Загружаем прошедшие встречи…</p>
      )}
      {history.status === 'error' && (
        <div className="catalog-state" role="alert">
          <p>Не удалось загрузить прошедшие встречи.</p>
          <button className="button" type="button" onClick={retry}>
            Повторить
          </button>
        </div>
      )}
      {history.status === 'ready' && (
        <>
          {history.page.items.length === 0 ? (
            <p>Прошедших встреч пока нет</p>
          ) : (
            <ul className="meeting-list">
              {history.page.items.map((item) => (
                <li className="meeting-card" key={item.id}>
                  <h3>{item.meetingType.name}</h3>
                  <p>
                    <time dateTime={item.start}>
                      {formatBookingEndpoint(item.start)}
                    </time>
                    {' — '}
                    <time dateTime={item.end}>
                      {formatBookingEndpoint(item.end)}
                    </time>
                  </p>
                </li>
              ))}
            </ul>
          )}
          {history.page.nextCursor !== null && (
            <div className="catalog-state">
              <button
                className="button"
                type="button"
                onClick={loadMore}
                disabled={history.more === 'loading'}
                aria-describedby={
                  history.more === 'error' ? 'past-more-error' : undefined
                }
              >
                Показать ещё
              </button>
              {history.more === 'loading' && (
                <p role="status">Загружаем следующую страницу…</p>
              )}
              {history.more === 'error' && (
                <p id="past-more-error" role="alert">
                  Не удалось загрузить следующую страницу.
                </p>
              )}
            </div>
          )}
        </>
      )}
    </section>
  )
}
