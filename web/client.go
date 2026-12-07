package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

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
	Motivo string `json:"motivo"`
}

type confirmacao struct {
	Bloco         blockchain.Block `json:"bloco"`
	ConfirmadoPor []string         `json:"confirmadoPor"`
}

// parseNos usa o host de cada URL como nome do nó: http://blockchain1:8080 vira blockchain1 e,
// rodando local, http://localhost:9001 vira localhost:9001.
func parseNos(urls []string) []No {
	nos := make([]No, len(urls))
	for i, raw := range urls {
		u, _ := url.Parse(raw)
		nos[i] = No{Nome: strings.TrimSuffix(u.Host, ":8080"), URL: raw, Coordenador: i == 0}
	}
	return nos
}

// get busca path num nó específico e decodifica o JSON em v.
func (s *Server) get(no No, path string, v any) error {
	resp, err := s.client.Get(no.URL + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s respondeu %s", no.Nome, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// read busca path no coordenador e, se ele falhar, nas réplicas, em ordem.
// Devolve o nome do nó que respondeu.
func (s *Server) read(path string, v any) (string, error) {
	for _, no := range s.nos {
		if s.get(no, path, v) == nil {
			return no.Nome, nil
		}
	}
	return "", errors.New("consulta bloqueada: nenhum nó da blockchain disponível")
}

// write envia a operação ao coordenador, o único que aceita escritas.
func (s *Server) write(data blockchain.Data) (confirmacao, error) {
	var conf confirmacao
	body, _ := json.Marshal(data)
	resp, err := s.client.Post(s.nos[0].URL+"/blocks", "application/json", bytes.NewReader(body))
	if err != nil {
		return conf, errors.New("escrita bloqueada: coordenador indisponível")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		var e struct {
			Erro string `json:"erro"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		return conf, errors.New(e.Erro)
	}
	return conf, json.NewDecoder(resp.Body).Decode(&conf)
}

// status consulta GET /health de cada nó (RF08).
func (s *Server) status() []NoStatus {
	var res []NoStatus
	for _, no := range s.nos {
		var h struct {
			Blocos int `json:"blocos"`
		}
		err := s.get(no, "/health", &h)
		res = append(res, NoStatus{No: no, Online: err == nil, Blocos: h.Blocos})
	}
	return res
}

// validar pede GET /validate a cada nó (RF06).
func (s *Server) validar() []Validacao {
	var res []Validacao
	for _, no := range s.nos {
		var v Validacao
		err := s.get(no, "/validate", &v)
		v.No, v.Online = no, err == nil
		res = append(res, v)
	}
	return res
}
