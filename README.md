# Registro de Imóveis em Blockchain

Cluster de alta disponibilidade para registrar a propriedade de imóveis e o histórico de transferências,
usando uma blockchain privada simplificada como armazenamento.

Trabalho prático de **Sistemas Distribuídos** (IFCE Campus Maracanaú, 2026.2).

## Integrantes

- Arthur Silva Queiroz

## Tecnologias

Go 1.26 (só a biblioteca padrão: `net/http`, `html/template`, `crypto/sha256`, `encoding/json`) ·
HAProxy 3.0 · Docker e Docker Compose · arquivos JSON em volumes Docker.

## Como subir

Pré-requisitos: **Docker 24+** com **Docker Compose v2**. Não precisa de Go instalado.

```bash
git clone <url-do-repositorio> trabalho-final-sd
cd trabalho-final-sd
docker compose up --build
```

Acesse **http://localhost:8080**.

| Endereço | O quê |
|---|---|
| http://localhost:8080 | aplicação, pelo HAProxy |
| http://localhost:8404 | estatísticas do HAProxy (estado de web1 e web2) |
| http://localhost:9001, 9002, 9003 | API REST de blockchain1, blockchain2 e blockchain3 |

Se alguma porta estiver em uso, troque as portas do host:

```bash
APP_PORT=8090 STATS_PORT=8405 NODE1_PORT=9101 NODE2_PORT=9102 NODE3_PORT=9103 docker compose up --build
```

Para parar, use `docker compose down`. Para apagar também as cadeias, use `docker compose down -v`.

### Sem Docker (Makefile)

Com Go 1.26 instalado, dá para rodar cada parte num terminal:

```bash
make coordenador       # blockchain1 em localhost:7001
make replica N=2       # blockchain2 em localhost:7002
make replica N=3       # blockchain3 em localhost:7003
make web N=1           # WEB-01 em http://localhost:7081 (make web N=2 sobe a WEB-02 na 7082)
```

As cadeias ficam em `data/` (`make limpar` apaga). Sem HAProxy, cada instância web é acessada pela própria porta.
Outros alvos: `make up` e `make down` (cluster Docker), `make test` (unitários) e `make e2e` (T01–T10).

## Arquitetura

```
Usuário → HAProxy (round robin + health check)
            ├─ web1 ─┐
            └─ web2 ─┴─→ blockchain1 (coordenador) ──replica──→ blockchain2, blockchain3
                          leitura: coordenador e, se ele cair, as réplicas
```

São 6 contêineres, todos no `docker-compose.yml`:

| Contêiner | Papel |
|---|---|
| `haproxy` | distribui as requisições entre `web1` e `web2` em round robin (RD01) e tira da rotação a instância que falha no `GET /health` (RD02) |
| `web1`, `web2` | a mesma aplicação web, sem estado; toda informação vem dos nós por HTTP (RD03, RD08) |
| `blockchain1` | nó **coordenador**: valida, cria, ordena e replica os blocos |
| `blockchain2`, `blockchain3` | nós **réplica**: recebem os blocos e se recuperam copiando a cadeia do coordenador |

Cada nó guarda a própria cópia em `/data/blockchain.json`, num volume independente (5.4, RD07).

### Escrita e confirmação por maioria (RD04, RD05)

1. A web envia a operação (`POST /blocks`) ao coordenador, o único que aceita escritas.
2. O coordenador processa uma escrita por vez (mutex) e valida a regra de negócio: id único no cadastro,
   imóvel existente e novo dono diferente na transferência.
3. Monta o bloco e envia a cada réplica (`POST /replicate`).
4. Com pelo menos **uma** confirmação, grava na própria cadeia e responde 201: o bloco está confirmado.
   Sem nenhuma, **não grava** e responde 503. Por isso nenhum bloco sem maioria aparece como registrado.

| Nós disponíveis | Consulta | Escrita |
|---|---|---|
| coordenador e duas réplicas | permitida | permitida |
| coordenador e uma réplica | permitida | permitida |
| só o coordenador | permitida | bloqueada (503: nenhuma réplica confirmou) |
| réplicas sem coordenador | permitida (pelas réplicas) | bloqueada (coordenador indisponível) |
| nenhum nó | bloqueada | bloqueada |

### Recuperação de nós (RD06)

Ao subir, a réplica pede `GET /chain` ao coordenador, valida a cadeia recebida e só então substitui a local.
Se o coordenador estiver fora, tenta de novo a cada 2 segundos e, enquanto isso, responde consultas com o
que tem. Se um bloco replicado não encaixa no fim da cadeia local (a réplica perdeu algum), ela responde 409
e se ressincroniza.

### Blockchain (seção 5)

- Bloco: `index`, `timestamp`, `data`, `previousHash` e `hash`.
- `hash` = SHA-256 de `index|timestamp|data|previousHash` (o `data` em JSON), sempre nessa ordem: o
  próprio `hash` fica de fora e o resultado é determinístico.
- O bloco gênese é fixo, igual em todos os nós.
- A validação confere o gênese, o hash de cada bloco, o `previousHash` e a sequência dos índices, e aponta o
  primeiro bloco inválido.
