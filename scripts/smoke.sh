#!/usr/bin/env bash
# Smoke test da pilha do Docker Compose (gateway + API).
#
# Uso, com a pilha de pé (docker compose up -d --build --wait):
#   bash scripts/smoke.sh
#
# Lê ADMIN_EMAIL e ADMIN_PASSWORD do .env. O gateway aceita 5 tentativas de login por minuto
# por IP e cada execução usa 3, então espere cerca de um minuto entre duas execuções seguidas.
# Não cria viagens: isso chamaria o Open-Meteo e deixaria o teste dependente de rede externa.
set -euo pipefail
trap 'echo "FALHOU na linha $LINENO: $BASH_COMMAND" >&2' ERR

base="${BASE_URL:-http://localhost:8080}"
json='Content-Type: application/json'

if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi
: "${ADMIN_EMAIL:?defina ADMIN_EMAIL no .env}"
: "${ADMIN_PASSWORD:?defina ADMIN_PASSWORD no .env}"

status() { curl -s -o /dev/null -w '%{http_code}' "$@"; }
step() { echo "==> $*"; }

step "a API não está publicada no host (só o gateway recebe tráfego)"
api_container="$(docker compose ps -q api)"
published="$(docker inspect -f '{{range $port, $bindings := .NetworkSettings.Ports}}{{if $bindings}}{{$port}} {{end}}{{end}}' "$api_container")"
if [ -n "$published" ]; then
  echo "A API publica portas no host: $published" >&2
  exit 1
fi

step "health pelo gateway"
curl -fsS "$base/api/health" >/dev/null

step "rotas protegidas exigem token"
[ "$(status "$base/api/trips")" = 401 ]

step "página de login existe e rota desconhecida dá 404"
[ "$(status "$base/login")" = 200 ]
[ "$(status "$base/qualquer-coisa")" = 404 ]

step "cadastro, login e lista de viagens vazia"
email="smoke-$(date +%s)@ci.test"
curl -fsS -X POST "$base/api/auth/register" -H "$json" \
  -d "{\"email\":\"$email\",\"password\":\"senha-forte-1\"}" >/dev/null
token="$(curl -fsS -X POST "$base/api/auth/login" -H "$json" \
  -d "{\"email\":\"$email\",\"password\":\"senha-forte-1\"}" | jq -er .token)"
curl -fsS "$base/api/trips" -H "Authorization: Bearer $token" | jq -e 'length == 0' >/dev/null

step "admin do bootstrap: usuário comum recebe 403, o admin consegue"
admin="$(curl -fsS -X POST "$base/api/auth/login" -H "$json" \
  -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}" | jq -er .token)"
[ "$(status -X DELETE "$base/api/admin/users/999/trips" -H "Authorization: Bearer $token")" = 403 ]
curl -fsS -X DELETE "$base/api/admin/users/999/trips" \
  -H "Authorization: Bearer $admin" | jq -e '.deleted == 0' >/dev/null

echo "smoke test ok"