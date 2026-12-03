package blockchain

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Load lê a cadeia do arquivo. Se o arquivo não existe, cria um com o bloco gênese.
func Load(path string) ([]Block, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		chain := []Block{Genesis()}
		return chain, Save(path, chain)
	}
	if err != nil {
		return nil, err
	}
	var chain []Block
	if err := json.Unmarshal(raw, &chain); err != nil {
		return nil, err
	}
	return chain, nil
}

// Save grava a cadeia num arquivo temporário e troca pelo definitivo com rename,
// para que um leitor nunca veja o arquivo pela metade.
func Save(path string, chain []Block) error {
	raw, err := json.MarshalIndent(chain, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".blockchain-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
