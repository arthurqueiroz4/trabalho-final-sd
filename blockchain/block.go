// Package blockchain implementa a cadeia de blocos: estrutura, hash, gênese, validação,
// persistência em JSON e as consultas de imóveis derivadas da cadeia.
package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

type Operacao string

const (
	Genese        Operacao = "GENESE"
	Cadastro      Operacao = "CADASTRO"
	Transferencia Operacao = "TRANSFERENCIA"
)

// Data é a operação registrada no bloco.
type Data struct {
	Operacao             Operacao `json:"operacao"`
	ImovelID             string   `json:"imovelId,omitempty"`
	Endereco             string   `json:"endereco,omitempty"`
	Proprietario         string   `json:"proprietario,omitempty"`
	ProprietarioAnterior string   `json:"proprietarioAnterior,omitempty"`
}

type Block struct {
	Index        int    `json:"index"`
	Timestamp    string `json:"timestamp"`
	Data         Data   `json:"data"`
	PreviousHash string `json:"previousHash"`
	Hash         string `json:"hash"`
}

// conteudo é o bloco sem o hash. A ordem fixa dos campos deixa o JSON determinístico.
type conteudo struct {
	Index        int    `json:"index"`
	Timestamp    string `json:"timestamp"`
	Data         Data   `json:"data"`
	PreviousHash string `json:"previousHash"`
}

// CalculateHash devolve o SHA-256 em hex de todos os campos do bloco, menos o próprio hash.
func CalculateHash(b Block) string {
	payload, err := json.Marshal(conteudo{b.Index, b.Timestamp, b.Data, b.PreviousHash})
	if err != nil {
		panic(err) // só tipos simples: Marshal não falha
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

// Genesis devolve o primeiro bloco, idêntico em todos os nós.
func Genesis() Block {
	b := Block{
		Index:        0,
		Timestamp:    "2026-01-01T00:00:00Z",
		Data:         Data{Operacao: Genese},
		PreviousHash: "0",
	}
	b.Hash = CalculateHash(b)
	return b
}

// NewBlock monta o bloco seguinte a prev, com hash calculado.
func NewBlock(prev Block, data Data, now time.Time) Block {
	b := Block{
		Index:        prev.Index + 1,
		Timestamp:    now.UTC().Format(time.RFC3339),
		Data:         data,
		PreviousHash: prev.Hash,
	}
	b.Hash = CalculateHash(b)
	return b
}
