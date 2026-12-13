/*
 * Public surface of the user feature.
 * Pages import from here only, which keeps the feature internals private and makes
 * removing or replacing the whole feature a one-line change.
 */
export { UserSearch } from "./components/user-search"
export type { UserDto, SearchUsersResult } from "./types/user.types"
