# Registro de Imóveis em Blockchain

Trabalho prático de Sistemas Distribuídos (IFCE Maracanaú): o enunciado está em `TrabalhoSDs.pdf`.

## Commits

- Format: `<type>[optional scope]: <short description>` (Conventional Commits).
- One line only, no body.
- Always in simple English.

## Build and test

- Go 1.26; standard library only, unless there is a clear reason.
- All tests live in `tests/`; there are no unit tests next to the packages. `go test ./...` runs the architecture test.
- `E2E=1 go test ./tests/...` runs the T01–T10 scenarios (without `E2E=1` they are skipped); the cluster must be up (`docker compose up --build`).
- Port 8080 is taken by another project on this machine: run with `APP_PORT=8090`.
- After changing `arch/`, regenerate this file with `:ArchAgents` (or `nvim --clean -l ~/p/arch.nvim/bin/arch.lua agents .`) and keep `tests/arquitetura_test.go` in sync with the arrows.

<!-- arch.nvim:begin -->
## Architecture

Generated from `arch/` (LikeC4) by arch.nvim (`:ArchAgents`). Do not edit this section; change the model and regenerate.

The model in `arch/` is the source of truth. Each component below owns some directories, and code in one
component may only import another component when the model has an arrow between them.

- Before importing code from another component, check its **May import** list.
- If the import is not allowed, do not add it. Solve it with the allowed dependencies, or propose the
  new arrow in the component's `.c4` file under `arch/` and ask before changing the model.
- Follow the **Rules** of every component you change.
- New code must live in a directory owned by a component (`metadata { code '...' }`).

### haproxy.cfg (`imoveis.haproxy.cfg`)

Configuração do balanceador

- **Owns:** `haproxy`
- **May import:** nothing
- **Must not import:** `blockchain`, `cmd/node`, `node`, `tests`, `scripts`, `cmd/web`, `web`
- **Imported by:** nothing
- **Rules:**
  - balance roundrobin entre web1 e web2 (RD01)
  - option httpchk GET /health com check periódico; instância fora sai da rotação (RD02)

### blockchain (`imoveis.no.blockchain`)

Bloco, hash SHA-256, gênese, validação, persistência JSON e consultas sobre a cadeia

- **Owns:** `blockchain`
- **May import:** nothing
- **Must not import:** `haproxy`, `cmd/node`, `node`, `tests`, `scripts`, `cmd/web`, `web`
- **Imported by:** `node`, `tests`, `scripts`, `web`
- **Rules:**
  - Biblioteca pura: só stdlib, sem net/http e sem saber se o nó é coordenador ou réplica
  - Block tem os campos index, timestamp, data, previousHash e hash, com essas tags JSON (seção 5.1)
  - Hash = SHA-256 em hex de index|timestamp|data (JSON)|previousHash, sempre nessa ordem; o próprio hash fica de fora (5.2)
  - Bloco gênese fixo (timestamp constante), idêntico em todos os nós (5.3)
  - Validate confere o hash de cada bloco, o previousHash e o index sequencial, e devolve o primeiro bloco inválido com o motivo (5.5)
  - Só existe Append no fim da cadeia; nenhuma função altera ou remove bloco existente (RF03)
  - Persistência em um arquivo JSON com escrita atômica: arquivo temporário + rename (5.4)
  - Imóveis com dono atual e histórico de um imóvel são derivados da cadeia; não existe outra fonte de dados (RF02, RF04)

### cmd/node (`imoveis.no.cmdnode`)

main do nó da blockchain

- **Owns:** `cmd/node`
- **May import:** `node`
- **Must not import:** `haproxy`, `blockchain`, `tests`, `scripts`, `cmd/web`, `web`
- **Imported by:** nothing
- **Rules:**
  - Só main.go: lê as variáveis de ambiente, monta o node e sobe o servidor; nenhuma lógica

### node (`imoveis.no.node`)

