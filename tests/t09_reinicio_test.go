//go:build e2e

package tests

import "testing"

// T09: os dados confirmados sobrevivem ao reinício de todos os contêineres.
func TestT09Reinicio(t *testing.T) {
	clusterNoAr(t)
	id := novoID()
	status, resposta := cadastrar(t, id, "Rita Alves")
	exigirConfirmado(t, status, resposta)

	compose(t, "restart", "-t", "1")
	clusterNoAr(t)
	for no := range nos {
		if !temImovel(imoveisDo(t, no), id) {
			t.Fatalf("%s perdeu o imóvel %s após o reinício", no, id)
		}
	}
}
