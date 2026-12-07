//go:build e2e

package tests

import (
	"strings"
	"testing"
)

// T08: alterar um bloco sem recalcular os hashes é detectado pela verificação de integridade.
func TestT08Adulteracao(t *testing.T) {
	clusterNoAr(t)
	id := novoID()
	dono := "Dono " + id
	status, resposta := cadastrar(t, id, dono)
	exigirConfirmado(t, status, resposta)
	esperar(t, id+" em blockchain2", func() bool { return temImovel(imoveisDo(t, "blockchain2"), id) })

	compose(t, "exec", "-T", "blockchain2", "sed", "-i",
		`s/"proprietario": "`+dono+`"/"proprietario": "Mallory"/`, "/data/blockchain.json")
	t.Cleanup(func() { compose(t, "restart", "-t", "1", "blockchain2") }) // a réplica volta com a cadeia do coordenador

	var v struct {
		Valida bool   `json:"valida"`
		Motivo string `json:"motivo"`
	}
	if err := getJSON(nos["blockchain2"]+"/validate", &v); err != nil {
		t.Fatal(err)
	}
	if v.Valida || !strings.Contains(v.Motivo, "hash não confere") {
		t.Fatalf("adulteração não detectada: %+v", v)
	}
	if _, body := pagina(t, "/integridade"); !strings.Contains(body, "cadeia inválida") {
		t.Fatal("a página de integridade deveria apontar a cadeia inválida")
	}
}
