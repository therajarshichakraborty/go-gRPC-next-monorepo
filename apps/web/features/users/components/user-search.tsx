/*
 * User search feature component.
 * Debounced search box, results table, pagination and the loading, empty and error
 * states. This is the demo feature of the template: remove its import from the home
 * page to drop it without touching anything else.
 */
"use client"

import { useState } from "react"
import {
  ChevronLeftIcon,
  ChevronRightIcon,
  SearchIcon,
  TriangleAlertIcon,
  UsersIcon,
  XIcon,
} from "lucide-react"

import {
  Alert,
  AlertDescription,
  AlertTitle,
} from "@workspace/ui/components/alert"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@workspace/ui/components/empty"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@workspace/ui/components/input-group"
import { Spinner } from "@workspace/ui/components/spinner"

import { useDebounce } from "@/hooks/use-debounce"

import { useSearchUsers } from "../hooks/use-search-users"
import { UserTable, UserTableSkeleton } from "./user-table"

const PAGE_SIZE = 5

export function UserSearch() {
  const [query, setQuery] = useState("")
  const [page, setPage] = useState(1)
  const debouncedQuery = useDebounce(query.trim(), 300)

  const { data, error, isPending, isFetching, refetch } = useSearchUsers({
    q: debouncedQuery,
    page,
    pageSize: PAGE_SIZE,
  })

  const pageInfo = data?.pageInfo
  const firstItem =
    pageInfo && pageInfo.totalItems > 0
      ? (pageInfo.page - 1) * pageInfo.pageSize + 1
      : 0
  const lastItem = pageInfo
    ? Math.min(pageInfo.page * pageInfo.pageSize, pageInfo.totalItems)
    : 0

  function onQueryChange(value: string) {
    setQuery(value)
    setPage(1)
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Search users</CardTitle>
        <CardDescription>
          Find people by name, email or role. Results stream from the Go API
          over gRPC and are cached in Redis.
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <InputGroup>
          <InputGroupAddon>
            <SearchIcon />
          </InputGroupAddon>
          <InputGroupInput
            value={query}
            onChange={(event) => onQueryChange(event.target.value)}
            placeholder="Search by name, email or role..."
            aria-label="Search users"
            maxLength={100}
          />
          <InputGroupAddon align="inline-end">
            {isFetching ? <Spinner /> : null}
            {query ? (
              <InputGroupButton
                size="icon-xs"
                aria-label="Clear search"
                onClick={() => onQueryChange("")}
              >
                <XIcon />
              </InputGroupButton>
            ) : null}
          </InputGroupAddon>
        </InputGroup>

        {error ? (
          <Alert variant="destructive">
            <TriangleAlertIcon />
            <AlertTitle>Unable to load users</AlertTitle>
            <AlertDescription>
              <p>{error.message}</p>
              <Button
                variant="outline"
                size="sm"
                className="mt-2"
                onClick={() => refetch()}
              >
                Try again
              </Button>
            </AlertDescription>
          </Alert>
        ) : isPending ? (
          <UserTableSkeleton rows={PAGE_SIZE} />
        ) : data && data.users.length > 0 ? (
          <UserTable users={data.users} />
        ) : (
          <Empty className="border">
            <EmptyHeader>
              <EmptyMedia variant="icon">
                <UsersIcon />
              </EmptyMedia>
              <EmptyTitle>No users found</EmptyTitle>
              <EmptyDescription>
                Nothing matches &quot;{debouncedQuery}&quot;. Try a different
                name, email or role.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        )}
      </CardContent>
      {pageInfo && pageInfo.totalItems > 0 ? (
        <CardFooter className="flex items-center justify-between gap-4">
          <p className="text-sm text-muted-foreground tabular-nums">
            Showing {firstItem}-{lastItem} of {pageInfo.totalItems}
          </p>
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={!pageInfo.hasPrevious || isFetching}
              onClick={() => setPage((current) => Math.max(1, current - 1))}
            >
              <ChevronLeftIcon />
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={!pageInfo.hasNext || isFetching}
              onClick={() => setPage((current) => current + 1)}
            >
              Next
              <ChevronRightIcon />
            </Button>
          </div>
        </CardFooter>
      ) : null}
    </Card>
  )
}
