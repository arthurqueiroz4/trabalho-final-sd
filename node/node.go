// Package node é a API REST de um nó da blockchain. O coordenador ordena as escritas e
// replica cada bloco; a réplica recebe os blocos e, ao subir, copia a cadeia do coordenador.
package node

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

const (
	Coordenador = "coordenador"
	Replica     = "replica"
)

type Config struct {
	ID             string
	Role           string   // Coordenador ou Replica
	DataPath       string   // arquivo JSON da cadeia
	Peers          []string // coordenador: URLs das réplicas
	CoordinatorURL string   // réplica: URL do coordenador
}

type Node struct {
	cfg    Config
	client *http.Client
	mu     sync.Mutex // uma escrita por vez no arquivo da cadeia
}

func New(cfg Config) *Node {
	return &Node{cfg: cfg, client: &http.Client{Timeout: 2 * time.Second}}
}

func (n *Node) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", n.health)
	mux.HandleFunc("GET /chain", n.getChain)
	mux.HandleFunc("GET /validate", n.validate)
	mux.HandleFunc("GET /imoveis", n.imoveis)
	mux.HandleFunc("GET /imoveis/{id}/historico", n.historico)
	mux.HandleFunc("POST /blocks", n.createBlock)
	mux.HandleFunc("POST /replicate", n.replicate)
	return mux
}

// Run faz a recuperação da réplica (RD06): tenta até conseguir copiar a cadeia do coordenador.
// No coordenador não faz nada.
func (n *Node) Run() {
	if n.cfg.Role != Replica {
		return
	}
	for {
		err := n.sync()
		if err == nil {
			return
		}
		log.Printf("sincronização com o coordenador falhou, nova tentativa em 2s: %v", err)
		time.Sleep(2 * time.Second)
	}
}

// A cadeia é lida do disco a cada requisição: o arquivo é a fonte da verdade, e uma
// alteração manual nele aparece na hora em /validate (T08).
func (n *Node) load() ([]blockchain.Block, error) {
	return blockchain.Load(n.cfg.DataPath)
}

func (n *Node) health(w http.ResponseWriter, r *http.Request) {
	chain, _ := n.load()
	writeJSON(w, http.StatusOK, map[string]any{"id": n.cfg.ID, "role": n.cfg.Role, "blocos": len(chain)})
}

func (n *Node) getChain(w http.ResponseWriter, r *http.Request) {
	chain, err := n.load()
	if err != nil {
		writeErro(w, http.StatusInternalServerError, "cadeia ilegível: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, chain)
}

type Validacao struct {
	No     string `json:"no"`
	Valida bool   `json:"valida"`
	Blocos int    `json:"blocos"`
	Motivo string `json:"motivo,omitempty"`
}

func (n *Node) validate(w http.ResponseWriter, r *http.Request) {
	chain, err := n.load()
	if err == nil {
		err = blockchain.Validate(chain)
	}
	res := Validacao{No: n.cfg.ID, Valida: err == nil, Blocos: len(chain)}
	if err != nil {
		res.Motivo = err.Error()
	}
	writeJSON(w, http.StatusOK, res)
}

func (n *Node) imoveis(w http.ResponseWriter, r *http.Request) {
	chain, err := n.load()
	if err != nil {
		writeErro(w, http.StatusInternalServerError, "cadeia ilegível: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, blockchain.Imoveis(chain))
}

func (n *Node) historico(w http.ResponseWriter, r *http.Request) {
	chain, err := n.load()
	if err != nil {
		writeErro(w, http.StatusInternalServerError, "cadeia ilegível: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, blockchain.Historico(chain, r.PathValue("id")))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErro(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"erro": msg})
}
