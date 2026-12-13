/*
 * ApiResponse builds the standard JSON envelope for every route handler.
 * Success and failure payloads share one discriminated shape, identical to the Go
 * API's response envelope, so clients only ever handle a single contract.
 */
import { NextResponse } from "next/server"

import type { ApiError, SerializedApiError } from "./api-error"

export interface ApiSuccess<TData, TMeta = undefined> {
  success: true
  data: TData
  meta?: TMeta
  timestamp: string
}

export interface ApiFailure {
  success: false
  error: SerializedApiError
  timestamp: string
}

export type ApiResult<TData, TMeta = undefined> =
  ApiSuccess<TData, TMeta> | ApiFailure

interface SuccessOptions<TMeta> {
  status?: number
  meta?: TMeta
  headers?: HeadersInit
}

export class ApiResponse {
  static success<TData, TMeta = undefined>(
    data: TData,
    options: SuccessOptions<TMeta> = {}
  ) {
    const body: ApiSuccess<TData, TMeta> = {
      success: true,
      data,
      ...(options.meta !== undefined ? { meta: options.meta } : {}),
      timestamp: new Date().toISOString(),
    }
    return NextResponse.json(body, {
      status: options.status ?? 200,
      headers: options.headers,
    })
  }

  static created<TData>(data: TData) {
    return ApiResponse.success(data, { status: 201 })
  }

  static noContent() {
    return new NextResponse(null, { status: 204 })
  }

  static error(error: ApiError) {
    const body: ApiFailure = {
      success: false,
      error: error.toJSON(),
      timestamp: new Date().toISOString(),
    }
    return NextResponse.json(body, { status: error.statusCode })
  }
}
