package blockchain

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var agora = time.Date(2026, 11, 25, 14, 0, 0, 0, time.UTC)

func cadeiaDeExemplo(t *testing.T) []Block {
	t.Helper()
	chain := []Block{Genesis()}
	for _, d := range []Data{
		{Operacao: Cadastro, ImovelID: "IMV001", Endereco: "Rua A, 100", Proprietario: "Maria Silva"},
		{Operacao: Cadastro, ImovelID: "IMV002", Endereco: "Rua B, 200", Proprietario: "João Souza"},
		{Operacao: Transferencia, ImovelID: "IMV001", Endereco: "Rua A, 100", Proprietario: "Ana Lima", ProprietarioAnterior: "Maria Silva"},
	} {
		var err error
		chain, err = Append(chain, NewBlock(chain[len(chain)-1], d, agora))
		if err != nil {
			t.Fatal(err)
		}
	}
	return chain
}

func TestGenesisIgualEmTodaChamada(t *testing.T) {
	if Genesis() != Genesis() {
		t.Fatal("gênese deveria ser determinístico")
	}
	if Genesis().Hash != CalculateHash(Genesis()) {
		t.Fatal("hash do gênese não confere")
	}
}

func TestHashIgnoraOProprioCampoHash(t *testing.T) {
	b := NewBlock(Genesis(), Data{Operacao: Cadastro, ImovelID: "IMV001"}, agora)
	outro := b
	outro.Hash = "qualquer coisa"
	if CalculateHash(b) != CalculateHash(outro) {
		t.Fatal("o campo hash não deveria entrar no cálculo")
	}
}

func TestHashMudaComOConteudo(t *testing.T) {
	b := NewBlock(Genesis(), Data{Operacao: Cadastro, ImovelID: "IMV001", Proprietario: "Maria"}, agora)
	alterado := b
	alterado.Data.Proprietario = "Mallory"
	if CalculateHash(b) == CalculateHash(alterado) {
		t.Fatal("conteúdo diferente deveria gerar hash diferente")
	}
}

func TestValidateAceitaCadeiaIntegra(t *testing.T) {
	if err := Validate(cadeiaDeExemplo(t)); err != nil {
		t.Fatal(err)
	}
}

func TestValidateDetectaAdulteracao(t *testing.T) {
	casos := map[string]struct {
		alterar func([]Block)
		index   int
	}{
		"dado alterado sem recalcular hash": {func(c []Block) { c[1].Data.Proprietario = "Mallory" }, 1},
		"hash recalculado sem refazer o resto": {func(c []Block) {
			c[1].Data.Proprietario = "Mallory"
			c[1].Hash = CalculateHash(c[1])
		}, 2},
		"previousHash trocado": {func(c []Block) { c[2].PreviousHash = c[0].Hash }, 2},
		"índice pulado":        {func(c []Block) { c[3].Index = 7 }, 7},
		"gênese alterado":      {func(c []Block) { c[0].Timestamp = "2020-01-01T00:00:00Z" }, 0},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			chain := cadeiaDeExemplo(t)
			caso.alterar(chain)
			var verr *ValidationError
			if err := Validate(chain); !errors.As(err, &verr) {
				t.Fatalf("esperava ValidationError, veio %v", err)
			}
			if verr.Index != caso.index {
				t.Fatalf("esperava bloco %d, veio %d (%s)", caso.index, verr.Index, verr.Motivo)
			}
		})
	}
}

func TestAppendRecusaBlocoQueNaoEncaixa(t *testing.T) {
	chain := cadeiaDeExemplo(t)
	repetido := chain[len(chain)-1]
	if _, err := Append(chain, repetido); err == nil {
		t.Fatal("deveria recusar bloco com índice repetido")
	}
	if _, err := Append(chain[:2], chain[3]); err == nil {
		t.Fatal("deveria recusar bloco que pula um índice")
	}
}

func TestAppendNaoMexeNaCadeiaOriginal(t *testing.T) {
	chain := cadeiaDeExemplo(t)[:2]
	b1 := NewBlock(chain[1], Data{Operacao: Cadastro, ImovelID: "X"}, agora)
	b2 := NewBlock(chain[1], Data{Operacao: Cadastro, ImovelID: "Y"}, agora)
	c1, _ := Append(chain, b1)
	c2, _ := Append(chain, b2)
	if c1[2].Data.ImovelID != "X" || c2[2].Data.ImovelID != "Y" {
		t.Fatal("Append não deveria compartilhar o array da cadeia original")
	}
}

func TestImoveisMostraProprietarioAtual(t *testing.T) {
	imoveis := Imoveis(cadeiaDeExemplo(t))
	if len(imoveis) != 2 {
		t.Fatalf("esperava 2 imóveis, veio %d", len(imoveis))
	}
	if imoveis[0].ID != "IMV001" || imoveis[0].Proprietario != "Ana Lima" {
		t.Fatalf("IMV001 deveria ser de Ana Lima: %+v", imoveis[0])
	}
}

func TestHistoricoPreservaTodosOsDonos(t *testing.T) {
	hist := Historico(cadeiaDeExemplo(t), "IMV001")
	if len(hist) != 2 || hist[0].Data.Proprietario != "Maria Silva" || hist[1].Data.Proprietario != "Ana Lima" {
		t.Fatalf("histórico inesperado: %+v", hist)
	}
}

func TestPrepareOperation(t *testing.T) {
	chain := cadeiaDeExemplo(t)
	recusadas := map[string]Data{
		"cadastro com id repetido":            {Operacao: Cadastro, ImovelID: "IMV001", Endereco: "Rua C", Proprietario: "Pedro"},
		"cadastro sem endereço":               {Operacao: Cadastro, ImovelID: "IMV009", Proprietario: "Pedro"},
		"transferência de imóvel inexistente": {Operacao: Transferencia, ImovelID: "IMV404", Proprietario: "Pedro"},
		"transferência para o próprio dono":   {Operacao: Transferencia, ImovelID: "IMV001", Proprietario: "ana lima"},
		"operação desconhecida":               {Operacao: "EXCLUSAO", ImovelID: "IMV001", Proprietario: "Pedro"},
	}
	for nome, d := range recusadas {
		t.Run(nome, func(t *testing.T) {
			var operr *OperacaoError
			if _, err := PrepareOperation(chain, d); !errors.As(err, &operr) {
				t.Fatalf("esperava OperacaoError, veio %v", err)
			}
		})
	}

	d, err := PrepareOperation(chain, Data{Operacao: Transferencia, ImovelID: " IMV002 ", Proprietario: "Pedro"})
	if err != nil {
		t.Fatal(err)
	}
	if d.ImovelID != "IMV002" || d.Endereco != "Rua B, 200" || d.ProprietarioAnterior != "João Souza" {
		t.Fatalf("transferência deveria herdar endereço e dono anterior: %+v", d)
	}
}

func TestLoadCriaGeneseESaveRecarrega(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dados", "blockchain.json")
	chain, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(chain) != 1 || chain[0] != Genesis() {
		t.Fatalf("arquivo novo deveria ter só o gênese: %+v", chain)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("Load deveria criar o arquivo")
	}

	exemplo := cadeiaDeExemplo(t)
	if err := Save(path, exemplo); err != nil {
		t.Fatal(err)
	}
	lida, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(lida) != len(exemplo) || Validate(lida) != nil {
		t.Fatal("cadeia recarregada deveria ser igual e válida")
	}
}
