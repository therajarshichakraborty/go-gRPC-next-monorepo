/*
 * Maps generated protobuf messages into UI-facing DTOs.
 * Keeps protobuf types on the server side of the boundary and converts timestamps
 * and 64-bit integers into JSON-safe values.
 */
import "server-only"

import { timestampDate, type Timestamp } from "@bufbuild/protobuf/wkt"
import type { PageInfo } from "@workspace/proto/common/v1/pagination_pb"
import type { User } from "@workspace/proto/user/v1/user_pb"

import type { PageInfoDto, UserDto } from "../types/user.types"

function toIso(value?: Timestamp) {
  return value ? timestampDate(value).toISOString() : null
}

export function toUserDto(user: User): UserDto {
  return {
    id: user.id,
    name: user.name,
    email: user.email,
    role: user.role,
    createdAt: toIso(user.createdAt),
    updatedAt: toIso(user.updatedAt),
  }
}

export function toPageInfoDto(pageInfo?: PageInfo): PageInfoDto {
  return {
    page: pageInfo?.page ?? 1,
    pageSize: pageInfo?.pageSize ?? 0,
    totalItems: Number(pageInfo?.totalItems ?? 0),
    totalPages: pageInfo?.totalPages ?? 0,
    hasNext: pageInfo?.hasNext ?? false,
    hasPrevious: pageInfo?.hasPrevious ?? false,
  }
}
