#!/usr/bin/env bash
# T08: altera o dono de um imóvel direto no arquivo da cadeia de um nó, sem recalcular os hashes.
# Depois, a página Integridade (ou GET /validate no nó) aponta o bloco inválido.
#
# Uso: ./scripts/adulterar-bloco.sh <nó> <proprietário-atual> <proprietário-falso>
# Ex.: ./scripts/adulterar-bloco.sh blockchain2 "Maria Silva" "Mallory"
#
# Para desfazer numa réplica: docker compose restart <nó> (ela volta com a cadeia do coordenador).

set -euo pipefail

if [[ $# -ne 3 ]]; then
    sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
fi

NO="$1" ATUAL="$2" FALSO="$3"
cd "$(dirname "$0")/.."

if ! docker compose exec -T "$NO" grep -q "\"proprietario\": \"$ATUAL\"" /data/blockchain.json; then
    echo "\"$ATUAL\" não aparece como proprietário na cadeia de $NO" >&2
    exit 1
fi
docker compose exec -T "$NO" sed -i "s/\"proprietario\": \"$ATUAL\"/\"proprietario\": \"$FALSO\"/" /data/blockchain.json
echo "Cadeia de $NO adulterada: \"$ATUAL\" virou \"$FALSO\" sem recalcular os hashes."
