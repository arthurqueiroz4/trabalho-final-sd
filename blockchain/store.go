package blockchain

import (
	"encoding/json"
	"os"
)

// Load lê a cadeia do arquivo. Se o arquivo não existe, cria um com o bloco gênese.
func Load(path string) ([]Block, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		chain := []Block{Genesis()}
		return chain, Save(path, chain)
	}
	if err != nil {
		return nil, err
	}
	var chain []Block
	err = json.Unmarshal(raw, &chain)
	return chain, err
}

// Save grava a cadeia num arquivo temporário e depois renomeia para o definitivo,
// para que quem lê nunca veja o arquivo pela metade.
func Save(path string, chain []Block) error {
	raw, err := json.MarshalIndent(chain, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", raw, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
