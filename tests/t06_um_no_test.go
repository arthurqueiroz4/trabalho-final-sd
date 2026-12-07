//go:build e2e

package tests

import "testing"

// T06: só com um nó no ar, novas escritas são bloqueadas e nada é gravado.
func TestT06ApenasUmNo(t *testing.T) {
	clusterNoAr(t)
	antes := blocos("blockchain1")
	parar(t, "blockchain2", "blockchain3")

	status, resposta := cadastrar(t, novoID(), "Pedro")
	exigirBloqueado(t, status, resposta, "não há maioria")
	if depois := blocos("blockchain1"); depois != antes {
		t.Fatalf("bloco sem maioria foi gravado: %d -> %d", antes, depois)
	}
}
