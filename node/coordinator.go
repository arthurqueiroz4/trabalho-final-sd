package node

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// Confirmacao é a resposta de uma escrita confirmada.
type Confirmacao struct {
	Bloco         blockchain.Block `json:"bloco"`
	ConfirmadoPor []string         `json:"confirmadoPor"`
}

// createBlock processa uma escrita no coordenador (RD04, RD05): valida a operação, monta o
// bloco, envia às réplicas e só grava na própria cadeia se ao menos uma confirmar.
func (n *Node) createBlock(w http.ResponseWriter, r *http.Request) {
	if n.cfg.Role != Coordenador {
		writeErro(w, http.StatusForbidden, "somente o coordenador aceita escritas")
		return
	}
	var data blockchain.Data
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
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
	data, err = blockchain.PrepareOperation(chain, data)
	if err != nil {
		writeErro(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	bloco := blockchain.NewBlock(chain[len(chain)-1], data, time.Now())

	acks := n.enviarParaReplicas(bloco)
	if len(acks) == 0 {
		log.Printf("bloco %d descartado: nenhuma réplica confirmou", bloco.Index)
		writeErro(w, http.StatusServiceUnavailable, "escrita bloqueada: nenhuma réplica confirmou o bloco, não há maioria")
		return
	}

	chain, err = blockchain.Append(chain, bloco)
	if err == nil {
		err = blockchain.Save(n.cfg.DataPath, chain)
	}
	if err != nil {
		writeErro(w, http.StatusInternalServerError, "falha ao gravar o bloco: "+err.Error())
		return
	}
	log.Printf("bloco %d confirmado por %s e %v", bloco.Index, n.cfg.ID, acks)
	writeJSON(w, http.StatusCreated, Confirmacao{Bloco: bloco, ConfirmadoPor: append([]string{n.cfg.ID}, acks...)})
}

// enviarParaReplicas envia o bloco a cada réplica e devolve o id das que gravaram.
func (n *Node) enviarParaReplicas(b blockchain.Block) []string {
	body, _ := json.Marshal(b)
	var acks []string
	for _, peer := range n.cfg.Peers {
		resp, err := n.client.Post(peer+"/replicate", "application/json", bytes.NewReader(body))
		if err != nil {
			log.Printf("réplica %s indisponível: %v", peer, err)
			continue
		}
		var res struct {
			No string `json:"no"`
		}
		json.NewDecoder(resp.Body).Decode(&res)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			log.Printf("réplica %s recusou o bloco %d: %s", peer, b.Index, resp.Status)
			continue
		}
		acks = append(acks, res.No)
	}
	return acks
}
