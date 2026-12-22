import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import {
  ApiClientError,
  createBooking,
  getAvailability,
  getMeetingTypeCatalog,
} from '../api/client'
import type {
  AvailabilityDay,
  Booking,
  MeetingType,
  Slot,
} from '../api/generated'
import { formatCalendarDate, formatSlot } from './bookingTime'

type LoadState = {
  key: string
  status: 'loading' | 'error' | 'ready' | 'not-found'
  meetingType: MeetingType | null
  days: AvailabilityDay[]
  message: string
}

const initialState: LoadState = {
  key: '',
  status: 'loading',
  meetingType: null,
  days: [],
  message: '',
}

function AvailabilityPage() {
  const { typeId } = useParams()
  return <Availability key={typeId} typeId={typeId} />
}

type BookingState =
  | { status: 'selecting' }
  | {
      status: 'confirming'
      slot: Slot
      topic: string
      submitting: boolean
      message?: string
      topicError?: string
    }
  | { status: 'booked'; booking: Booking }

function Availability({ typeId }: { typeId: string | undefined }) {
  const [bookingState, setBookingState] = useState<BookingState>({
    status: 'selecting',
  })
  const [notice, setNotice] = useState('')
  const [attempt, setAttempt] = useState(0)
  const requestKey = `${typeId ?? ''}:${attempt}`
  const [loadedState, setState] = useState<LoadState>(initialState)
  const [selectedDate, setSelectedDate] = useState('')

  useEffect(() => {
    if (!typeId) {
      return
    }
    let active = true
    const key = `${typeId}:${attempt}`

    Promise.all([getMeetingTypeCatalog(), getAvailability(typeId)])
      .then(([catalog, availability]) => {
        if (!active) {
          return
        }
        const meetingType = catalog.items.find((item) => item.id === typeId)
        if (!meetingType) {
          setState({
            key,
            status: 'not-found',
            meetingType: null,
            days: [],
            message: '',
          })
          return
        }
        const firstAvailableDay = availability.days.find(
          (day) => day.slots.length > 0,
        )
        setState({
          key,
          status: 'ready',
          meetingType,
          days: availability.days,
          message: '',
        })
        setSelectedDate((current) =>
          availability.days.some(
            (day) => day.date === current && day.slots.length > 0,
          )
            ? current
            : (firstAvailableDay?.date ?? ''),
        )
      })
      .catch((error: unknown) => {
        if (!active) {
          return
        }
        if (
          error instanceof ApiClientError &&
          error.status === 404 &&
          error.apiError?.code === 'meeting_type_not_found'
        ) {
          setState({
            key,
            status: 'not-found',
            meetingType: null,
            days: [],
            message: '',
          })
          return
        }
        const message =
          error instanceof ApiClientError
            ? error.message
            : 'Не удалось загрузить доступность'
        setState({
          key,
          status: 'error',
          meetingType: null,
          days: [],
          message,
        })
      })

    return () => {
      active = false
    }
  }, [typeId, attempt])

  const state: LoadState = !typeId
    ? {
        key: requestKey,
        status: 'not-found',
        meetingType: null,
        days: [],
        message: '',
      }
    : loadedState.key === requestKey
      ? loadedState
      : { ...initialState, key: requestKey }

  const selectedDay = state.days.find((day) => day.date === selectedDate)
  const hasAnySlots = state.days.some((day) => day.slots.length > 0)

  async function confirmBooking() {
    if (
      !typeId ||
      bookingState.status !== 'confirming' ||
      bookingState.submitting
    ) {
      return
    }
    const { slot, topic } = bookingState
    setBookingState({ status: 'confirming', slot, topic, submitting: true })
    try {
      const booking = await createBooking({
        meetingTypeId: typeId,
        start: slot.start,
        topic,
      })
      setBookingState({ status: 'booked', booking })
    } catch (error: unknown) {
      if (error instanceof ApiClientError) {
        const apiError = error.apiError
        const conflict = error.status === 409 && apiError?.code === 'slot_taken'
        const stale =
          error.status === 422 &&
          apiError?.code === 'validation_failed' &&
          typeof apiError.fields?.start === 'string'
        const missing =
          error.status === 404 && apiError?.code === 'meeting_type_not_found'
        if (conflict || stale || missing) {
          setBookingState({ status: 'selecting' })
          setNotice(
            conflict
              ? 'Это время уже занято. Выберите другое.'
              : stale
                ? 'Выбранное время больше недоступно. Выберите другое.'
                : '',
          )
          setAttempt((value) => value + 1)
          return
        }
        const topicFieldError = apiError?.fields?.topic
        if (
          error.status === 422 &&
          apiError?.code === 'validation_failed' &&
          typeof topicFieldError === 'string'
        ) {
          // A topic error stays on the confirmation step, unlike fields.start.
          setBookingState({
            status: 'confirming',
            slot,
            topic,
            submitting: false,
            topicError: topicFieldError,
          })
          return
        }
      }
      setBookingState({
        status: 'confirming',
        slot,
        topic,
        submitting: false,
        message:
          'Не удалось подтвердить запись. Если ответ потерялся, время уже может быть занято.',
      })
    }
  }

  function updateTopic(value: string) {
    setBookingState((current) =>
      current.status === 'confirming'
        ? { ...current, topic: value, topicError: undefined }
        : current,
    )
  }

  if (bookingState.status === 'booked') {
    const { booking } = bookingState
    return (
      <section className="card">
        <h1>Вы записаны</h1>
        <p>{booking.meetingType.name}</p>
        <p>
          {formatCalendarDate(booking.start.slice(0, 10))} —{' '}
          {formatSlot(booking)}
        </p>
        <p>
          <Link className="button" to="/book">
            В каталог
          </Link>
        </p>
        <Link className="back-link" to="/">
          На главную
        </Link>
      </section>
    )
  }

  if (bookingState.status === 'confirming' && state.meetingType) {
    const { slot, topic, submitting, message, topicError } = bookingState
    return (
      <section className="card">
        <h1>Подтверждение бронирования</h1>
        <p>{state.meetingType.name}</p>
        <p>
          {formatCalendarDate(slot.start.slice(0, 10))} — {formatSlot(slot)}
        </p>
        {message && <p role="alert">{message}</p>}
        <div className="field">
          <label htmlFor="booking-topic">Тема разговора</label>
          <input
            id="booking-topic"
            name="topic"
            type="text"
            value={topic}
            autoComplete="off"
            disabled={submitting}
            aria-invalid={topicError ? true : undefined}
            aria-describedby={
              topicError
                ? 'booking-topic-hint booking-topic-error'
                : 'booking-topic-hint'
            }
            onChange={(event) => updateTopic(event.target.value)}
          />
          <p className="field-hint" id="booking-topic-hint">
            Необязательно, до 200 символов.
          </p>
          {topicError && (
            <p className="field-error" id="booking-topic-error">
              {topicError}
            </p>
          )}
        </div>
        <p>
          <button
            className="button"
            type="button"
            disabled={submitting}
            onClick={() => void confirmBooking()}
          >
            Подтвердить бронирование
          </button>
        </p>
        <button
          className="slot-button"
          type="button"
          disabled={submitting}
          onClick={() => setBookingState({ status: 'selecting' })}
        >
          Изменить время
        </button>
      </section>
    )
  }

  return (
    <section className="card">
      {notice && <p role="alert">{notice}</p>}
      {state.status === 'loading' && (
        <>
          <h1>Доступность времени</h1>
          <p role="status">Загружаем доступное время…</p>
        </>
      )}

      {state.status === 'error' && (
        <>
          <h1>Доступность времени</h1>
          <div className="catalog-state" role="alert">
            <p>Не удалось загрузить доступное время.</p>
            <p>{state.message}</p>
            <button
              className="button"
              type="button"
              onClick={() => {
                setAttempt((value) => value + 1)
              }}
            >
              Повторить
            </button>
          </div>
        </>
      )}

      {state.status === 'not-found' && (
        <div className="catalog-state">
          <h1>Такого типа встреч нет</h1>
          <p>Проверьте ссылку или выберите тип встречи в каталоге.</p>
          <Link className="button" to="/book">
            В каталог
          </Link>
        </div>
      )}

      {state.status === 'ready' && state.meetingType && (
        <>
          <h1>{state.meetingType.name}</h1>
          {state.meetingType.description && (
            <p className="lead">{state.meetingType.description}</p>
          )}
          <p className="meeting-duration">
            {state.meetingType.durationMinutes} минут
          </p>
          <p className="lead">Время показано в часовом поясе владельца.</p>

          {!hasAnySlots && (
            <div className="catalog-state" role="status">
              <h2>Свободного времени нет</h2>
              <p>В ближайшие 14 дней нет свободного времени.</p>
            </div>
          )}

          <h2>Дни</h2>
          <ol className="day-list">
            {state.days.map((day) => (
              <li key={day.date}>
                <button
                  type="button"
                  className={
                    day.date === selectedDate
                      ? 'day-button day-button--selected'
                      : 'day-button'
                  }
                  data-date={day.date}
                  disabled={day.slots.length === 0}
                  aria-pressed={day.date === selectedDate}
                  onClick={() => setSelectedDate(day.date)}
                >
                  {formatCalendarDate(day.date)}
                </button>
              </li>
            ))}
          </ol>

          {hasAnySlots && selectedDay && (
            <>
              <h2>Свободное время на {formatCalendarDate(selectedDay.date)}</h2>
              <ol className="slot-list">
                {selectedDay.slots.map((slot) => (
                  <li key={slot.start}>
                    <button
                      type="button"
                      className="slot-button"
                      data-slot-start={slot.start}
                      onClick={() => {
                        setNotice('')
                        setBookingState({
                          status: 'confirming',
                          slot,
                          topic: '',
                          submitting: false,
                        })
                      }}
                    >
                      {formatSlot(slot)}
                    </button>
                  </li>
                ))}
              </ol>
            </>
          )}

          <Link className="back-link" to="/book">
            Ко всем типам встреч
          </Link>
        </>
      )}
    </section>
  )
}

export default AvailabilityPage
