package blockchain

import (
	"errors"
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
		d := b.Data
		switch d.Operacao {
		case Cadastro:
			porID[d.ImovelID] = &Imovel{d.ImovelID, d.Endereco, d.Proprietario, b.Timestamp, b.Timestamp}
		case Transferencia:
			if im, ok := porID[d.ImovelID]; ok {
				im.Proprietario = d.Proprietario
				im.AtualizadoEm = b.Timestamp
			}
		}
	}
	lista := []Imovel{}
	for _, im := range porID {
		lista = append(lista, *im)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista
}

// Historico devolve, em ordem, os blocos de cadastro e transferência do imóvel.
func Historico(chain []Block, id string) []Block {
	blocos := []Block{}
	for _, b := range chain {
		if b.Data.ImovelID == id {
			blocos = append(blocos, b)
		}
	}
	return blocos
}

// PrepareOperation confere a operação contra o estado atual da cadeia e devolve os dados
// completos do bloco: no cadastro, o id não pode existir; na transferência, o imóvel precisa
// existir e o novo dono deve ser outro. A transferência ganha endereço e dono anterior.
func PrepareOperation(chain []Block, d Data) (Data, error) {
	d.ImovelID = strings.TrimSpace(d.ImovelID)
	d.Endereco = strings.TrimSpace(d.Endereco)
	d.Proprietario = strings.TrimSpace(d.Proprietario)
	if d.ImovelID == "" || d.Proprietario == "" {
		return d, errors.New("informe o identificador do imóvel e o proprietário")
	}

	var atual *Imovel
	for _, im := range Imoveis(chain) {
		if im.ID == d.ImovelID {
			atual = &im
		}
	}

	switch d.Operacao {
	case Cadastro:
		if d.Endereco == "" {
			return d, errors.New("informe o endereço do imóvel")
		}
		if atual != nil {
			return d, errors.New("já existe um imóvel com o identificador " + d.ImovelID)
		}
	case Transferencia:
		if atual == nil {
			return d, errors.New("imóvel " + d.ImovelID + " não encontrado")
		}
		if atual.Proprietario == d.Proprietario {
			return d, errors.New(d.Proprietario + " já é o proprietário do imóvel " + d.ImovelID)
		}
		d.Endereco = atual.Endereco
		d.ProprietarioAnterior = atual.Proprietario
	default:
		return d, errors.New("operação desconhecida: " + d.Operacao)
	}
	return d, nil
}
