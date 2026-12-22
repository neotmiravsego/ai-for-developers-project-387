import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Calendar API" })
namespace Calendar;

model HealthStatus {
  status: "ok";
}

model MeetingType {
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9]+(?:-[a-z0-9]+)*$")
  id: string;

  @minLength(1)
  @maxLength(80)
  name: string;

  @maxLength(500)
  description: string;

  @minValue(15)
  @maxValue(480)
  durationMinutes: int32;
}

model CreateMeetingTypeRequest {
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9]+(?:-[a-z0-9]+)*$")
  id: string;

  @doc("After trimming, 1–80 Unicode code points.")
  name: string;

  @doc("After trimming, up to 500 Unicode code points; omitted or null becomes an empty string.")
  description?: string | null;

  @minValue(15)
  @maxValue(480)
  durationMinutes: int32;
}

model MeetingTypeList {
  items: MeetingType[];
}

model Slot {
  start: offsetDateTime;
  end: offsetDateTime;
}

model CreateBookingRequest {
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9]+(?:-[a-z0-9]+)*$")
  meetingTypeId: string;
  start: offsetDateTime;

  @doc("After trimming, up to 200 Unicode code points; omitted, null, empty, or whitespace-only means no topic.")
  topic?: string | null;
}

model Booking {
  id: string;
  start: offsetDateTime;
  end: offsetDateTime;
  meetingType: MeetingType;

  @doc("Trimmed topic, up to 200 Unicode code points; null means no topic.")
  @maxLength(200)
  topic: string | null;
}

model BookingList {
  items: Booking[];
}

model AvailabilityDay {
  date: plainDate;
  slots: Slot[];
}

model AvailabilityResponse {
  days: AvailabilityDay[];
}

enum ApiErrorCode {
  invalidJson: "invalid_json",
  invalidQuery: "invalid_query",
  invalidCursor: "invalid_cursor",
  notFound: "not_found",
  meetingTypeNotFound: "meeting_type_not_found",
  methodNotAllowed: "method_not_allowed",
  meetingTypeExists: "meeting_type_exists",
  slotTaken: "slot_taken",
  validationFailed: "validation_failed",
  internalError: "internal_error",
}

model ApiError {
  code: ApiErrorCode;
  message: string;
  fields?: Record<string>;
}

model InvalidJsonResponse {
  @statusCode statusCode: 400;
  @body error: ApiError;
}

model MeetingTypeNotFoundResponse {
  @statusCode statusCode: 404;
  @body error: ApiError;
}

model MeetingTypeExistsResponse {
  @statusCode statusCode: 409;
  @body error: ApiError;
}

model ValidationFailedResponse {
  @statusCode statusCode: 422;
  @body error: ApiError;
}

model InternalErrorResponse {
  @statusCode statusCode: 500;
  @body error: ApiError;
}

model CreateMeetingTypeResponse {
  @statusCode statusCode: 201;
  @body meetingType: MeetingType;
}

@tag("Health")
@route("/api/health")
@operationId("getHealth")
@get
op getHealth(): HealthStatus | InternalErrorResponse;

@tag("MeetingTypes")
@route("/api/meeting-types")
@operationId("createMeetingType")
@post
op createMeetingType(
  @body body: CreateMeetingTypeRequest,
): CreateMeetingTypeResponse | InvalidJsonResponse | MeetingTypeExistsResponse | ValidationFailedResponse | InternalErrorResponse;

@tag("MeetingTypes")
@route("/api/meeting-types")
@operationId("listMeetingTypes")
@get
op listMeetingTypes(): MeetingTypeList | InternalErrorResponse;

@tag("MeetingTypes")
@route("/api/meeting-types/{id}/availability")
@operationId("getAvailability")
@get
op getAvailability(@path id: string): AvailabilityResponse | MeetingTypeNotFoundResponse | InternalErrorResponse;

model CreateBookingResponse {
  @statusCode statusCode: 201;
  @body booking: Booking;
}

model SlotTakenResponse {
  @statusCode statusCode: 409;
  @body error: ApiError;
}

@tag("Bookings")
@route("/api/bookings")
@operationId("createBooking")
@post
op createBooking(
  @body body: CreateBookingRequest,
): CreateBookingResponse | InvalidJsonResponse | MeetingTypeNotFoundResponse | SlotTakenResponse | ValidationFailedResponse | InternalErrorResponse;

@tag("Bookings")
@route("/api/bookings")
@operationId("listUpcomingBookings")
@get
op listUpcomingBookings(): BookingList | InternalErrorResponse;

model PastBookingList {
  items: Booking[];
  nextCursor: string | null;
}

model InvalidPastBookingQueryResponse {
  @statusCode statusCode: 400;
  @body error: ApiError;
}

// Go binds the decimal text so large positive integers can be capped, not rejected on overflow.
@extension("x-go-type", "string")
@minValue(1)
scalar PastBookingLimit extends integer;

@tag("Bookings")
@route("/api/bookings/past")
@operationId("listPastBookings")
@get
op listPastBookings(
  @doc("Page size. The server caps values above 100.")
  @query limit?: PastBookingLimit = 20,
  @doc("Opaque continuation cursor from the previous page.")
  @query cursor?: string,
): PastBookingList | InvalidPastBookingQueryResponse | InternalErrorResponse;
