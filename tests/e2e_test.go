package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// Os cenários da seção 9 rodam contra o cluster do docker compose, que precisa estar no ar,
// e só com E2E=1; sem ela, go test ./... os pula.
// BASE_URL aponta para o HAProxy; NODE1_URL..NODE3_URL para as portas publicadas dos nós.

var (
	baseURL = env("BASE_URL", "http://localhost:8080")
	nos     = map[string]string{
		"blockchain1": env("NODE1_URL", "http://localhost:9001"),
		"blockchain2": env("NODE2_URL", "http://localhost:9002"),
		"blockchain3": env("NODE3_URL", "http://localhost:9003"),
	}
	cliente = &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func compose(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("docker", append([]string{"compose"}, args...)...)
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("docker compose %v: %v\n%s", args, err, out)
	}
}

func esperar(t *testing.T, descricao string, cond func() bool) {
	t.Helper()
	limite := time.Now().Add(30 * time.Second)
	for !cond() {
		if time.Now().After(limite) {
			t.Fatalf("tempo esgotado esperando: %s", descricao)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// clusterNoAr liga tudo e espera os nós sincronizados e as duas instâncias web na rotação.
func clusterNoAr(t *testing.T) {
	t.Helper()
	if os.Getenv("E2E") == "" {
		t.Skip("cenário contra o docker compose: rode com E2E=1")
	}
	compose(t, "start")
	esperar(t, "nós no ar com a mesma quantidade de blocos", func() bool {
		alvo := blocos("blockchain1")
		return alvo > 0 && blocos("blockchain2") == alvo && blocos("blockchain3") == alvo
	})
	esperar(t, "WEB-01 e WEB-02 na rotação do HAProxy", func() bool {
		vistos := map[string]bool{}
		for range 4 {
			if resp, err := cliente.Get(baseURL + "/health"); err == nil {
				vistos[resp.Header.Get("X-Servidor")] = true
				resp.Body.Close()
			}
		}
		return vistos["WEB-01"] && vistos["WEB-02"]
	})
}

func parar(t *testing.T, servicos ...string) {
	t.Helper()
	compose(t, append([]string{"stop", "-t", "1"}, servicos...)...)
	t.Cleanup(func() { compose(t, append([]string{"start"}, servicos...)...) })
}

func blocos(no string) int {
	var h struct {
		Blocos int `json:"blocos"`
	}
	if getJSON(nos[no]+"/health", &h) != nil {
		return -1
	}
	return h.Blocos
}

func getJSON(url string, v any) error {
	resp, err := cliente.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func imoveisDo(t *testing.T, no string) []blockchain.Imovel {
	t.Helper()
	var lista []blockchain.Imovel
	if err := getJSON(nos[no]+"/imoveis", &lista); err != nil {
		t.Fatal(err)
	}
	return lista
}

func temImovel(lista []blockchain.Imovel, id string) bool {
	for _, im := range lista {
		if im.ID == id {
			return true
		}
	}
	return false
}

func novoID() string {
	return fmt.Sprintf("IMV-%d", time.Now().UnixNano())
}

// enviar faz o POST do formulário pelo HAProxy e devolve o status e o corpo (ou o Location).
func enviar(t *testing.T, path string, campos url.Values) (int, string) {
	t.Helper()
	resp, err := cliente.PostForm(baseURL+path, campos)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusSeeOther {
		destino, _ := url.QueryUnescape(resp.Header.Get("Location"))
		return resp.StatusCode, destino
	}
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func cadastrar(t *testing.T, id, dono string) (int, string) {
	t.Helper()
	return enviar(t, "/cadastro", url.Values{"imovelId": {id}, "endereco": {"Rua " + id}, "proprietario": {dono}})
}

func pagina(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	resp, err := cliente.Get(baseURL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func exigirConfirmado(t *testing.T, status int, resposta string) {
	t.Helper()
	if status != http.StatusSeeOther || !strings.Contains(resposta, "confirmado por") {
		t.Fatalf("esperava escrita confirmada, veio %d: %s", status, resposta)
	}
}

func exigirBloqueado(t *testing.T, status int, resposta, motivo string) {
	t.Helper()
	if status == http.StatusSeeOther || !strings.Contains(resposta, motivo) {
		t.Fatalf("esperava escrita bloqueada (%s), veio %d: %.300s", motivo, status, resposta)
	}
}
