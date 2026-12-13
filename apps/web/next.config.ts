/*
 * Next.js configuration.
 * Validates all environment variables at startup and build time, transpiles the
 * shared workspace packages and emits a standalone server for small Docker images.
 */
import path from "node:path"

import type { NextConfig } from "next"

import "./lib/env/client"
import "./lib/env/server"

const nextConfig: NextConfig = {
  output: "standalone",
  outputFileTracingRoot: path.join(import.meta.dirname, "../../"),
  transpilePackages: ["@workspace/ui", "@workspace/proto"],
  poweredByHeader: false,
  reactStrictMode: true,
}

export default nextConfig
