// Package node é a API REST de um nó da blockchain. O coordenador ordena as escritas e
// replica cada bloco; a réplica recebe os blocos e, ao subir, copia a cadeia do coordenador.
package node

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

type Role string

const (
	Coordenador Role = "coordenador"
	Replica     Role = "replica"
)

type Config struct {
	ID             string
	Role           Role
	DataPath       string
	Peers          []string // coordenador: URLs das réplicas
	CoordinatorURL string   // réplica: URL do coordenador
	Timeout        time.Duration
	SyncInterval   time.Duration
}

type Node struct {
	cfg    Config
	client *http.Client
	mu     sync.Mutex // uma escrita por vez no arquivo da cadeia
}

func New(cfg Config) (*Node, error) {
	switch {
	case cfg.ID == "":
		return nil, errors.New("NODE_ID não definido")
	case cfg.DataPath == "":
		return nil, errors.New("DATA_PATH não definido")
	case cfg.Role == Coordenador && len(cfg.Peers) == 0:
		return nil, errors.New("coordenador sem PEERS")
	case cfg.Role == Replica && cfg.CoordinatorURL == "":
		return nil, errors.New("réplica sem COORDINATOR_URL")
	case cfg.Role != Coordenador && cfg.Role != Replica:
		return nil, fmt.Errorf("ROLE inválido: %q", cfg.Role)
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Second
	}
	if cfg.SyncInterval == 0 {
		cfg.SyncInterval = 2 * time.Second
	}
	if _, err := blockchain.Load(cfg.DataPath); err != nil {
		return nil, fmt.Errorf("lendo %s: %w", cfg.DataPath, err)
	}
	return &Node{cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}}, nil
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
		log.Printf("sincronização com o coordenador falhou, nova tentativa em %s: %v", n.cfg.SyncInterval, err)
		time.Sleep(n.cfg.SyncInterval)
	}
}

// A cadeia é lida do disco a cada requisição: o arquivo é a fonte da verdade, e uma
// alteração manual nele aparece na hora em /validate (T08).
func (n *Node) load() ([]blockchain.Block, error) {
	return blockchain.Load(n.cfg.DataPath)
}

func (n *Node) health(w http.ResponseWriter, r *http.Request) {
	blocos := -1
	if chain, err := n.load(); err == nil {
		blocos = len(chain)
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": n.cfg.ID, "role": n.cfg.Role, "blocos": blocos})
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
	Index  *int   `json:"index,omitempty"`
	Motivo string `json:"motivo,omitempty"`
}

func (n *Node) validate(w http.ResponseWriter, r *http.Request) {
	res := Validacao{No: n.cfg.ID}
	chain, err := n.load()
	if err != nil {
		res.Motivo = "arquivo da cadeia ilegível: " + err.Error()
		writeJSON(w, http.StatusOK, res)
		return
	}
	res.Blocos = len(chain)
	var verr *blockchain.ValidationError
	switch err := blockchain.Validate(chain); {
	case err == nil:
		res.Valida = true
	case errors.As(err, &verr):
		res.Index, res.Motivo = &verr.Index, verr.Motivo
	default:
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
	id := r.PathValue("id")
	hist := blockchain.Historico(chain, id)
	if len(hist) == 0 {
		writeErro(w, http.StatusNotFound, "imóvel "+id+" não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, hist)
}

func peerName(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return rawURL
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErro(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"erro": msg})
}
