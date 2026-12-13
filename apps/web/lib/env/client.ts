/*
 * Public environment variables exposed to the browser.
 * Only NEXT_PUBLIC_ variables belong here. Each one is referenced explicitly so
 * Next.js can inline it into the client bundle at build time.
 */
import { z } from "zod"

import { parseEnv } from "./parse-env"

const clientSchema = z.object({
  NEXT_PUBLIC_APP_NAME: z.string().min(1),
  NEXT_PUBLIC_APP_URL: z.url(),
})

export const clientEnv = parseEnv("client", clientSchema, {
  NEXT_PUBLIC_APP_NAME: process.env.NEXT_PUBLIC_APP_NAME,
  NEXT_PUBLIC_APP_URL: process.env.NEXT_PUBLIC_APP_URL,
})

export type ClientEnv = typeof clientEnv
