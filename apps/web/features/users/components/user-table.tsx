/*
 * Presentational table that lists users with avatar, email, role and join date.
 * Also exports the matching loading skeleton so layout never shifts while fetching.
 */
import { Avatar, AvatarFallback } from "@workspace/ui/components/avatar"
import { Badge } from "@workspace/ui/components/badge"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"

import type { UserDto } from "../types/user.types"

const dateFormatter = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "numeric",
  year: "numeric",
})

function initials(name: string) {
  return name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join("")
}

function UserTableShell({ children }: { children: React.ReactNode }) {
  return (
    <div className="overflow-hidden rounded-lg border">
      <Table>
        <TableHeader className="bg-muted/50">
          <TableRow>
            <TableHead className="pl-4">User</TableHead>
            <TableHead>Role</TableHead>
            <TableHead className="pr-4 text-right">Joined</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>{children}</TableBody>
      </Table>
    </div>
  )
}

export function UserTable({ users }: { users: UserDto[] }) {
  return (
    <UserTableShell>
      {users.map((user) => (
        <TableRow key={user.id}>
          <TableCell className="pl-4">
            <div className="flex items-center gap-3">
              <Avatar className="size-9">
                <AvatarFallback className="text-xs font-medium">
                  {initials(user.name)}
                </AvatarFallback>
              </Avatar>
              <div className="flex min-w-0 flex-col">
                <span className="truncate font-medium">{user.name}</span>
                <span className="truncate text-xs text-muted-foreground">
                  {user.email}
                </span>
              </div>
            </div>
          </TableCell>
          <TableCell>
            <Badge variant="secondary">{user.role}</Badge>
          </TableCell>
          <TableCell className="pr-4 text-right text-muted-foreground tabular-nums">
            {user.createdAt
              ? dateFormatter.format(new Date(user.createdAt))
              : "-"}
          </TableCell>
        </TableRow>
      ))}
    </UserTableShell>
  )
}

export function UserTableSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <UserTableShell>
      {Array.from({ length: rows }, (_, index) => (
        <TableRow key={index}>
          <TableCell className="pl-4">
            <div className="flex items-center gap-3">
              <Skeleton className="size-9 rounded-full" />
              <div className="flex flex-col gap-1.5">
                <Skeleton className="h-4 w-32" />
                <Skeleton className="h-3 w-44" />
              </div>
            </div>
          </TableCell>
          <TableCell>
            <Skeleton className="h-5 w-28 rounded-full" />
          </TableCell>
          <TableCell className="pr-4">
            <Skeleton className="ml-auto h-4 w-20" />
          </TableCell>
        </TableRow>
      ))}
    </UserTableShell>
  )
}
