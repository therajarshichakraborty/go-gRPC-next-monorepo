/*
 * GET /api/users/:id
 * Validates the id route parameter and fetches a single user from the Go API.
 */
import { userIdSchema } from "@/features/users/schemas/search-users.schema"
import { getUserById } from "@/features/users/server/user.service"
import { ApiError } from "@/lib/api/api-error"
import { ApiResponse } from "@/lib/api/api-response"
import { asyncHandler } from "@/lib/api/async-handler"
import { validate } from "@/lib/api/validate"

export const GET = asyncHandler<RouteContext<"/api/users/[id]">>(
  async (_request, context) => {
    const input = validate(userIdSchema, await context.params)
    const user = await getUserById(input)
    if (!user) {
      throw ApiError.notFound("User")
    }
    return ApiResponse.success(user)
  }
)
