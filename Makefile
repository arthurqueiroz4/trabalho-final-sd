# Rodar local, sem Docker: um processo por terminal, nesta ordem.
#   make coordenador
#   make replica N=2
#   make replica N=3
#   make web N=1        (e make web N=2, se quiser a segunda instância)
# Os nós ficam em localhost:7001..7003 e a web em localhost:7081, 7082
# (as portas 9001..9003 e 8090 são do cluster Docker).
# Cada nó guarda a cadeia em data/blockchainN.json.

N ?= 2
NODES = http://localhost:7001,http://localhost:7002,http://localhost:7003

.PHONY: coordenador replica web limpar up down test e2e

coordenador:
	@mkdir -p data
	NODE_ID=blockchain1 ROLE=coordenador ADDR=:7001 DATA_PATH=data/blockchain1.json \
	PEERS=http://localhost:7002,http://localhost:7003 go run ./cmd/node

replica:
	@mkdir -p data
	NODE_ID=blockchain$(N) ROLE=replica ADDR=:700$(N) DATA_PATH=data/blockchain$(N).json \
	COORDINATOR_URL=http://localhost:7001 go run ./cmd/node

web:
	SERVER_NAME=WEB-0$(N) ADDR=:708$(N) NODES=$(NODES) go run ./cmd/web

# Apaga as cadeias locais.
limpar:
	rm -rf data

# Cluster completo no Docker (a porta 8080 está ocupada nesta máquina: a aplicação fica na 8090).
up:
	APP_PORT=8090 docker compose up -d --build

down:
	docker compose down

test:
	go test ./...

e2e:
	E2E=1 BASE_URL=http://localhost:8090 go test -count=1 -v ./tests
