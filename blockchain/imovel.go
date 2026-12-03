package blockchain

import (
	"fmt"
	"sort"
	"strings"
)

// Imovel é o estado atual de um imóvel, montado a partir dos blocos.
type Imovel struct {
	ID           string `json:"id"`
	Endereco     string `json:"endereco"`
	Proprietario string `json:"proprietario"`
	RegistradoEm string `json:"registradoEm"`
	AtualizadoEm string `json:"atualizadoEm"`
}

// Imoveis percorre a cadeia e devolve cada imóvel com o proprietário atual, ordenado por id.
func Imoveis(chain []Block) []Imovel {
	porID := map[string]*Imovel{}
	for _, b := range chain {
		switch b.Data.Operacao {
		case Cadastro:
			porID[b.Data.ImovelID] = &Imovel{
				ID:           b.Data.ImovelID,
				Endereco:     b.Data.Endereco,
				Proprietario: b.Data.Proprietario,
				RegistradoEm: b.Timestamp,
				AtualizadoEm: b.Timestamp,
			}
		case Transferencia:
			if im, ok := porID[b.Data.ImovelID]; ok {
				im.Proprietario = b.Data.Proprietario
				im.AtualizadoEm = b.Timestamp
			}
		}
	}
	lista := make([]Imovel, 0, len(porID))
	for _, im := range porID {
		lista = append(lista, *im)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista
}

// FindImovel devolve o estado atual do imóvel com o id dado.
func FindImovel(chain []Block, id string) (Imovel, bool) {
	for _, im := range Imoveis(chain) {
		if im.ID == id {
			return im, true
		}
	}
	return Imovel{}, false
}

// Historico devolve, em ordem, os blocos de cadastro e transferência do imóvel.
func Historico(chain []Block, id string) []Block {
	var blocos []Block
	for _, b := range chain {
		if b.Data.ImovelID == id && (b.Data.Operacao == Cadastro || b.Data.Operacao == Transferencia) {
			blocos = append(blocos, b)
		}
	}
	return blocos
}

// OperacaoError é uma operação recusada pela regra de negócio; a mensagem vai direto para a tela.
type OperacaoError struct{ Msg string }

func (e *OperacaoError) Error() string { return e.Msg }

// PrepareOperation confere a operação contra o estado atual da cadeia e devolve os dados
// completos do bloco: no cadastro, o id não pode existir; na transferência, o imóvel precisa
// existir e o novo dono deve ser outro. A transferência ganha endereço e dono anterior.
func PrepareOperation(chain []Block, d Data) (Data, error) {
	d.ImovelID = strings.TrimSpace(d.ImovelID)
	d.Endereco = strings.TrimSpace(d.Endereco)
	d.Proprietario = strings.TrimSpace(d.Proprietario)
	d.ProprietarioAnterior = ""

	if d.ImovelID == "" {
		return Data{}, invalida("informe o identificador do imóvel")
	}
	if d.Proprietario == "" {
		return Data{}, invalida("informe o nome do proprietário")
	}
	atual, existe := FindImovel(chain, d.ImovelID)

	switch d.Operacao {
	case Cadastro:
		if d.Endereco == "" {
			return Data{}, invalida("informe o endereço do imóvel")
		}
		if existe {
			return Data{}, invalida("já existe um imóvel com o identificador %s", d.ImovelID)
		}
	case Transferencia:
		if !existe {
			return Data{}, invalida("imóvel %s não encontrado", d.ImovelID)
		}
		if strings.EqualFold(atual.Proprietario, d.Proprietario) {
			return Data{}, invalida("%s já é o proprietário do imóvel %s", d.Proprietario, d.ImovelID)
		}
		d.Endereco = atual.Endereco
		d.ProprietarioAnterior = atual.Proprietario
	default:
		return Data{}, invalida("operação desconhecida: %q", d.Operacao)
	}
	return d, nil
}

func invalida(format string, args ...any) error {
	return &OperacaoError{Msg: fmt.Sprintf(format, args...)}
}
