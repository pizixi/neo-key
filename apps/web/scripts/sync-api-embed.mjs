import { cpSync, existsSync, mkdirSync, rmSync } from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const webRoot = path.resolve(__dirname, "..")
const repoRoot = path.resolve(webRoot, "..", "..")
const sourceDir = path.join(webRoot, "out")
const targetDir = path.join(repoRoot, "apps", "api-go", "internal", "http", "frontend", "dist")

if (!existsSync(sourceDir)) {
  throw new Error(`Missing frontend export directory: ${sourceDir}`)
}

rmSync(targetDir, { recursive: true, force: true })
mkdirSync(targetDir, { recursive: true })
cpSync(sourceDir, targetDir, { recursive: true })
