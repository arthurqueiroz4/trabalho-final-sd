//go:build e2e

package tests

import (
	"strings"
	"testing"
)

// T03: requisições sucessivas alternam entre WEB-01 e WEB-02.
func TestT03Balanceamento(t *testing.T) {
	clusterNoAr(t)
	contagem := map[string]int{}
	for range 10 {
		resp, body := pagina(t, "/")
		servidor := resp.Header.Get("X-Servidor")
		if !strings.Contains(body, "Requisicao atendida pelo servidor "+servidor) {
			t.Fatalf("a página não identifica o servidor %s", servidor)
		}
		contagem[servidor]++
	}
	if contagem["WEB-01"] != 5 || contagem["WEB-02"] != 5 {
		t.Fatalf("round robin deveria dividir 5/5: %v", contagem)
	}
}
