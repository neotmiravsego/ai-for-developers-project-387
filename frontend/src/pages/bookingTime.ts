import type { Slot } from '../api/generated'

export function formatCalendarDate(date: string): string {
  const parts = date.split('-')
  if (parts.length !== 3) {
    return date
  }
  const [year, month, day] = parts
  return `${day}.${month}.${year}`
}

function wallTime(value: string): { time: string; offset: string } {
  return { time: value.slice(11, 16), offset: value.slice(19) }
}

export function formatBookingEndpoint(value: string): string {
  const { time, offset } = wallTime(value)
  return `${value.slice(0, 10)} ${time} UTC${offset}`
}

export function formatSlot(slot: Slot): string {
  const start = wallTime(slot.start)
  const end = wallTime(slot.end)
  if (start.offset === end.offset) {
    return `${start.time}–${end.time} UTC${start.offset}`
  }
  return `${start.time} UTC${start.offset} – ${end.time} UTC${end.offset}`
}
