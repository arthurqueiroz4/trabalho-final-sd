// Package web é a aplicação web: páginas HTML que leem e escrevem na blockchain pelos nós,
// sem guardar nenhum dado de imóvel.
package web

import (
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/arthurqueiroz4/trabalho-final-sd/blockchain"
)

//go:embed templates
var templatesFS embed.FS

type Config struct {
	ServerName string
	Nodes      []string // URLs dos nós; o primeiro é o coordenador
	Timeout    time.Duration
}

type Server struct {
	nome    string
	nos     []No
	client  *http.Client
	paginas map[string]*template.Template
}

func New(cfg Config) (*Server, error) {
	if cfg.ServerName == "" {
		return nil, errors.New("SERVER_NAME não definido")
	}
	if len(cfg.Nodes) == 0 {
		return nil, errors.New("NODES não definido")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Second
	}
	s := &Server{
		nome:    cfg.ServerName,
		nos:     parseNos(cfg.Nodes),
		client:  &http.Client{Timeout: cfg.Timeout},
		paginas: map[string]*template.Template{},
	}
	funcs := template.FuncMap{"data": formatarData}
	for _, nome := range []string{"imoveis", "cadastro", "transferencia", "historico", "blockchain", "integridade", "nos"} {
		t, err := template.New("").Funcs(funcs).ParseFS(templatesFS, "templates/layout.html", "templates/"+nome+".html")
		if err != nil {
			return nil, err
		}
		s.paginas[nome] = t
	}
	return s, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /{$}", s.listar)
	mux.HandleFunc("GET /cadastro", s.formCadastro)
	mux.HandleFunc("POST /cadastro", s.cadastrar)
	mux.HandleFunc("GET /transferencia", s.formTransferencia)
	mux.HandleFunc("POST /transferencia", s.transferir)
	mux.HandleFunc("GET /imoveis/{id}", s.historico)
	mux.HandleFunc("GET /blockchain", s.blockchain)
	mux.HandleFunc("GET /integridade", s.integridade)
	mux.HandleFunc("GET /nos", s.statusNos)
	return s.identificar(mux)
}

// identificar marca toda resposta com a instância que a atendeu (RF07).
func (s *Server) identificar(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Servidor", s.nome)
		next.ServeHTTP(w, r)
	})
}

// pagina reúne o que o layout precisa em toda tela.
type pagina struct {
	Servidor string
	Titulo   string
	Ok       string
	Erro     string
	Fonte    string // nó que respondeu a consulta
	Nos      []NoStatus
	Dados    any
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, nome string, p pagina) {
	p.Servidor = s.nome
	if p.Ok == "" {
		p.Ok = r.URL.Query().Get("ok")
	}
	if p.Nos == nil {
		p.Nos = s.status(r.Context())
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.paginas[nome].ExecuteTemplate(w, "layout", p); err != nil {
		log.Printf("renderizando %s: %v", nome, err)
	}
}

func (s *Server) listar(w http.ResponseWriter, r *http.Request) {
	var imoveis []blockchain.Imovel
	fonte, err := s.read(r.Context(), "/imoveis", &imoveis)
	s.render(w, r, "imoveis", pagina{Titulo: "Imóveis", Fonte: fonte, Erro: msg(err), Dados: imoveis})
}

type formImovel struct {
	ImovelID     string
	Endereco     string
	Proprietario string
	Imoveis      []blockchain.Imovel
}

func (s *Server) formCadastro(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "cadastro", pagina{Titulo: "Cadastrar imóvel", Dados: formImovel{}})
}

func (s *Server) cadastrar(w http.ResponseWriter, r *http.Request) {
	f := formImovel{
		ImovelID:     r.FormValue("imovelId"),
		Endereco:     r.FormValue("endereco"),
		Proprietario: r.FormValue("proprietario"),
	}
	conf, err := s.write(r.Context(), blockchain.Data{
		Operacao: blockchain.Cadastro, ImovelID: f.ImovelID, Endereco: f.Endereco, Proprietario: f.Proprietario,
	})
	if err != nil {
		s.render(w, r, "cadastro", pagina{Titulo: "Cadastrar imóvel", Erro: err.Error(), Dados: f})
		return
	}
	redirectOk(w, r, "/", "Imóvel "+conf.Bloco.Data.ImovelID+" cadastrado"+confirmadoEm(conf))
}

