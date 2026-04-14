import { createReadStream, existsSync } from "node:fs"
import { access } from "node:fs/promises"
import http from "node:http"
import path from "node:path"
import { pipeline } from "node:stream/promises"
import { fileURLToPath } from "node:url"

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const exportDir = path.resolve(__dirname, "..", "out")
const host = process.env.HOSTNAME || "0.0.0.0"
const port = Number.parseInt(process.env.PORT || "3000", 10)
const backendUrl = process.env.BACKEND_URL || "http://127.0.0.1:8083"
const staticRoutePlaceholder = "__route__"
const dynamicRoutePrefixes = ["/pay/", "/product/"]

const mimeTypes = new Map([
  [".css", "text/css; charset=utf-8"],
  [".gif", "image/gif"],
  [".html", "text/html; charset=utf-8"],
  [".ico", "image/x-icon"],
  [".jpeg", "image/jpeg"],
  [".jpg", "image/jpeg"],
  [".js", "text/javascript; charset=utf-8"],
  [".json", "application/json; charset=utf-8"],
  [".mjs", "text/javascript; charset=utf-8"],
  [".png", "image/png"],
  [".svg", "image/svg+xml"],
  [".txt", "text/plain; charset=utf-8"],
  [".webp", "image/webp"],
  [".woff", "font/woff"],
  [".woff2", "font/woff2"],
  [".xml", "application/xml; charset=utf-8"],
])

function normalizePathname(rawPathname) {
  const normalized = path.posix.normalize(`/${String(rawPathname || "").trim()}`)
  return normalized === "." ? "/" : normalized
}

function fileCandidates(cleanPath) {
  const trimmed = cleanPath.replace(/^\/+/, "")
  if (trimmed === "") {
    return ["index.html"]
  }

  if (path.posix.extname(trimmed) !== "") {
    return [trimmed]
  }

  return [
    path.posix.join(trimmed, "index.html"),
    `${trimmed}.html`,
  ]
}

function expandedRSCFileCandidates(cleanPath) {
  const trimmed = cleanPath.replace(/^\/+/, "")
  const dir = path.posix.dirname(trimmed)
  const file = path.posix.basename(trimmed)

  if (path.posix.extname(file) !== ".txt" || !file.startsWith("__next.")) {
    return []
  }

  const nameWithoutExt = file.slice(0, -4)
  const parts = nameWithoutExt.split(".")
  if (parts.length < 3) {
    return []
  }

  const specialDir = parts.slice(0, 2).join(".")
  const rest = parts.slice(2)
  const targetParts = []
  if (dir !== "." && dir !== "") {
    targetParts.push(dir)
  }
  targetParts.push(specialDir)
  if (rest.length > 1) {
    targetParts.push(...rest.slice(0, -1))
  }
  targetParts.push(`${rest.at(-1)}.txt`)

  return [path.posix.join(...targetParts)]
}

function assetCandidates(cleanPath) {
  return [...new Set([...fileCandidates(cleanPath), ...expandedRSCFileCandidates(cleanPath)])]
}

function replaceDynamicSegmentWithPlaceholder(cleanPath) {
  for (const prefix of dynamicRoutePrefixes) {
    if (!cleanPath.startsWith(prefix) || cleanPath.length <= prefix.length) {
      continue
    }

    const rest = cleanPath.slice(prefix.length)
    const parts = rest.split("/", 2)
    if (!parts[0]) {
      return null
    }

    let placeholderPath = `${prefix}${staticRoutePlaceholder}`
    if (parts.length === 2 && parts[1]) {
      placeholderPath = path.posix.join(placeholderPath, parts[1])
    }

    return placeholderPath
  }

  return null
}

async function assetExists(relativePath) {
  const absolutePath = path.resolve(exportDir, relativePath)
  if (!absolutePath.startsWith(exportDir)) {
    return false
  }

  try {
    await access(absolutePath)
    return true
  } catch {
    return false
  }
}

