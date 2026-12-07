#!/usr/bin/env bash
# T03: faz requisições seguidas ao HAProxy e mostra qual instância web atendeu cada uma.
#
# Uso: ./scripts/requisicoes.sh [quantidade] [url-base]    (padrão: 10, http://localhost:8080)

set -euo pipefail

QUANTIDADE="${1:-10}"
BASE_URL="${2:-${BASE_URL:-http://localhost:8080}}"

for i in $(seq 1 "$QUANTIDADE"); do
    servidor=$(curl -s -o /dev/null -D - "$BASE_URL/" | tr -d '\r' | sed -n 's/^[Xx]-[Ss]ervidor: //p')
    echo "requisição $i: ${servidor:-sem resposta}"
done
