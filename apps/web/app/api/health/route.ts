/*
 * GET /api/health
 * Liveness probe for the web app used by Docker, load balancers and uptime checks.
 */
import { ApiResponse } from "@/lib/api/api-response"
import { asyncHandler } from "@/lib/api/async-handler"

export const dynamic = "force-dynamic"

export const GET = asyncHandler(async () =>
  ApiResponse.success({ status: "ok", service: "web" })
)