async function resolveAssetPath(requestPath) {
  const cleanPath = normalizePathname(requestPath)
  if (cleanPath === "/") {
    return { filePath: "index.html", status: 200 }
  }

  for (const candidate of assetCandidates(cleanPath)) {
    if (await assetExists(candidate)) {
      return { filePath: candidate, status: 200 }
    }
  }

  const placeholderPath = replaceDynamicSegmentWithPlaceholder(cleanPath)
  if (placeholderPath) {
    for (const candidate of assetCandidates(placeholderPath)) {
      if (await assetExists(candidate)) {
        return { filePath: candidate, status: 200 }
      }
    }
  }

  if (await assetExists("404.html")) {
    return { filePath: "404.html", status: 404 }
  }

  return { filePath: "index.html", status: 404 }
}

async function readRequestBody(req) {
  if (req.method === "GET" || req.method === "HEAD") {
    return undefined
  }

  const chunks = []
  for await (const chunk of req) {
    chunks.push(chunk)
  }

  if (chunks.length === 0) {
    return undefined
  }

  return Buffer.concat(chunks)
}

async function proxyApiRequest(req, res) {
  const targetUrl = new URL(req.url || "/", backendUrl.endsWith("/") ? backendUrl : `${backendUrl}/`)
  const requestHeaders = new Headers()

  for (const [key, value] of Object.entries(req.headers)) {
    if (!value) {
      continue
    }

    const lowerKey = key.toLowerCase()
    if (["connection", "content-length", "host", "keep-alive", "transfer-encoding"].includes(lowerKey)) {
      continue
    }

    if (Array.isArray(value)) {
      for (const item of value) {
        requestHeaders.append(key, item)
      }
      continue
    }

    requestHeaders.set(key, value)
  }

  const body = await readRequestBody(req)
  const response = await fetch(targetUrl, {
    method: req.method,
    headers: requestHeaders,
    body,
    redirect: "manual",
  })

  res.statusCode = response.status

  const setCookies = response.headers.getSetCookie?.() || []
  if (setCookies.length > 0) {
    res.setHeader("set-cookie", setCookies)
  }

  for (const [key, value] of response.headers.entries()) {
    const lowerKey = key.toLowerCase()
    if (lowerKey === "content-length" || lowerKey === "set-cookie" || lowerKey === "transfer-encoding") {
      continue
    }
    res.setHeader(key, value)
  }

  const payload = Buffer.from(await response.arrayBuffer())
  res.end(payload)
}

async function serveStaticFile(req, res) {
  const { filePath, status } = await resolveAssetPath(new URL(req.url || "/", "http://localhost").pathname)
  const absolutePath = path.resolve(exportDir, filePath)

  if (!absolutePath.startsWith(exportDir) || !existsSync(absolutePath)) {
    res.statusCode = 404
    res.end("Not Found")
    return
  }

  res.statusCode = status
  res.setHeader("Content-Type", mimeTypes.get(path.extname(filePath)) || "application/octet-stream")
  if (filePath.startsWith("_next/static/")) {
    res.setHeader("Cache-Control", "public, max-age=31536000, immutable")
  } else {
    res.setHeader("Cache-Control", "no-cache")
  }

  await pipeline(createReadStream(absolutePath), res)
}

const server = http.createServer(async (req, res) => {
  try {
    const pathname = new URL(req.url || "/", "http://localhost").pathname
    if (pathname === "/api" || pathname.startsWith("/api/")) {
      await proxyApiRequest(req, res)
      return
    }

    await serveStaticFile(req, res)
  } catch (error) {
    console.error("[web] request failed", error)
    if (!res.headersSent) {
      res.statusCode = 500
      res.setHeader("Content-Type", "text/plain; charset=utf-8")
    }
    res.end("Internal Server Error")
  }
})

server.listen(port, host, () => {
  console.log(`[web] serving ${exportDir} on http://${host}:${port} -> proxy ${backendUrl}`)
})
