/*
 * asyncHandler wraps every route handler.
 * Route handlers only describe the happy path and throw on failure. This wrapper
 * catches anything thrown, normalises it to an ApiError, logs server faults and
 * returns the standard error envelope with the right status code.
 */
import "server-only"

import type { NextRequest } from "next/server"

import { ApiResponse } from "./api-response"
import { normalizeError } from "./normalize-error"

type RouteHandler<TContext> = (
  request: NextRequest,
  context: TContext
) => Promise<Response>

export function asyncHandler<TContext = unknown>(
  handler: RouteHandler<TContext>
): RouteHandler<TContext> {
  return async (request, context) => {
    try {
      return await handler(request, context)
    } catch (error) {
      const apiError = normalizeError(error)
      if (apiError.statusCode >= 500) {
        console.error(
          `[api] ${request.method} ${request.nextUrl.pathname} failed`,
          error
        )
      }
      return ApiResponse.error(apiError)
    }
  }
}
