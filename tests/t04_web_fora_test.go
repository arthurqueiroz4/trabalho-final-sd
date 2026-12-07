//go:build e2e

package tests

import (
	"net/http"
	"testing"
)

// T04: com uma instância web desligada, a aplicação continua disponível.
func TestT04InstanciaWebFora(t *testing.T) {
	clusterNoAr(t)
	parar(t, "web1")
	for range 10 {
		resp, _ := pagina(t, "/")
		if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Servidor") != "WEB-02" {
			t.Fatalf("esperava 200 de WEB-02, veio %s de %q", resp.Status, resp.Header.Get("X-Servidor"))
		}
	}
}
