/*
 * Server-side gRPC client factory.
 * Creates one HTTP/2 gRPC transport to the Go API per server process and caches a
 * typed client per service. Features call getClient(Service) instead of building
 * their own transports, so connection pooling is shared across the app.
 */
import "server-only"

import type { DescService } from "@bufbuild/protobuf"
import { createClient, type Client, type Transport } from "@connectrpc/connect"
import { createGrpcTransport } from "@connectrpc/connect-node"

import { serverEnv } from "@/lib/env/server"

const globalForGrpc = globalThis as unknown as {
  grpcTransport?: Transport
  grpcClients?: Map<string, unknown>
}

function getTransport(): Transport {
  globalForGrpc.grpcTransport ??= createGrpcTransport({
    baseUrl: serverEnv.API_GRPC_URL,
    defaultTimeoutMs: serverEnv.API_REQUEST_TIMEOUT_MS,
  })
  return globalForGrpc.grpcTransport
}

export function getClient<TService extends DescService>(
  service: TService
): Client<TService> {
  globalForGrpc.grpcClients ??= new Map()
  const cached = globalForGrpc.grpcClients.get(service.typeName)
  if (cached) {
    return cached as Client<TService>
  }
  const client = createClient(service, getTransport())
  globalForGrpc.grpcClients.set(service.typeName, client)
  return client
}
