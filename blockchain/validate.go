package blockchain

import "fmt"

// ValidationError aponta o primeiro bloco inválido da cadeia.
type ValidationError struct {
	Index  int
	Motivo string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("bloco %d inválido: %s", e.Index, e.Motivo)
}

// Validate confere o gênese, o hash de cada bloco, o previousHash e a sequência dos índices.
func Validate(chain []Block) error {
	if len(chain) == 0 {
		return &ValidationError{Index: 0, Motivo: "cadeia vazia"}
	}
	if chain[0] != Genesis() {
		return &ValidationError{Index: 0, Motivo: "bloco gênese diferente do esperado"}
	}
	for i := 1; i < len(chain); i++ {
		if err := checkNext(chain[i-1], chain[i]); err != nil {
			return err
		}
	}
	return nil
}

// Append acrescenta b no fim da cadeia, desde que ele encaixe no último bloco.
// É a única forma de mudar a cadeia: nenhum bloco existente é alterado ou removido.
func Append(chain []Block, b Block) ([]Block, error) {
	if len(chain) == 0 {
		return nil, &ValidationError{Index: b.Index, Motivo: "cadeia vazia"}
	}
	if err := checkNext(chain[len(chain)-1], b); err != nil {
		return nil, err
	}
	return append(chain[:len(chain):len(chain)], b), nil
}

func checkNext(prev, b Block) error {
	switch {
	case b.Index != prev.Index+1:
		return &ValidationError{Index: b.Index, Motivo: fmt.Sprintf("índice fora de sequência (esperado %d)", prev.Index+1)}
	case b.PreviousHash != prev.Hash:
		return &ValidationError{Index: b.Index, Motivo: "previousHash não confere com o hash do bloco anterior"}
	case b.Hash != CalculateHash(b):
		return &ValidationError{Index: b.Index, Motivo: "hash não confere com o conteúdo do bloco"}
	}
	return nil
}
