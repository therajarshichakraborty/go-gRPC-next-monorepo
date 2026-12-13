/*
 * Server-side user service.
 * The only place in the web app that talks to the Go UserService over gRPC. Route
 * handlers and server components call these functions and receive plain DTOs.
 */
import "server-only"

import { UserService } from "@workspace/proto/user/v1/user_pb"

import { getClient } from "@/lib/grpc/client"

import type {
  SearchUsersInput,
  UserIdInput,
} from "../schemas/search-users.schema"
import type { SearchUsersResult, UserDto } from "../types/user.types"
import { toPageInfoDto, toUserDto } from "./user.mapper"

const userClient = () => getClient(UserService)

export async function searchUsers(
  input: SearchUsersInput
): Promise<SearchUsersResult> {
  const response = await userClient().searchUsers({
    query: input.q,
    pagination: { page: input.page, pageSize: input.pageSize },
  })
  return {
    users: response.users.map(toUserDto),
    pageInfo: toPageInfoDto(response.pageInfo),
  }
}

export async function getUserById(input: UserIdInput): Promise<UserDto | null> {
  const response = await userClient().getUser({ id: input.id })
  return response.user ? toUserDto(response.user) : null
}
