/*
 * React Query hook for searching users.
 * Caches results per query and page, cancels stale requests automatically and keeps
 * the previous page on screen while the next one loads.
 */
"use client"

import { keepPreviousData, useQuery } from "@tanstack/react-query"

import { usersApi } from "../api/users.api"
import type { SearchUsersInput } from "../schemas/search-users.schema"

export const usersQueryKeys = {
  all: ["users"] as const,
  search: (input: SearchUsersInput) =>
    [...usersQueryKeys.all, "search", input] as const,
  detail: (id: string) => [...usersQueryKeys.all, "detail", id] as const,
}

export function useSearchUsers(input: SearchUsersInput) {
  return useQuery({
    queryKey: usersQueryKeys.search(input),
    queryFn: ({ signal }) => usersApi.search(input, signal),
    placeholderData: keepPreviousData,
  })
}
