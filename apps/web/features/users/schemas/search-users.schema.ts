/*
 * Validation schemas for the user feature.
 * Shared by route handlers (server-side validation) and hooks (typed input), so the
 * rules for searching and fetching users are defined exactly once.
 */
import { z } from "zod"

export const searchUsersSchema = z.object({
  q: z
    .string()
    .trim()
    .max(100, "Search must be 100 characters or less")
    .default(""),
  page: z.coerce.number().int().min(1).default(1),
  pageSize: z.coerce.number().int().min(1).max(100).default(10),
})

export const userIdSchema = z.object({
  id: z.uuid("Invalid user id"),
})

export type SearchUsersInput = z.infer<typeof searchUsersSchema>
export type UserIdInput = z.infer<typeof userIdSchema>
