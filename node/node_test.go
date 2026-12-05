package node

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// cluster sobe um coordenador e duas réplicas em servidores httptest.
type cluster struct {
	coord, r1, r2             *httptest.Server
	coordNode, r1Node, r2Node *Node
}

func novoCluster(t *testing.T) *cluster {
	t.Helper()
	dir := t.TempDir()
	c := &cluster{}
	var coordHandler http.Handler
	c.coord = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { coordHandler.ServeHTTP(w, r) }))
	t.Cleanup(c.coord.Close)

	replica := func(id string) (*httptest.Server, *Node) {
		n, err := New(Config{ID: id, Role: Replica, DataPath: filepath.Join(dir, id+".json"), CoordinatorURL: c.coord.URL, Timeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(n.Handler())
		t.Cleanup(srv.Close)
		return srv, n
	}
	c.r1, c.r1Node = replica("r1")
	c.r2, c.r2Node = replica("r2")

	var err error
	c.coordNode, err = New(Config{ID: "coord", Role: Coordenador, DataPath: filepath.Join(dir, "coord.json"), Peers: []string{c.r1.URL, c.r2.URL}, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	coordHandler = c.coordNode.Handler()
	return c
}

func post(t *testing.T, url string, v any) *http.Response {
	t.Helper()
	body, _ := json.Marshal(v)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func cadeia(t *testing.T, n *Node) []blockchain.Block {
	t.Helper()
	chain, err := n.load()
	if err != nil {
		t.Fatal(err)
	}
	return chain
}

var cadastro = blockchain.Data{Operacao: blockchain.Cadastro, ImovelID: "IMV001", Endereco: "Rua A, 100", Proprietario: "Maria Silva"}

func TestEscritaConfirmadaReplicaNosTresNos(t *testing.T) {
	c := novoCluster(t)
	resp := post(t, c.coord.URL+"/blocks", cadastro)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("esperava 201, veio %s", resp.Status)
	}
	var conf Confirmacao
	json.NewDecoder(resp.Body).Decode(&conf)
	if len(conf.ConfirmadoPor) != 3 {
		t.Fatalf("esperava confirmação dos 3 nós: %v", conf.ConfirmadoPor)
	}
	for _, n := range []*Node{c.coordNode, c.r1Node, c.r2Node} {
		if chain := cadeia(t, n); len(chain) != 2 || chain[1].Hash != conf.Bloco.Hash {
			t.Fatalf("nó %s sem o bloco confirmado", n.cfg.ID)
		}
	}
}

func TestEscritaComUmaReplicaForaContinua(t *testing.T) {
	c := novoCluster(t)
	c.r2.Close()
	if resp := post(t, c.coord.URL+"/blocks", cadastro); resp.StatusCode != http.StatusCreated {
		t.Fatalf("com coordenador + 1 réplica a escrita deveria passar, veio %s", resp.Status)
	}
}

func TestEscritaSemMaioriaEhBloqueadaENaoGrava(t *testing.T) {
	c := novoCluster(t)
	c.r1.Close()
	c.r2.Close()
	if resp := post(t, c.coord.URL+"/blocks", cadastro); resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("sem réplicas esperava 503, veio %s", resp.Status)
	}
	if len(cadeia(t, c.coordNode)) != 1 {
		t.Fatal("bloco sem maioria não pode ficar gravado no coordenador")
	}
}

func TestReplicaNaoAceitaEscrita(t *testing.T) {
	c := novoCluster(t)
	if resp := post(t, c.r1.URL+"/blocks", cadastro); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("esperava 403, veio %s", resp.Status)
	}
}

func TestRegraDeNegocioRecusadaNoCoordenador(t *testing.T) {
	c := novoCluster(t)
	post(t, c.coord.URL+"/blocks", cadastro)
	if resp := post(t, c.coord.URL+"/blocks", cadastro); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("id repetido deveria dar 422, veio %s", resp.Status)
	}
}

func TestReplicaDesatualizadaRecusaBlocoERessincroniza(t *testing.T) {
	c := novoCluster(t)
	c.r2.Close() // r2 perde o primeiro bloco
	post(t, c.coord.URL+"/blocks", cadastro)

	r2 := httptest.NewServer(c.r2Node.Handler())
	defer r2.Close()
	segundo := blockchain.NewBlock(cadeia(t, c.coordNode)[1], blockchain.Data{Operacao: blockchain.Cadastro, ImovelID: "IMV002", Endereco: "Rua B", Proprietario: "João"}, time.Now())
	if resp := post(t, r2.URL+"/replicate", segundo); resp.StatusCode != http.StatusConflict {
		t.Fatalf("bloco fora de sequência deveria dar 409, veio %s", resp.Status)
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(cadeia(t, c.r2Node)) != 2 {
		if time.Now().After(deadline) {
			t.Fatal("réplica deveria ter ressincronizado com o coordenador")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestRecuperacaoSubstituiCadeiaLocal(t *testing.T) {
	c := novoCluster(t)
	post(t, c.coord.URL+"/blocks", cadastro)
	if err := blockchain.Save(c.r1Node.cfg.DataPath, []blockchain.Block{blockchain.Genesis()}); err != nil {
		t.Fatal(err)
	}
	c.r1Node.Run()
	if chain := cadeia(t, c.r1Node); len(chain) != 2 {
		t.Fatalf("réplica deveria ter recebido a cadeia do coordenador, tem %d blocos", len(chain))
	}
}

func TestRecuperacaoRecusaCadeiaInvalida(t *testing.T) {
	c := novoCluster(t)
	post(t, c.coord.URL+"/blocks", cadastro)
	chain := cadeia(t, c.coordNode)
	chain[1].Data.Proprietario = "Mallory"
	blockchain.Save(c.coordNode.cfg.DataPath, chain)

	if err := c.r1Node.sync(); err == nil {
		t.Fatal("réplica não pode aceitar cadeia adulterada do coordenador")
	}
}

func TestValidateDetectaArquivoAdulterado(t *testing.T) {
	c := novoCluster(t)
	post(t, c.coord.URL+"/blocks", cadastro)
	raw, _ := os.ReadFile(c.r1Node.cfg.DataPath)
	os.WriteFile(c.r1Node.cfg.DataPath, bytes.Replace(raw, []byte("Maria Silva"), []byte("Mallory"), 1), 0o644)

	resp, err := http.Get(c.r1.URL + "/validate")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var v Validacao
	json.NewDecoder(resp.Body).Decode(&v)
	if v.Valida || v.Index == nil || *v.Index != 1 {
		t.Fatalf("esperava bloco 1 inválido: %+v", v)
	}
}
