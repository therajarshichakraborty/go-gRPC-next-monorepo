/*
 * Shared environment parser.
 * Validates a set of variables against a Zod schema and fails fast with a readable
 * list of every invalid variable. Set SKIP_ENV_VALIDATION=true only for tooling
 * such as Docker image builds where runtime secrets are not yet available.
 */
import { z } from "zod"

export function parseEnv<TSchema extends z.ZodType>(
  scope: "server" | "client",
  schema: TSchema,
  values: Record<string, string | undefined>
): z.infer<TSchema> {
  const result = schema.safeParse(values)
  if (result.success) {
    return result.data
  }

  const skip =
    typeof process !== "undefined" && process.env.SKIP_ENV_VALIDATION === "true"
  if (skip) {
    return values as z.infer<TSchema>
  }

  const issues = result.error.issues
    .map((issue) => `  - ${issue.path.join(".")}: ${issue.message}`)
    .join("\n")
  throw new Error(`Invalid ${scope} environment variables:\n${issues}`)
}
