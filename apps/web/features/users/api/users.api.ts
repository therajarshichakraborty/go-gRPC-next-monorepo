/*
 * Browser API layer for the user feature.
 * Thin typed wrappers around the app's own route handlers, consumed by the React
 * Query hooks of this feature.
 */
import { httpClient } from "@/lib/api/http-client"

import type { SearchUsersInput } from "../schemas/search-users.schema"
import type { SearchUsersResult, UserDto } from "../types/user.types"

export const usersApi = {
  search: async (input: SearchUsersInput, signal?: AbortSignal) => {
    const { data } = await httpClient.get<SearchUsersResult>(
      "/api/users/search",
      { params: input, signal }
    )
    return data
  },
  getById: async (id: string, signal?: AbortSignal) => {
    const { data } = await httpClient.get<UserDto>(
      `/api/users/${encodeURIComponent(id)}`,
      { signal }
    )
    return data
  },
}
