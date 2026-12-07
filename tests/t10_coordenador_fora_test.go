//go:build e2e

package tests

import (
	"strings"
	"testing"
)

// T10: sem o coordenador, as consultas continuam pelas réplicas e as escritas são bloqueadas.
func TestT10CoordenadorFora(t *testing.T) {
	clusterNoAr(t)
	id := novoID()
	status, resposta := cadastrar(t, id, "Lucas Melo")
	exigirConfirmado(t, status, resposta)
	parar(t, "blockchain1")

	_, body := pagina(t, "/")
	if !strings.Contains(body, id) || !strings.Contains(body, "Dados lidos do nó blockchain") || strings.Contains(body, "nó blockchain1") {
		t.Fatal("a listagem deveria vir de uma réplica")
	}
	status, resposta = cadastrar(t, novoID(), "Bruno")
	exigirBloqueado(t, status, resposta, "coordenador indisponível")
}
