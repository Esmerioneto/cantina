package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

// termo é exibido em Admin → Sobre; ponytail: só tira a marcação Markdown, sem renderizar.
//
//go:embed TERMO-DE-RESPONSABILIDADE.md
var termoMD string

var termo = strings.NewReplacer("**", "", "`", "", "### ", "", "## ", "", "# ", "").Replace(termoMD)

// version é sobrescrita no build: -ldflags "-X main.version=1.0.AAAAMMDD" (android/build.sh faz isso).
var version = "1.0-dev"

const usage = `Uso:
  cantina [flags]                    tela de vendas (padrão 127.0.0.1:8080)
  cantina admin [flags]              administração (padrão 127.0.0.1:8081)
  cantina usuario NOME SENHA [flags] cria administrador ou troca a senha
  cantina restaurar ARQUIVO.zip      restaura um backup (pare o sistema antes)
  cantina demo                       cria produtos de teste
  cantina app                        vendas (:8080) e admin (:8081) num só processo, sem abrir navegador (APK)

Flags:
  -data DIR   pasta do banco e das imagens (padrão ./data)
  -addr HOST:PORTA
  -sem-navegador  não abre o navegador automaticamente
`

func main() {
	mode, args := "vendas", os.Args[1:]
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		mode, args = args[0], args[1:]
	}
	var pos []string
	if mode == "usuario" || mode == "restaurar" || mode == "demo" {
		for len(args) > 0 && args[0][0] != '-' {
			pos, args = append(pos, args[0]), args[1:]
		}
	}
	fl := flag.NewFlagSet("cantina", flag.ExitOnError)
	fl.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	dataDir := fl.String("data", "data", "")
	addr := fl.String("addr", "", "")
	noBrowser := fl.Bool("sem-navegador", false, "")
	fl.Parse(args)

	if err := os.MkdirAll(filepath.Join(*dataDir, "images"), 0o755); err != nil {
		log.Fatal(err)
	}
	if lf, err := os.OpenFile(filepath.Join(*dataDir, "cantina.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		log.SetOutput(io.MultiWriter(os.Stderr, lf))
	}
	dbPath := filepath.Join(*dataDir, "cantina.db")

	if mode == "restaurar" {
		if len(pos) != 1 {
			fl.Usage()
			os.Exit(2)
		}
		if err := restoreBackup(pos[0], *dataDir); err != nil {
			log.Fatal("restauração falhou: ", err)
		}
		fmt.Println("Backup restaurado.")
		return
	}

	if mode == "app" {
		supervised = true
		applyPendingRestore(*dataDir)
	}
	db, err := openDB(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	st := &Store{db}

	var h http.Handler
	switch mode {
	case "usuario":
		if len(pos) != 2 {
			fl.Usage()
			os.Exit(2)
		}
		if err := st.SetUser(pos[0], pos[1]); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Usuário salvo:", pos[0])
		return
	case "demo":
		if err := seedDemo(st, *dataDir); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Produtos de teste criados.")
		return
	case "app":
		log.Printf("cantina app (dados: %s)", *dataDir)
		go serve("127.0.0.1:8081", adminHandler(st, *dataDir, dbPath), false)
		serve("127.0.0.1:8080", salesHandler(st, *dataDir), false)
		return
	case "vendas":
		h = salesHandler(st, *dataDir)
		if *addr == "" {
			*addr = "127.0.0.1:8080"
		}
	case "admin":
		h = adminHandler(st, *dataDir, dbPath)
		if *addr == "" {
			*addr = "127.0.0.1:8081"
		}
	default:
		fl.Usage()
		os.Exit(2)
	}
	log.Printf("cantina %s em http://%s (dados: %s)", mode, *addr, *dataDir)
	serve(*addr, h, !*noBrowser)
}

func serve(addr string, h http.Handler, browser bool) {
	srv := &http.Server{Addr: addr, Handler: logPanics(h), ReadHeaderTimeout: 10 * time.Second}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("não foi possível usar %s (o sistema já está aberto?): %v", addr, err)
	}
	if browser {
		go openBrowser("http://" + ln.Addr().String())
	}
	log.Fatal(srv.Serve(ln))
}

func salesHandler(st *Store, dataDir string) http.Handler {
	mux := http.NewServeMux()
	sales, _ := fs.Sub(webFS, "web/sales")
	// css/js/imagens ficam abertos; a página e a API exigem login (qualquer nível ativo)
	mux.Handle("GET /", http.FileServerFS(sales))
	mux.Handle("GET /img/", http.StripPrefix("/img/", http.FileServer(http.Dir(filepath.Join(dataDir, "images")))))
	a := newAuth(st, "cantina_vendas", true)
	auth := a.mountLogin(mux)
	auth("GET /{$}", func(w http.ResponseWriter, r *http.Request, s session) { http.ServeFileFS(w, r, sales, "index.html") })
	auth("GET /index.html", func(w http.ResponseWriter, r *http.Request, s session) { http.Redirect(w, r, "/", http.StatusSeeOther) })

	auth("GET /api/catalog", func(w http.ResponseWriter, r *http.Request, s session) {
		cats, err := st.Categories(true)
		if err != nil {
			apiError(w, err)
			return
		}
		prods, err := st.Products(true)
		if err != nil {
			apiError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"categories": nonNil(cats), "products": nonNil(prods),
			"user": map[string]string{"name": s.name, "role": s.role}})
	})

	auth("POST /api/orders", func(w http.ResponseWriter, r *http.Request, s session) {
		var in OrderInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]any{"error": "Requisição inválida."})
			return
		}
		in.UserID = s.userID
		res, err := st.CreateOrder(in)
		if err != nil {
			apiError(w, err)
			return
		}
		log.Printf("pedido %d criado por %q: %s %s %d centavos", res.ID, s.name, res.PaymentMethod, res.Status, res.TotalCents)
		writeJSON(w, 201, res)
	})
	return mux
}

func apiError(w http.ResponseWriter, err error) {
	var se StockError
	var ue UserError
	switch {
	case errors.As(err, &se):
		writeJSON(w, 409, map[string]any{"error": se.Error(), "product_id": se.ProductID, "available": max(se.Available, 0)})
	case errors.As(err, &ue):
		writeJSON(w, 400, map[string]any{"error": ue.Error()})
	default:
		log.Print("erro: ", err)
		writeJSON(w, 500, map[string]any{"error": "Erro interno ao acessar os dados. Tente novamente."})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func logPanics(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if e := recover(); e != nil {
				log.Printf("panic em %s %s: %v", r.Method, r.URL.Path, e)
				http.Error(w, "erro interno", 500)
			}
		}()
		h.ServeHTTP(w, r)
	})
}

func nextDay(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}

// openBrowser tenta abrir a tela; se nenhum comando existir, basta abrir o endereço à mão.
func openBrowser(url string) {
	for _, c := range [][]string{{"termux-open-url", url}, {"xdg-open", url}, {"open", url}, {"rundll32", "url.dll,FileProtocolHandler", url}} {
		if exec.Command(c[0], c[1:]...).Start() == nil {
			return
		}
	}
}
