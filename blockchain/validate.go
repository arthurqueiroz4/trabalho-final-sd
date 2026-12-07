package blockchain

import "fmt"

// Validate confere o gênese, o hash de cada bloco, o previousHash e a sequência dos índices.
// O erro diz qual é o primeiro bloco inválido.
func Validate(chain []Block) error {
	if len(chain) == 0 || chain[0] != Genesis() {
		return fmt.Errorf("bloco 0 inválido: gênese diferente do esperado")
	}
	for i := 1; i < len(chain); i++ {
		if err := encaixa(chain[i-1], chain[i]); err != nil {
			return err
		}
	}
	return nil
}

// Append acrescenta b no fim da cadeia, desde que ele encaixe no último bloco.
// É a única forma de mudar a cadeia: nenhum bloco existente é alterado ou removido.
func Append(chain []Block, b Block) ([]Block, error) {
	if err := encaixa(chain[len(chain)-1], b); err != nil {
		return nil, err
	}
	return append(chain, b), nil
}

func encaixa(prev, b Block) error {
	if b.Index != prev.Index+1 {
		return fmt.Errorf("bloco %d inválido: índice fora de sequência (esperado %d)", b.Index, prev.Index+1)
	}
	if b.PreviousHash != prev.Hash {
		return fmt.Errorf("bloco %d inválido: previousHash não confere com o hash do bloco anterior", b.Index)
	}
	if b.Hash != CalculateHash(b) {
		return fmt.Errorf("bloco %d inválido: hash não confere com o conteúdo do bloco", b.Index)
	}
	return nil
}
