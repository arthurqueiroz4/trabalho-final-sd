package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

// No é um nó da blockchain visto pela aplicação web. O primeiro da lista é o coordenador.
type No struct {
	Nome        string
	URL         string
	Coordenador bool
}

type NoStatus struct {
	No
	Online bool
	Blocos int
}

type Validacao struct {
	No
	Online bool
	Valida bool   `json:"valida"`
	Blocos int    `json:"blocos"`
	Index  *int   `json:"index"`
	Motivo string `json:"motivo"`
}

type confirmacao struct {
	Bloco         blockchain.Block `json:"bloco"`
	ConfirmadoPor []string         `json:"confirmadoPor"`
}

var errNaoEncontrado = errors.New("não encontrado")

func parseNos(urls []string) []No {
	nos := make([]No, len(urls))
	for i, raw := range urls {
		nome := raw
		if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
			nome = u.Hostname()
		}
		nos[i] = No{Nome: nome, URL: raw, Coordenador: i == 0}
	}
	return nos
}

// get busca path num nó específico. Erro de rede ou 5xx é falha do nó; 404 é resposta válida.
func (s *Server) get(ctx context.Context, no No, path string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, no.URL+path, nil)
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return errNaoEncontrado
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("%s respondeu %s", no.Nome, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// read busca path no coordenador e, se ele falhar, nas réplicas, em ordem.
// Devolve o nome do nó que respondeu.
func (s *Server) read(ctx context.Context, path string, v any) (string, error) {
	for _, no := range s.nos {
		err := s.get(ctx, no, path, v)
		if err == nil || errors.Is(err, errNaoEncontrado) {
			return no.Nome, err
		}
	}
	return "", errors.New("consulta bloqueada: nenhum nó da blockchain disponível")
}

// write envia a operação ao coordenador, o único que aceita escritas.
func (s *Server) write(ctx context.Context, data blockchain.Data) (confirmacao, error) {
	var conf confirmacao
	body, _ := json.Marshal(data)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.nos[0].URL+"/blocks", bytes.NewReader(body))
	if err != nil {
		return conf, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return conf, errors.New("escrita bloqueada: coordenador indisponível")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		var e struct {
			Erro string `json:"erro"`
		}
		if json.NewDecoder(resp.Body).Decode(&e) != nil || e.Erro == "" {
			e.Erro = "coordenador respondeu " + resp.Status
		}
		return conf, errors.New(e.Erro)
	}
	return conf, json.NewDecoder(resp.Body).Decode(&conf)
}

// status consulta GET /health de todos os nós ao mesmo tempo (RF08).
func (s *Server) status(ctx context.Context) []NoStatus {
	res := make([]NoStatus, len(s.nos))
	var wg sync.WaitGroup
	for i, no := range s.nos {
		wg.Go(func() {
			var h struct {
				Blocos int `json:"blocos"`
			}
			err := s.get(ctx, no, "/health", &h)
			res[i] = NoStatus{No: no, Online: err == nil, Blocos: h.Blocos}
		})
	}
	wg.Wait()
	return res
}

// validar pede GET /validate a todos os nós ao mesmo tempo (RF06).
func (s *Server) validar(ctx context.Context) []Validacao {
	res := make([]Validacao, len(s.nos))
	var wg sync.WaitGroup
	for i, no := range s.nos {
		wg.Go(func() {
			var v Validacao
			err := s.get(ctx, no, "/validate", &v)
			v.No, v.Online = no, err == nil
			res[i] = v
		})
	}
	wg.Wait()
	return res
}
