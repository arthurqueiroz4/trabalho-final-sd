//go:build e2e

package tests

import (
	"net/url"
	"testing"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// T02: a transferência gera um novo bloco e preserva o histórico.
func TestT02Transferencia(t *testing.T) {
	clusterNoAr(t)
	id := novoID()
	status, resposta := cadastrar(t, id, "Maria Silva")
	exigirConfirmado(t, status, resposta)
	status, resposta = enviar(t, "/transferencia", url.Values{"imovelId": {id}, "proprietario": {"Ana Lima"}})
	exigirConfirmado(t, status, resposta)

	var hist []blockchain.Block
	if err := getJSON(nos["blockchain1"]+"/imoveis/"+id+"/historico", &hist); err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 || hist[0].Data.Proprietario != "Maria Silva" || hist[1].Data.Proprietario != "Ana Lima" ||
		hist[1].Data.ProprietarioAnterior != "Maria Silva" {
		t.Fatalf("histórico não preservado: %+v", hist)
	}
}
