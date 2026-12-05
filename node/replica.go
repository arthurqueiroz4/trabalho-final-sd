package node

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// replicate grava, na réplica, um bloco enviado pelo coordenador. Só aceita o bloco que
// encaixa no fim da cadeia local; se não encaixa, a réplica está desatualizada e ressincroniza.
func (n *Node) replicate(w http.ResponseWriter, r *http.Request) {
	if n.cfg.Role != Replica {
		writeErro(w, http.StatusForbidden, "somente réplicas recebem blocos replicados")
		return
	}
	var bloco blockchain.Block
	if err := json.NewDecoder(r.Body).Decode(&bloco); err != nil {
		writeErro(w, http.StatusBadRequest, "corpo inválido: "+err.Error())
		return
	}

	n.mu.Lock()
	defer n.mu.Unlock()

	chain, err := n.load()
	if err != nil {
		writeErro(w, http.StatusInternalServerError, "cadeia ilegível: "+err.Error())
		return
	}
	chain, err = blockchain.Append(chain, bloco)
	if err != nil {
		log.Printf("bloco %d não encaixa na cadeia local (%v); ressincronizando", bloco.Index, err)
		writeErro(w, http.StatusConflict, err.Error())
		go n.sync()
		return
	}
	if err := blockchain.Save(n.cfg.DataPath, chain); err != nil {
		writeErro(w, http.StatusInternalServerError, "falha ao gravar o bloco: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"no": n.cfg.ID, "index": bloco.Index})
}

// sync copia a cadeia confirmada do coordenador, valida e só então substitui a local (RD06).
// Segura o lock durante a cópia para que nenhum bloco replicado no meio seja perdido.
func (n *Node) sync() error {
	n.mu.Lock()
	defer n.mu.Unlock()

	resp, err := n.client.Get(n.cfg.CoordinatorURL + "/chain")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("coordenador respondeu %s", resp.Status)
	}
	var chain []blockchain.Block
	if err := json.NewDecoder(resp.Body).Decode(&chain); err != nil {
		return fmt.Errorf("cadeia do coordenador ilegível: %w", err)
	}
	if err := blockchain.Validate(chain); err != nil {
		return fmt.Errorf("cadeia do coordenador recusada: %w", err)
	}
	if err := blockchain.Save(n.cfg.DataPath, chain); err != nil {
		return err
	}
	log.Printf("sincronizado com o coordenador: %d blocos", len(chain))
	return nil
}
