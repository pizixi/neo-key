export const STATIC_EXPORT_ROUTE_PARAM = "__route__"

export function resolveRuntimePathParam(
  routeValue: string | undefined,
  pathname: string,
  routePrefix: string
): string {
  if (routeValue && routeValue !== STATIC_EXPORT_ROUTE_PARAM) {
    return decodeURIComponent(routeValue)
  }

  const normalizedPrefix = routePrefix.startsWith("/") ? routePrefix : `/${routePrefix}`
  if (!pathname.startsWith(`${normalizedPrefix}/`)) {
    return ""
  }

  const segment = pathname.slice(normalizedPrefix.length + 1).split("/")[0]
  return decodeURIComponent(segment || "")
}
