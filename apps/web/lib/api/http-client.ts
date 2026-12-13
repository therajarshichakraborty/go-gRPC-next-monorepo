/*
 * Typed browser HTTP client for the app's own route handlers.
 * Unwraps the standard response envelope, returning data and meta on success and
 * throwing an ApiError on failure, so hooks never deal with raw fetch responses.
 */
import { ApiError } from "./api-error"
import type { ApiResult } from "./api-response"

type QueryValue = string | number | boolean | null | undefined

interface RequestOptions {
  params?: Record<string, QueryValue>
  body?: unknown
  signal?: AbortSignal
  headers?: HeadersInit
}

export interface HttpResult<TData, TMeta> {
  data: TData
  meta?: TMeta
}

function buildUrl(path: string, params?: Record<string, QueryValue>) {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params ?? {})) {
    if (value !== undefined && value !== null && value !== "") {
      search.set(key, String(value))
    }
  }
  const query = search.toString()
  return query ? `${path}?${query}` : path
}

async function request<TData, TMeta = undefined>(
  method: string,
  path: string,
  options: RequestOptions = {}
): Promise<HttpResult<TData, TMeta>> {
  let response: Response
  try {
    response = await fetch(buildUrl(path, options.params), {
      method,
      signal: options.signal,
      headers: {
        Accept: "application/json",
        ...(options.body !== undefined
          ? { "Content-Type": "application/json" }
          : {}),
        ...options.headers,
      },
      body:
        options.body !== undefined ? JSON.stringify(options.body) : undefined,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      throw error
    }
    throw ApiError.unavailable("Network error, please try again")
  }

  const payload = (await response.json().catch(() => null)) as ApiResult<
    TData,
    TMeta
  > | null

  if (!payload) {
    throw new ApiError(
      response.status,
      "INTERNAL",
      "Unexpected server response"
    )
  }
  if (!payload.success) {
    throw ApiError.fromJSON(response.status, payload.error)
  }
  return { data: payload.data, meta: payload.meta }
}

export const httpClient = {
  get: <TData, TMeta = undefined>(path: string, options?: RequestOptions) =>
    request<TData, TMeta>("GET", path, options),
  post: <TData, TMeta = undefined>(path: string, options?: RequestOptions) =>
    request<TData, TMeta>("POST", path, options),
  put: <TData, TMeta = undefined>(path: string, options?: RequestOptions) =>
    request<TData, TMeta>("PUT", path, options),
  patch: <TData, TMeta = undefined>(path: string, options?: RequestOptions) =>
    request<TData, TMeta>("PATCH", path, options),
  delete: <TData, TMeta = undefined>(path: string, options?: RequestOptions) =>
    request<TData, TMeta>("DELETE", path, options),
}
