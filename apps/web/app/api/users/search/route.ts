/*
 * GET /api/users/search
 * Backend-for-frontend route that validates the query string, calls the Go
 * UserService over gRPC and returns the result in the standard envelope.
 */
import { searchUsersSchema } from "@/features/users/schemas/search-users.schema"
import { searchUsers } from "@/features/users/server/user.service"
import { ApiResponse } from "@/lib/api/api-response"
import { asyncHandler } from "@/lib/api/async-handler"
import { validateQuery } from "@/lib/api/validate"

export const GET = asyncHandler(async (request) => {
  const input = validateQuery(request, searchUsersSchema)
  const result = await searchUsers(input)
  return ApiResponse.success(result)
})
