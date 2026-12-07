//go:build e2e

package tests

import "testing"

// T01: cadastrar um imóvel gera um bloco confirmado e replicado.
func TestT01Cadastro(t *testing.T) {
	clusterNoAr(t)
	id := novoID()
	status, resposta := cadastrar(t, id, "Maria Silva")
	exigirConfirmado(t, status, resposta)

	for no := range nos {
		esperar(t, id+" em "+no, func() bool { return temImovel(imoveisDo(t, no), id) })
	}
}
