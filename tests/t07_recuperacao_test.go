//go:build e2e

package tests

import (
	"testing"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// T07: um nó que volta desatualizado recebe a cadeia do coordenador.
func TestT07RecuperacaoDeNo(t *testing.T) {
	clusterNoAr(t)
	compose(t, "stop", "-t", "1", "blockchain3")
	id := novoID()
	status, resposta := cadastrar(t, id, "Carla Dias")
	exigirConfirmado(t, status, resposta)
	if !temImovel(imoveisDo(t, "blockchain2"), id) {
		t.Fatal("blockchain2 deveria ter o bloco")
	}

	compose(t, "start", "blockchain3")
	esperar(t, "blockchain3 sincronizado", func() bool {
		var coord, replica []blockchain.Block
		if getJSON(nos["blockchain1"]+"/chain", &coord) != nil || getJSON(nos["blockchain3"]+"/chain", &replica) != nil {
			return false
		}
		return len(coord) == len(replica) && coord[len(coord)-1].Hash == replica[len(replica)-1].Hash
	})
}
