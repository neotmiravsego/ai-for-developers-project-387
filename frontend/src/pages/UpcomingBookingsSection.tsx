import { useEffect, useState } from 'react'
import { ApiClientError, getUpcomingBookings } from '../api/client'
import type { Booking } from '../api/generated'
import { formatCalendarDate, formatSlot } from './bookingTime'

type State =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; items: Booking[] }

export function UpcomingBookingsSection() {
  const [state, setState] = useState<State>({ status: 'loading' })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let active = true
    getUpcomingBookings()
      .then(({ items }) => {
        if (active) setState({ status: 'ready', items })
      })
      .catch((error: unknown) => {
        if (active) {
          setState({
            status: 'error',
            message: error instanceof ApiClientError ? error.message : '',
          })
        }
      })
    return () => {
      active = false
    }
  }, [attempt])

  function retry() {
    setState({ status: 'loading' })
    setAttempt((value) => value + 1)
  }

  return (
    <section className="owner-section" aria-labelledby="upcoming-heading">
      <h2 id="upcoming-heading">Предстоящие встречи</h2>

      {state.status === 'loading' && (
        <p role="status">Загружаем предстоящие встречи…</p>
      )}
      {state.status === 'error' && (
        <div className="catalog-state" role="alert">
          <p>Не удалось загрузить предстоящие встречи.</p>
          {state.message && <p>{state.message}</p>}
          <button className="button" type="button" onClick={retry}>
            Повторить
          </button>
        </div>
      )}
      {state.status === 'ready' &&
        (state.items.length === 0 ? (
          <p>Предстоящих встреч пока нет</p>
        ) : (
          <ul className="meeting-list">
            {state.items.map((item) => (
              <li className="meeting-card" key={item.id}>
                <h3>{item.meetingType.name}</h3>
                <p>
                  {formatCalendarDate(item.start.slice(0, 10))} —{' '}
                  {formatSlot(item)}
                </p>
                {/* The topic renders as plain text, never as markup. */}
                {item.topic && (
                  <p className="booking-topic">Тема разговора: {item.topic}</p>
                )}
              </li>
            ))}
          </ul>
        ))}
    </section>
  )
}
