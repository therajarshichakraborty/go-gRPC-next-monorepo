/*
 * First-run setup script.
 * Copies every .env.example in the repository to its local counterpart without
 * overwriting files that already exist, so a fresh clone is ready to run.
 */
import { copyFileSync, existsSync } from "node:fs"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

const root = join(dirname(fileURLToPath(import.meta.url)), "..")

const targets = [
  [".env.example", ".env"],
  ["apps/api/.env.example", "apps/api/.env"],
  ["apps/web/.env.example", "apps/web/.env.local"],
]

for (const [source, destination] of targets) {
  const from = join(root, source)
  const to = join(root, destination)
  if (!existsSync(from)) {
    continue
  }
  if (existsSync(to)) {
    console.log(`skip    ${destination} already exists`)
    continue
  }
  copyFileSync(from, to)
  console.log(`created ${destination}`)
}
