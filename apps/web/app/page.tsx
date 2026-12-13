/*
 * Home page.
 * Introduces the template and renders the demo user search feature. Replace the
 * UserSearch import with your own features when building on the template.
 */
import { Badge } from "@workspace/ui/components/badge"

import { UserSearch } from "@/features/users"

export default function HomePage() {
  return (
    <main className="mx-auto flex w-full max-w-5xl flex-col gap-8 px-4 py-10 sm:px-6 sm:py-14">
      <section className="flex flex-col gap-3">
        <Badge variant="secondary" className="w-fit">
          Demo feature
        </Badge>
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
          User directory
        </h1>
        <p className="max-w-2xl text-muted-foreground">
          A full vertical slice: Next.js route handler, gRPC client, Go service
          with repository, service and controller layers, PostgreSQL storage and
          Redis caching.
        </p>
      </section>
      <UserSearch />
    </main>
  )
}
