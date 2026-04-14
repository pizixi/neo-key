#!/bin/sh
set -eu

CONFIG_FILE="${ORION_KEY_CONFIG:-/app/config/app.yaml}"

read_yaml_value() {
  section="$1"
  key="$2"
  file="$3"

  awk -v section="$section" -v key="$key" '
    $0 ~ "^[[:space:]]*" section ":[[:space:]]*$" {
      in_section = 1
      next
    }
    in_section && $0 ~ "^[^[:space:]]" {
      in_section = 0
    }
    in_section {
      pattern = "^[[:space:]]+" key ":[[:space:]]*"
      if ($0 ~ pattern) {
        value = $0
        sub(pattern, "", value)
        sub(/[[:space:]]+#.*$/, "", value)
        gsub(/^[[:space:]]+|[[:space:]]+$/, "", value)
        gsub(/^"/, "", value)
        gsub(/"$/, "", value)
        print value
        exit
      }
    }
  ' "$file"
}

if [ -f "$CONFIG_FILE" ]; then
  if [ -z "${PORT:-}" ]; then
    PORT="$(read_yaml_value web port "$CONFIG_FILE")"
  fi
  if [ -z "${BACKEND_URL:-}" ]; then
    BACKEND_URL="$(read_yaml_value web backend_url "$CONFIG_FILE")"
  fi
fi

export PORT="${PORT:-3000}"
export BACKEND_URL="${BACKEND_URL:-http://127.0.0.1:8083}"
export HOSTNAME="${HOSTNAME:-0.0.0.0}"

exec node /app/scripts/serve-export.mjs
