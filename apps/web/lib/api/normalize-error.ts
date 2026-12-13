/*
 * Converts any thrown value into an ApiError.
 * Handles ApiError, Zod validation errors and gRPC/Connect errors coming from the
 * Go API, mapping each to the right HTTP status. Unknown errors become a generic
 * 500 so internal details never reach the client.
 */
import "server-only"

import { Code, ConnectError } from "@connectrpc/connect"
import { ValidationErrorDetailSchema } from "@workspace/proto/common/v1/errors_pb"
import { ZodError } from "zod"

import { ApiError, type ErrorCode } from "./api-error"
import { zodToFieldErrors } from "./validate"

const connectCodeMap: Partial<
  Record<Code, { status: number; code: ErrorCode }>
> = {
  [Code.InvalidArgument]: { status: 400, code: "INVALID_ARGUMENT" },
  [Code.OutOfRange]: { status: 400, code: "INVALID_ARGUMENT" },
  [Code.Unauthenticated]: { status: 401, code: "UNAUTHENTICATED" },
  [Code.PermissionDenied]: { status: 403, code: "PERMISSION_DENIED" },
  [Code.NotFound]: { status: 404, code: "NOT_FOUND" },
  [Code.AlreadyExists]: { status: 409, code: "ALREADY_EXISTS" },
  [Code.FailedPrecondition]: { status: 412, code: "FAILED_PRECONDITION" },
  [Code.ResourceExhausted]: { status: 429, code: "RESOURCE_EXHAUSTED" },
  [Code.Unavailable]: { status: 503, code: "UNAVAILABLE" },
  [Code.DeadlineExceeded]: { status: 504, code: "DEADLINE_EXCEEDED" },
}

export function normalizeError(error: unknown): ApiError {
  if (error instanceof ApiError) {
    return error
  }
  if (error instanceof ZodError) {
    return ApiError.badRequest("Validation failed", zodToFieldErrors(error))
  }
  if (error instanceof ConnectError) {
    const mapped = connectCodeMap[error.code]
    if (mapped) {
      const fields = error
        .findDetails(ValidationErrorDetailSchema)
        .flatMap((detail) => detail.violations)
        .map((violation) => ({
          field: violation.field,
          message: violation.description,
        }))
      return new ApiError(mapped.status, mapped.code, error.rawMessage, fields)
    }
  }
  return ApiError.internal()
}
