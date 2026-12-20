import {
  createBooking as createBookingRequest,
  createMeetingType as createMeetingTypeRequest,
  getAvailability as getAvailabilityRequest,
  listMeetingTypes,
  listPastBookings,
  listUpcomingBookings,
  type ApiError,
  type AvailabilityDay,
  type AvailabilityResponse,
  type Booking,
  type BookingList,
  type CreateBookingRequest,
  type CreateMeetingTypeRequest,
  type MeetingType,
  type MeetingTypeList,
  type PastBookingList,
  type Slot,
} from './generated'
import { apiClient } from './runtime'

export type ApiErrorKind = 'http' | 'network' | 'unexpected'

type SDKResult<T> = {
  data?: T
  error?: unknown
  response?: Response
}

export class ApiClientError extends Error {
  readonly kind: ApiErrorKind
  readonly status?: number
  readonly apiError?: ApiError

  constructor(
    kind: ApiErrorKind,
    message: string,
    options: { status?: number; apiError?: ApiError; cause?: unknown } = {},
  ) {
    super(message, { cause: options.cause })
    this.name = 'ApiClientError'
    this.kind = kind
    this.status = options.status
    this.apiError = options.apiError
  }
}

function isApiError(value: unknown): value is ApiError {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const candidate = value as Record<string, unknown>
  return (
    typeof candidate.code === 'string' && typeof candidate.message === 'string'
  )
}

function isMeetingType(value: unknown): value is MeetingType {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const candidate = value as Record<string, unknown>
  return (
    typeof candidate.id === 'string' &&
    typeof candidate.name === 'string' &&
    typeof candidate.description === 'string' &&
    typeof candidate.durationMinutes === 'number'
  )
}

function isMeetingTypeList(value: unknown): value is MeetingTypeList {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const items = (value as Record<string, unknown>).items
  return Array.isArray(items) && items.every(isMeetingType)
}

function isSlot(value: unknown): value is Slot {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const candidate = value as Record<string, unknown>
  return (
    typeof candidate.start === 'string' && typeof candidate.end === 'string'
  )
}

function isAvailabilityDay(value: unknown): value is AvailabilityDay {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const candidate = value as Record<string, unknown>
  return (
    typeof candidate.date === 'string' &&
    Array.isArray(candidate.slots) &&
    candidate.slots.every(isSlot)
  )
}

function isAvailabilityResponse(value: unknown): value is AvailabilityResponse {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const days = (value as Record<string, unknown>).days
  return Array.isArray(days) && days.every(isAvailabilityDay)
}

export function unwrap<T>(
  result: SDKResult<T>,
  isExpectedData: (value: unknown) => value is T,
): T {
  if (result.response === undefined) {
    if (result.error instanceof TypeError) {
      throw new ApiClientError('network', 'Не удалось связаться с сервером', {
        cause: result.error,
      })
    }
    throw new ApiClientError('unexpected', 'Неожиданный ответ сервера', {
      cause: result.error,
    })
  }
  if (!result.response.ok) {
    const apiError = isApiError(result.error) ? result.error : undefined
    throw new ApiClientError(
      'http',
      apiError?.message ?? `Сервер вернул HTTP ${result.response.status}`,
      {
        status: result.response.status,
        apiError,
        cause: result.error,
      },
    )
  }
  if (result.error !== undefined || !isExpectedData(result.data)) {
    throw new ApiClientError('unexpected', 'Неожиданный ответ сервера', {
      status: result.response.status,
      cause: result.error,
    })
  }
  return result.data
}

export async function getMeetingTypeCatalog(): Promise<MeetingTypeList> {
  const result = await listMeetingTypes({ client: apiClient })
  return unwrap(result, isMeetingTypeList)
}

export async function createMeetingType(
  input: CreateMeetingTypeRequest,
): Promise<MeetingType> {
  const result = await createMeetingTypeRequest({
    client: apiClient,
    body: input,
  })
  return unwrap(result, isMeetingType)
}

export async function getAvailability(
  meetingTypeId: string,
): Promise<AvailabilityResponse> {
  const result = await getAvailabilityRequest({
    client: apiClient,
    path: { id: meetingTypeId },
  })
  return unwrap(result, isAvailabilityResponse)
}

function isBooking(value: unknown): value is Booking {
  if (!isSlot(value)) {
    return false
  }
  const candidate = value as Slot & Partial<Booking>
  return (
    typeof candidate.id === 'string' && isMeetingType(candidate.meetingType)
  )
}

export async function createBooking(
  input: CreateBookingRequest,
): Promise<Booking> {
  const result = await createBookingRequest({ client: apiClient, body: input })
  return unwrap(result, isBooking)
}

function isPastBookingList(value: unknown): value is PastBookingList {
  if (!isBookingList(value)) {
    return false
  }
  const { nextCursor } = value as BookingList & Partial<PastBookingList>
  return (
    nextCursor === null || (typeof nextCursor === 'string' && nextCursor !== '')
  )
}

export async function getPastBookings(
  cursor?: string,
  signal?: AbortSignal,
): Promise<PastBookingList> {
  const result = await listPastBookings({
    client: apiClient,
    query: cursor === undefined ? undefined : { cursor },
    signal,
  })
  return unwrap(result, isPastBookingList)
}

function isBookingList(value: unknown): value is BookingList {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const items = (value as Record<string, unknown>).items
  return Array.isArray(items) && items.every(isBooking)
}

export async function getUpcomingBookings(): Promise<BookingList> {
  const result = await listUpcomingBookings({ client: apiClient })
  return unwrap(result, isBookingList)
}
