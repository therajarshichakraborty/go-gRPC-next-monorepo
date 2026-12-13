/*
 * Request validation helpers.
 * Parses route handler input (query strings, JSON bodies, params) with Zod and
 * throws a 400 ApiError carrying per-field messages when the input is invalid.
 */
import type { NextRequest } from "next/server"
import { z } from "zod"

import { ApiError, type FieldError } from "./api-error"

export function zodToFieldErrors(error: z.ZodError): FieldError[] {
  return error.issues.map((issue) => ({
    field: issue.path.join(".") || "root",
    message: issue.message,
  }))
}

export function validate<TSchema extends z.ZodType>(
  schema: TSchema,
  input: unknown
): z.infer<TSchema> {
  const result = schema.safeParse(input)
  if (!result.success) {
    throw ApiError.badRequest(
      "Validation failed",
      zodToFieldErrors(result.error)
    )
  }
  return result.data
}

export function validateQuery<TSchema extends z.ZodType>(
  request: NextRequest,
  schema: TSchema
): z.infer<TSchema> {
  return validate(schema, Object.fromEntries(request.nextUrl.searchParams))
}

export async function validateBody<TSchema extends z.ZodType>(
  request: NextRequest,
  schema: TSchema
): Promise<z.infer<TSchema>> {
  const body: unknown = await request.json().catch(() => {
    throw ApiError.badRequest("Request body must be valid JSON")
  })
  return validate(schema, body)
}
