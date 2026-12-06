package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// noFalso responde como um nó com um imóvel cadastrado.
func noFalso(t *testing.T, id string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"id": id, "blocos": 2})
	})
	mux.HandleFunc("GET /imoveis", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]blockchain.Imovel{{ID: "IMV001", Endereco: "Rua A, 100", Proprietario: "Maria de " + id}})
	})
	mux.HandleFunc("POST /blocks", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"erro": "escrita bloqueada: nenhuma réplica confirmou o bloco, não há maioria"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func novoServidor(t *testing.T, nos ...string) http.Handler {
	t.Helper()
	s, err := New(Config{ServerName: "WEB-01", Nodes: nos})
	if err != nil {
		t.Fatal(err)
	}
	return s.Handler()
}

func get(t *testing.T, h http.Handler, path string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	body, _ := io.ReadAll(rec.Body)
	return rec, string(body)
}

func TestTodaPaginaIdentificaOServidor(t *testing.T) {
	h := novoServidor(t, noFalso(t, "blockchain1").URL)
	for _, path := range []string{"/", "/cadastro", "/transferencia", "/blockchain", "/integridade", "/nos"} {
		rec, body := get(t, h, path)
		if !strings.Contains(body, "Requisicao atendida pelo servidor WEB-01") {
			t.Errorf("%s sem identificação do servidor", path)
		}
		if rec.Header().Get("X-Servidor") != "WEB-01" {
			t.Errorf("%s sem cabeçalho X-Servidor", path)
		}
	}
}

func TestLeituraCaiParaReplicaComCoordenadorFora(t *testing.T) {
	coord := noFalso(t, "blockchain1")
	coord.Close()
	replica := noFalso(t, "blockchain2")
	h := novoServidor(t, coord.URL, replica.URL)

	_, body := get(t, h, "/")
	if !strings.Contains(body, "Maria de blockchain2") {
		t.Fatal("a listagem deveria vir da réplica")
	}
	if !strings.Contains(body, "Dados lidos do nó 127.0.0.1") {
		t.Fatal("a página deveria dizer de qual nó leu")
	}
}

func TestEscritaBloqueadaMostraMensagem(t *testing.T) {
	coord := noFalso(t, "blockchain1")
	coord.Close()
	h := novoServidor(t, coord.URL, noFalso(t, "blockchain2").URL)

	form := url.Values{"imovelId": {"IMV002"}, "endereco": {"Rua B"}, "proprietario": {"João"}}
	req := httptest.NewRequest(http.MethodPost, "/cadastro", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "escrita bloqueada: coordenador indisponível") {
		t.Fatal("deveria avisar que a escrita está bloqueada")
	}
}

func TestStatusMostraEscritaBloqueadaSemReplicas(t *testing.T) {
	replica := noFalso(t, "blockchain2")
	replica.Close()
	h := novoServidor(t, noFalso(t, "blockchain1").URL, replica.URL)
	_, body := get(t, h, "/nos")
	if !strings.Contains(body, "precisa do coordenador e de pelo menos uma réplica") {
		t.Fatal("só com o coordenador a escrita deveria aparecer bloqueada")
	}
}