API REST do nó: coordenador ordena e replica; réplica recebe blocos e se recupera

- **Owns:** `node`
- **May import:** `blockchain`
- **Must not import:** `haproxy`, `cmd/node`, `tests`, `scripts`, `cmd/web`, `web`
- **Imported by:** `cmd/node`, `tests`, `scripts`
- **Rules:**
  - O papel (coordenador ou réplica), o id do nó e as URLs dos outros nós vêm de variáveis de ambiente
  - Todo nó responde GET /health, /chain, /validate, /imoveis e /imoveis/{id}/historico
  - Só o coordenador aceita POST /blocks; as escritas passam por um único mutex, uma de cada vez (RD04)
  - O coordenador valida a operação antes de montar o bloco: id de imóvel único, imóvel existente na transferência, novo dono diferente do atual
  - Confirmação por maioria (RD05): o coordenador envia o bloco às réplicas e só grava na própria cadeia com pelo menos 1 ack; sem ack, não grava e responde 503
  - Réplica: POST /replicate só aceita o bloco que encaixa no fim da cadeia local; se não encaixa, responde 409 e ressincroniza
  - Recuperação (RD06): ao subir, a réplica pede GET /chain ao coordenador, valida e só então substitui a cópia local; se o coordenador estiver fora, tenta de novo
  - A recuperação só roda no boot ou após 409: uma cadeia adulterada continua visível em /validate (T08)
  - Chamadas HTTP entre nós sempre com timeout curto

### Testes (`imoveis.tests`)

Arquitetura, cenários T01–T10 e scripts de demonstração

- **Owns:** `tests`, `scripts`
- **May import:** `blockchain`, `node`, `web`
- **Must not import:** `haproxy`, `cmd/node`, `cmd/web`
- **Imported by:** nothing
- **Rules:**
  - Todos os testes ficam em tests/; não há testes ao lado dos pacotes
  - tests/arquitetura_test.go lê os imports com go/parser e garante as setas deste modelo: mudou uma seta, mude o teste
  - Cenários da seção 9 em tests/, um arquivo por cenário no padrão tNN_nome_test.go, só com E2E=1, contra o docker compose
  - scripts/ tem os comandos de demonstração (docker compose stop/start, adulterar bloco) para a apresentação

### cmd/web (`imoveis.web.cmdweb`)

main da aplicação web

- **Owns:** `cmd/web`
- **May import:** `web`
- **Must not import:** `haproxy`, `blockchain`, `cmd/node`, `node`, `tests`, `scripts`
- **Imported by:** nothing
- **Rules:**
  - Só main.go: lê as variáveis de ambiente, monta o web e sobe o servidor; nenhuma lógica

### web (`imoveis.web.web`)

Handlers HTTP e templates: cadastro, listagem, transferência, histórico, blockchain, integridade e nós

- **Owns:** `web`
- **May import:** `blockchain`
- **Must not import:** `haproxy`, `cmd/node`, `node`, `tests`, `scripts`, `cmd/web`
- **Imported by:** `tests`, `scripts`, `cmd/web`
- **Rules:**
  - Sem estado: nenhum dado de imóvel em memória ou disco; tudo vem dos nós a cada requisição (RD08)
  - Fala com os nós só por HTTP REST (RD03); nunca importa node
  - Escrita vai só ao coordenador; leitura tenta o coordenador e cai para as réplicas
  - Usa de blockchain só os tipos (Block, Imovel); nunca Load, Save ou Append
  - Toda página mostra "Requisicao atendida pelo servidor WEB-0X", vindo de SERVER_NAME (RF07)
  - Páginas da seção 7: cadastro, listagem, transferência, histórico, blockchain, integridade por nó e status dos nós (RF01–RF08)
  - GET /health para o health check do HAProxy (RD02)
  - html/template com um layout único; sem framework de frontend
  - Escrita bloqueada (503 do coordenador ou coordenador fora) vira mensagem clara na tela
<!-- arch.nvim:end -->
