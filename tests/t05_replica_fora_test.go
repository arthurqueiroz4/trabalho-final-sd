//go:build e2e

package tests

import (
	"strings"
	"testing"
)

// T05: com um nó não coordenador desligado, consultas e escritas continuam.
func TestT05ReplicaFora(t *testing.T) {
	clusterNoAr(t)
	parar(t, "blockchain3")
	id := novoID()
	status, resposta := cadastrar(t, id, "João Souza")
	exigirConfirmado(t, status, resposta)
	if _, body := pagina(t, "/"); !strings.Contains(body, id) {
		t.Fatal("a listagem deveria mostrar o imóvel recém-cadastrado")
	}
}
