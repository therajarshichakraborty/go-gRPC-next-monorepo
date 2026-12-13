/*
 * Site-wide configuration.
 * Branding, metadata and external links used by the layout and header, derived from
 * validated public environment variables.
 */
import { clientEnv } from "@/lib/env/client"

export const siteConfig = {
  name: clientEnv.NEXT_PUBLIC_APP_NAME,
  url: clientEnv.NEXT_PUBLIC_APP_URL,
  description:
    "Production-ready Turborepo template with a Go gRPC API, a Next.js web app and a shared shadcn/ui design system.",
  links: {
    github: "https://github.com",
  },
}

export type SiteConfig = typeof siteConfig
