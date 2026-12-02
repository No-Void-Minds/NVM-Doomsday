#!/usr/bin/env bash
# E2E Playwright (Chromium) landing dengan backend di 8082 dan Vite di 5175, keduanya dijalankan Playwright
# sendiri. Tanpa database. Katalog uji: landing/frontend/e2e/fixtures/catalog.json.
# Argumen tambahan diteruskan ke playwright test, misalnya: e2e/landing.spec.ts --headed
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

fail() {
  echo "BERHENTI: $1" >&2
  exit 1
}

command -v go >/dev/null 2>&1 || fail "perintah go tidak ditemukan, pasang Go sesuai landing/backend/go.mod."

# Port terpakai hampir pasti backend atau Vite dev landing dengan katalog asli.
for port in 8082 5175; do
  if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
    fail "port $port sudah dipakai. Hentikan backend atau Vite dev landing dulu, E2E menjalankan servernya sendiri."
  fi
done

cd "$root/landing/frontend"
if [[ ! -d node_modules/@playwright/test ]]; then
  fail "dependency landing belum lengkap, jalankan: npm ci (di landing/frontend/)"
fi
exec npx --no-install playwright test "$@"
