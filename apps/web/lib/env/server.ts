/*
 * Server-only environment variables.
 * Validated once at startup by next.config.ts and imported by route handlers and
 * server modules. Never import this file from a client component.
 */
import { z } from "zod"

import { parseEnv } from "./parse-env"

const serverSchema = z.object({
  NODE_ENV: z
    .enum(["development", "test", "production"])
    .default("development"),
  API_GRPC_URL: z.url(),
  API_REQUEST_TIMEOUT_MS: z.coerce.number().int().positive().default(10000),
})

export const serverEnv = parseEnv("server", serverSchema, {
  NODE_ENV: process.env.NODE_ENV,
  API_GRPC_URL: process.env.API_GRPC_URL,
  API_REQUEST_TIMEOUT_MS: process.env.API_REQUEST_TIMEOUT_MS,
})

export type ServerEnv = typeof serverEnv
