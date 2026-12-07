package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const modulo = "github.com/arthurqueiroz4/trabalho-final-sd"

// setas espelha as setas de arch/: cada pacote só importa os pacotes listados.
var setas = map[string][]string{
	"blockchain": {},
	"node":       {"blockchain"},
	"web":        {"blockchain"},
	"cmd/node":   {"node"},
	"cmd/web":    {"web"},
	"tests":      {"blockchain", "node", "web"},
}

type arquivoGo struct {
	componente string // pasta relativa à raiz do módulo
	caminho    string
	ast        *ast.File
	fset       *token.FileSet
}

// lerArquivos analisa todos os .go do módulo. Ler os arquivos aqui, e não via `go list`,
// faz o cache do `go test` invalidar quando o código muda.
func lerArquivos(t *testing.T) []arquivoGo {
	t.Helper()
	var arquivos []arquivoGo
	fset := token.NewFileSet()
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != ".." && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir, _ := filepath.Rel("..", filepath.Dir(path))
		arquivos = append(arquivos, arquivoGo{componente: filepath.ToSlash(dir), caminho: path, ast: f, fset: fset})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return arquivos
}

func imports(f *ast.File) []string {
	var lista []string
	for _, imp := range f.Imports {
		p, _ := strconv.Unquote(imp.Path.Value)
		lista = append(lista, p)
	}
	return lista
}

func TestTodoPacotePertenceAUmComponente(t *testing.T) {
	for _, a := range lerArquivos(t) {
		if _, ok := setas[a.componente]; !ok {
			t.Errorf("%s está em %s, que não pertence a nenhum componente de arch/", a.caminho, a.componente)
		}
	}
}

func TestImportsSeguemAsSetasDoModelo(t *testing.T) {
	for _, a := range lerArquivos(t) {
		for _, imp := range imports(a.ast) {
			if !strings.HasPrefix(imp, modulo+"/") {
				continue
			}
			destino := strings.TrimPrefix(imp, modulo+"/")
			if destino != a.componente && !slices.Contains(setas[a.componente], destino) {
				t.Errorf("%s importa %s, mas arch/ não tem a seta %s -> %s", a.caminho, destino, a.componente, destino)
			}
		}
	}
}

func TestBlockchainNaoUsaRede(t *testing.T) {
	for _, a := range lerArquivos(t) {
		if a.componente != "blockchain" {
			continue
		}
		for _, imp := range imports(a.ast) {
			if imp == "net" || strings.HasPrefix(imp, "net/") {
				t.Errorf("%s: blockchain é biblioteca pura e não pode importar %s", a.caminho, imp)
			}
		}
	}
}

// TestWebSoUsaTiposDaBlockchain garante a RD08: a web nunca grava nem monta a cadeia.
func TestWebSoUsaTiposDaBlockchain(t *testing.T) {
	proibidas := []string{"Load", "Save", "Append", "NewBlock", "PrepareOperation"}
	for _, a := range lerArquivos(t) {
		if a.componente != "web" {
			continue
		}
		ast.Inspect(a.ast, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == "blockchain" && slices.Contains(proibidas, sel.Sel.Name) {
				t.Errorf("%s: web não pode chamar blockchain.%s", a.fset.Position(sel.Pos()), sel.Sel.Name)
			}
			return true
		})
	}
}
