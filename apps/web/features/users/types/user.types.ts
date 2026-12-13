/*
 * Serializable user types used by the UI.
 * Protobuf messages are mapped into these plain objects on the server so client
 * components receive JSON-friendly data with no protobuf runtime dependency.
 */
export interface UserDto {
  id: string
  name: string
  email: string
  role: string
  createdAt: string | null
  updatedAt: string | null
}

export interface PageInfoDto {
  page: number
  pageSize: number
  totalItems: number
  totalPages: number
  hasNext: boolean
  hasPrevious: boolean
}

export interface SearchUsersResult {
  users: UserDto[]
  pageInfo: PageInfoDto
}