- A cadeia é lida do disco a cada requisição: uma alteração manual no arquivo aparece na hora na verificação
  de integridade.

### API REST dos nós

| Método e rota | Nó | O quê |
|---|---|---|
| `GET /health` | todos | id, papel e quantidade de blocos |
| `GET /chain` | todos | cadeia completa |
| `GET /validate` | todos | resultado da validação da cópia local |
| `GET /imoveis` | todos | imóveis com o proprietário atual |
| `GET /imoveis/{id}/historico` | todos | blocos de cadastro e transferência do imóvel |
| `POST /blocks` | coordenador | nova operação (`CADASTRO` ou `TRANSFERENCIA`) |
| `POST /replicate` | réplicas | bloco enviado pelo coordenador |

### Páginas da aplicação web (seção 7)

Toda página mostra **"Requisicao atendida pelo servidor WEB-0X"** (RF07), o estado dos três nós e de qual nó
os dados foram lidos. Toda resposta também traz o cabeçalho `X-Servidor`.

| Página | Requisito |
|---|---|
| `/` | listagem com o proprietário atual (RF02) |
| `/cadastro` | cadastro de imóvel (RF01) |
| `/transferencia` | transferência de propriedade (RF03) |
| `/imoveis/{id}` | histórico de proprietários (RF04) |
| `/blockchain` | blocos e hashes, de qualquer nó (RF05) |
| `/integridade` | validação da cópia de cada nó (RF06) |
| `/nos` | disponibilidade dos nós e se consulta e escrita estão permitidas (RF08) |

## Estrutura do projeto

Um pacote Go por módulo:

```
blockchain/   bloco, hash, gênese, validação, arquivo JSON e consultas sobre a cadeia
node/         API REST do nó: coordenador (escrita e replicação) e réplica (recebimento e recuperação)
web/          páginas HTML (html/template) e cliente HTTP dos nós
cmd/node/     main do nó
cmd/web/      main da aplicação web
haproxy/      haproxy.cfg
tests/        teste de arquitetura e cenários T01–T10
scripts/      scripts de demonstração
arch/         modelo da arquitetura em LikeC4
```

As dependências permitidas são `cmd/node → node → blockchain` e `cmd/web → web → blockchain`. A web só usa
os tipos de `blockchain` e nunca importa `node`: fala com os nós só por HTTP.

O modelo em `arch/` tem as views `cluster`, `components` e `requisitos`, e as views dinâmicas
`cadastro` e `transferencia`, que mostram passo a passo cada escrita: web, coordenador, réplicas e volumes. Para abrir o diagrama, use
`npx likec4 start arch`.

## Testes

```bash
go test ./...
```

Roda sem Docker:

- **blockchain**: hash, gênese, validação (dado alterado, hash recalculado, `previousHash` trocado, índice
  pulado, gênese alterado), consultas e regras de negócio;
- **node**: cluster de três nós em `httptest`, cobrindo escrita confirmada, escrita com uma réplica fora,
  escrita bloqueada sem maioria, réplica desatualizada, recuperação, recusa de cadeia adulterada e
  `/validate` com arquivo adulterado;
- **web**: identificação do servidor em toda página, leitura caindo para a réplica e escrita bloqueada;
- **tests/arquitetura_test.go**: garante as setas de `arch/` entre os pacotes e que a web não grava na cadeia.

### Cenários obrigatórios (seção 9)

Com o cluster no ar, os cenários T01–T10 rodam contra ele. Os testes param e religam contêineres com
`docker compose`:

```bash
docker compose up -d --build
E2E=1 go test -v ./tests
```

Se mudou as portas, informe: `E2E=1 BASE_URL=http://localhost:8090 NODE1_URL=... go test ./tests`.

### Demonstração manual

| ID | Como demonstrar | Resultado esperado |
|---|---|---|
| T01 | cadastrar em `/cadastro` | mensagem "confirmado por blockchain1, ..." |
| T02 | transferir em `/transferencia` e abrir o histórico | os dois donos aparecem |
| T03 | `./scripts/requisicoes.sh` | alterna WEB-01 e WEB-02 |
| T04 | `docker compose stop web1` e recarregar a página | só WEB-02 atende |
| T05 | `docker compose stop blockchain3` e cadastrar | escrita confirmada por blockchain1 e blockchain2 |
| T06 | `docker compose stop blockchain2 blockchain3` e cadastrar | "escrita bloqueada: ... não há maioria" |
| T07 | parar `blockchain3`, cadastrar e `docker compose start blockchain3` | `/integridade` mostra os 3 nós com o mesmo número de blocos |
| T08 | `./scripts/adulterar-bloco.sh blockchain2 "Maria Silva" "Mallory"` | `/integridade` aponta o bloco inválido em blockchain2 |
| T09 | `docker compose restart` | os imóveis continuam lá |
| T10 | `docker compose stop blockchain1` | listagem lida de uma réplica; cadastro bloqueado |

Na T08, o nó continua adulterado até ser reiniciado: a réplica só copia a cadeia do coordenador quando sobe
(ou quando recebe um bloco que não encaixa). Por isso, faça a T08 depois da T07 e antes da T09.
