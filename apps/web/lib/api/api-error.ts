/*
 * ApiError is the single error type of the web app.
 * Route handlers throw it, the async handler serialises it, and the HTTP client
 * rebuilds it in the browser. Error codes mirror the Go API's apperror codes so
 * both sides of the stack speak the same language.
 */
export type ErrorCode =
  | "INVALID_ARGUMENT"
  | "NOT_FOUND"
  | "ALREADY_EXISTS"
  | "UNAUTHENTICATED"
  | "PERMISSION_DENIED"
  | "FAILED_PRECONDITION"
  | "RESOURCE_EXHAUSTED"
  | "UNAVAILABLE"
  | "DEADLINE_EXCEEDED"
  | "INTERNAL"

export interface FieldError {
  field: string
  message: string
}

export interface SerializedApiError {
  code: ErrorCode
  message: string
  fields?: FieldError[]
}

export class ApiError extends Error {
  readonly statusCode: number
  readonly code: ErrorCode
  readonly fields: FieldError[]

  constructor(
    statusCode: number,
    code: ErrorCode,
    message: string,
    fields: FieldError[] = []
  ) {
    super(message)
    this.name = "ApiError"
    this.statusCode = statusCode
    this.code = code
    this.fields = fields
  }

  static badRequest(message = "Invalid request", fields: FieldError[] = []) {
    return new ApiError(400, "INVALID_ARGUMENT", message, fields)
  }

  static unauthorized(message = "Authentication required") {
    return new ApiError(401, "UNAUTHENTICATED", message)
  }

  static forbidden(message = "Permission denied") {
    return new ApiError(403, "PERMISSION_DENIED", message)
  }

  static notFound(resource = "Resource") {
    return new ApiError(404, "NOT_FOUND", `${resource} not found`)
  }

  static conflict(message = "Resource already exists") {
    return new ApiError(409, "ALREADY_EXISTS", message)
  }

  static tooManyRequests(message = "Too many requests") {
    return new ApiError(429, "RESOURCE_EXHAUSTED", message)
  }

  static unavailable(message = "Service unavailable") {
    return new ApiError(503, "UNAVAILABLE", message)
  }

  static timeout(message = "Upstream request timed out") {
    return new ApiError(504, "DEADLINE_EXCEEDED", message)
  }

  static internal(message = "Internal server error") {
    return new ApiError(500, "INTERNAL", message)
  }

  static fromJSON(statusCode: number, error: SerializedApiError) {
    return new ApiError(statusCode, error.code, error.message, error.fields)
  }

  toJSON(): SerializedApiError {
    return {
      code: this.code,
      message: this.message,
      ...(this.fields.length > 0 ? { fields: this.fields } : {}),
    }
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}