func (s *Server) formTransferencia(w http.ResponseWriter, r *http.Request) {
	f := formImovel{ImovelID: r.URL.Query().Get("id")}
	fonte, err := s.read(r.Context(), "/imoveis", &f.Imoveis)
	s.render(w, r, "transferencia", pagina{Titulo: "Transferir propriedade", Fonte: fonte, Erro: msg(err), Dados: f})
}

func (s *Server) transferir(w http.ResponseWriter, r *http.Request) {
	f := formImovel{ImovelID: r.FormValue("imovelId"), Proprietario: r.FormValue("proprietario")}
	conf, err := s.write(r.Context(), blockchain.Data{
		Operacao: blockchain.Transferencia, ImovelID: f.ImovelID, Proprietario: f.Proprietario,
	})
	if err != nil {
		fonte, _ := s.read(r.Context(), "/imoveis", &f.Imoveis)
		s.render(w, r, "transferencia", pagina{Titulo: "Transferir propriedade", Fonte: fonte, Erro: err.Error(), Dados: f})
		return
	}
	redirectOk(w, r, "/imoveis/"+url.PathEscape(conf.Bloco.Data.ImovelID),
		"Imóvel "+conf.Bloco.Data.ImovelID+" transferido de "+conf.Bloco.Data.ProprietarioAnterior+
			" para "+conf.Bloco.Data.Proprietario+confirmadoEm(conf))
}

func (s *Server) historico(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var blocos []blockchain.Block
	fonte, err := s.read(r.Context(), "/imoveis/"+url.PathEscape(id)+"/historico", &blocos)
	if errors.Is(err, errNaoEncontrado) {
		w.WriteHeader(http.StatusNotFound)
		err = errors.New("imóvel " + id + " não encontrado")
	}
	s.render(w, r, "historico", pagina{Titulo: "Histórico de " + id, Fonte: fonte, Erro: msg(err), Dados: blocos})
}

type paginaBlockchain struct {
	Blocos    []blockchain.Block
	NoEscolha string
	Nos       []No
}

// blockchain mostra a cadeia de um nó escolhido em ?no=, ou do primeiro disponível (RF05).
func (s *Server) blockchain(w http.ResponseWriter, r *http.Request) {
	d := paginaBlockchain{NoEscolha: r.URL.Query().Get("no"), Nos: s.nos}
	var (
		fonte string
		err   error
	)
	if d.NoEscolha == "" {
		fonte, err = s.read(r.Context(), "/chain", &d.Blocos)
	} else {
		err = errors.New("nó " + d.NoEscolha + " desconhecido")
		for _, no := range s.nos {
			if no.Nome == d.NoEscolha {
				fonte = no.Nome
				if err = s.get(r.Context(), no, "/chain", &d.Blocos); err != nil {
					err = errors.New(no.Nome + " indisponível")
				}
			}
		}
	}
	s.render(w, r, "blockchain", pagina{Titulo: "Blockchain", Fonte: fonte, Erro: msg(err), Dados: d})
}

func (s *Server) integridade(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "integridade", pagina{Titulo: "Verificação de integridade", Dados: s.validar(r.Context())})
}

type situacao struct {
	Consulta bool
	Escrita  bool
}

// statusNos mostra cada nó e o que o cluster permite agora, conforme a tabela da RD05.
func (s *Server) statusNos(w http.ResponseWriter, r *http.Request) {
	nos := s.status(r.Context())
	var sit situacao
	replicas := 0
	for _, n := range nos {
		sit.Consulta = sit.Consulta || n.Online
		if n.Online && !n.Coordenador {
			replicas++
		}
	}
	sit.Escrita = nos[0].Online && replicas > 0
	s.render(w, r, "nos", pagina{Titulo: "Nós da blockchain", Nos: nos, Dados: sit})
}

func redirectOk(w http.ResponseWriter, r *http.Request, destino, ok string) {
	http.Redirect(w, r, destino+"?ok="+url.QueryEscape(ok), http.StatusSeeOther)
}

func confirmadoEm(c confirmacao) string {
	return " no bloco " + strconv.Itoa(c.Bloco.Index) + " (confirmado por " + strings.Join(c.ConfirmadoPor, ", ") + ")"
}

func msg(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func formatarData(rfc3339 string) string {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return rfc3339
	}
	return t.Local().Format("02/01/2006 15:04:05")
}
