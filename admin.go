package main

import (
	"archive/zip"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type admin struct {
	st       *Store
	dataDir  string
	dbPath   string
	tpl      *template.Template
	mu       sync.Mutex
	sessions map[string]session
	cookie   string // nome do cookie de sessão (um por servidor)
	sales    bool   // true: servidor de vendas (qualquer nível); false: admin (só ADMIN)
}

type session struct {
	userID  int64
	name    string
	expires time.Time
	role    string // conferido no banco a cada requisição
}

// allowed: vendas aceita qualquer usuário ativo; admin só o nível ADMIN.
func (a *admin) allowed(role string) bool {
	return role == RoleAdmin || (a.sales && role == RoleSales)
}

func adminHandler(st *Store, dataDir, dbPath string) http.Handler {
	a := newAuth(st, "cantina_admin", false)
	a.dataDir, a.dbPath = dataDir, dbPath
	mux := http.NewServeMux()
	mux.Handle("GET /img/", http.StripPrefix("/img/", http.FileServer(http.Dir(filepath.Join(dataDir, "images")))))
	mux.HandleFunc("GET /autor.svg", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, webFS, "web/admin/autor.svg") })
	auth := a.mountLogin(mux)
	auth("GET /{$}", func(w http.ResponseWriter, r *http.Request, s session) {
		http.Redirect(w, r, "/relatorios", http.StatusSeeOther)
	})
	auth("GET /categorias", a.categories)
	auth("POST /categorias", a.saveCategory)
	auth("GET /produtos", a.products)
	auth("POST /produtos/demo", a.demo)
	auth("GET /produtos/{id}", a.productForm)
	auth("POST /produtos/{id}", a.saveProduct)
	auth("POST /produtos/{id}/estoque", a.adjustStock)
	auth("GET /pedidos", a.orders)
	auth("GET /pedidos/{id}", a.order)
	auth("POST /pedidos/{id}/baixa", a.settle)
	auth("POST /pedidos/{id}/cancelar", a.cancelItem)
	auth("POST /pedidos/{id}/cancelar-tudo", a.cancelOrder)
	auth("GET /pendentes", a.pending)
	auth("GET /relatorios", a.report)
	auth("GET /relatorios/vendas", func(w http.ResponseWriter, r *http.Request, s session) { a.ordersReport(w, r, s, "", "rel-vendas") })
	auth("GET /relatorios/depois", func(w http.ResponseWriter, r *http.Request, s session) {
		a.ordersReport(w, r, s, "DEPOIS", "rel-depois")
	})
	auth("GET /relatorios/vendas.pdf", func(w http.ResponseWriter, r *http.Request, s session) { a.ordersReport(w, r, s, "", "pdf") })
	auth("GET /relatorios/depois.pdf", func(w http.ResponseWriter, r *http.Request, s session) { a.ordersReport(w, r, s, "DEPOIS", "pdf") })
	auth("GET /usuarios", a.users)
	auth("POST /usuarios", func(w http.ResponseWriter, r *http.Request, s session) {
		err := withPw(r, func(pw string) error { return a.st.CreateUser(r.FormValue("nome"), pw, r.FormValue("nivel")) })
		done(w, r, "/usuarios", err, "Usuário criado.")
	})
	auth("POST /usuarios/{id}/senha", func(w http.ResponseWriter, r *http.Request, s session) {
		done(w, r, "/usuarios", withPw(r, func(pw string) error { return a.st.SetPassword(pathID(r), pw) }), "Senha alterada.")
	})
	auth("POST /usuarios/{id}/nivel", func(w http.ResponseWriter, r *http.Request, s session) {
		done(w, r, "/usuarios", a.st.SetUserRole(pathID(r), r.FormValue("nivel"), s.userID), "Nível de acesso alterado.")
	})
	auth("POST /usuarios/{id}/ativo", func(w http.ResponseWriter, r *http.Request, s session) {
		on := r.FormValue("ativo") == "1"
		done(w, r, "/usuarios", a.st.SetUserActive(pathID(r), on, s.userID), map[bool]string{true: "Usuário reativado.", false: "Usuário desativado."}[on])
	})
	auth("GET /backup", func(w http.ResponseWriter, r *http.Request, s session) {
		a.page(w, r, s, "backup", map[string]any{"CanRestore": supervised})
	})
	auth("GET /backup.zip", a.backup)
	auth("POST /backup/restaurar", a.restore)
	auth("GET /sobre", func(w http.ResponseWriter, r *http.Request, s session) {
		a.page(w, r, s, "sobre", map[string]any{"Version": version, "Termo": termo})
	})
	return mux
}

// newAuth cria o controle de sessão. Vendas e admin têm instâncias separadas (cookies e sessões próprias),
// pois podem rodar em processos diferentes.
func newAuth(st *Store, cookie string, sales bool) *admin {
	a := &admin{st: st, sessions: map[string]session{}, cookie: cookie, sales: sales}
	a.tpl = template.Must(template.New("").Funcs(template.FuncMap{
		"brl":   brl,
		"price": func(c int64) string { return strings.TrimPrefix(brl(c), "R$ ") },
		"date":  func(s string) string { return fmtDate(s) },
		"day": func(s string) string { // YYYY-MM-DD → "qua, 02/12/2026"
			t, err := time.Parse("2006-01-02", s)
			if err != nil {
				return s
			}
			return [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}[t.Weekday()] + ", " + t.Format("02/01/2006")
		},
		"hour": func(s string) string { return strings.TrimSpace(fmtDate(s)[10:]) },
		"sub":  func(a, b int64) int64 { return a - b },
		"mul":  func(a, b int64) int64 { return a * b },
		"q":    url.QueryEscape,
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i].(string)] = kv[i+1]
			}
			return m
		},
	}).ParseFS(webFS, "web/admin/*.html"))
	return a
}

type authFn func(pattern string, fn func(http.ResponseWriter, *http.Request, session))

// mountLogin registra login, primeiro acesso e sair; devolve o registrador de rotas protegidas.
func (a *admin) mountLogin(mux *http.ServeMux) authFn {
	mux.HandleFunc("GET /admin.css", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, webFS, "web/admin/admin.css") })
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		a.render(w, "login", map[string]any{"Setup": !a.st.HasUsers()})
	})
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("POST /primeiro-acesso", a.firstUser)
	auth := func(pattern string, fn func(http.ResponseWriter, *http.Request, session)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			s, ok := a.session(r)
			if !ok {
				if strings.HasPrefix(r.URL.Path, "/api/") {
					writeJSON(w, 401, map[string]any{"error": "Sessão encerrada. Entre novamente."})
				} else {
					http.Redirect(w, r, "/login", http.StatusSeeOther)
				}
				return
			}
			fn(w, r, s)
		})
	}
	auth("POST /logout", a.logout)
	return auth
}

// ---------- usuários ----------

func (a *admin) users(w http.ResponseWriter, r *http.Request, s session) {
	us, err := a.st.Users()
	if err != nil {
		fail(w, err)
		return
	}
	a.page(w, r, s, "usuarios", map[string]any{"Users": us, "Me": s.userID})
}

// withPw confere senha e confirmação antes de chamar fn.
func withPw(r *http.Request, fn func(pw string) error) error {
	if r.FormValue("senha") != r.FormValue("senha2") {
		return UserError("As senhas não conferem.")
	}
	return fn(r.FormValue("senha"))
}

// ---------- sessão ----------

func (a *admin) session(r *http.Request) (session, bool) {
	c, err := r.Cookie(a.cookie)
	if err != nil {
		return session{}, false
	}
	if a.sales { // vendas: sessão no banco, sobrevive a reinícios do app
		id, name, role, ok := a.st.SessionUser(c.Value)
		if !ok || !a.allowed(role) {
			return session{}, false
		}
		return session{userID: id, name: name, role: role}, true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[c.Value]
	// ponytail: 1 consulta por requisição ao banco local; derruba na hora quem foi desativado
	if ok {
		s.role = a.st.UserRole(s.userID) // "" se desativado
	}
	if !ok || time.Now().After(s.expires) || !a.allowed(s.role) {
		delete(a.sessions, c.Value)
		return session{}, false
	}
	s.expires = time.Now().Add(8 * time.Hour)
	a.sessions[c.Value] = s
	return s, true
}

func (a *admin) login(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("nome")
	id, ok := a.st.Login(name, r.FormValue("senha"))
	if !ok {
		log.Printf("login admin recusado para %q", name)
		time.Sleep(time.Second)
		w.WriteHeader(http.StatusUnauthorized)
		a.render(w, "login", map[string]any{"Error": "Usuário ou senha inválidos.", "Name": name})
		return
	}
	if !a.allowed(a.st.UserRole(id)) {
		log.Printf("login admin recusado para %q: nível só vendas", name)
		w.WriteHeader(http.StatusForbidden)
		a.render(w, "login", map[string]any{"Error": "Este usuário tem acesso somente às vendas.", "Name": name})
		return
	}
	a.startSession(w, r, id, name)
}

func (a *admin) startSession(w http.ResponseWriter, r *http.Request, id int64, name string) {
	b := make([]byte, 24)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	ck := &http.Cookie{Name: a.cookie, Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode}
	if a.sales {
		if err := a.st.SaveSession(tok, id); err != nil {
			fail(w, err)
			return
		}
		ck.MaxAge = 400 * 24 * 3600 // cookie persistente; a validade real (90 dias sem uso) fica no banco
	} else {
		a.mu.Lock()
		a.sessions[tok] = session{userID: id, name: strings.TrimSpace(name), expires: time.Now().Add(8 * time.Hour)}
		a.mu.Unlock()
		// ponytail: sessões do admin em memória de propósito; reiniciar o app exige novo login no admin.
	}
	http.SetCookie(w, ck)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *admin) firstUser(w http.ResponseWriter, r *http.Request) {
	name, pw := r.FormValue("nome"), r.FormValue("senha")
	var err error
	var id int64
	if pw != r.FormValue("senha2") {
		err = UserError("As senhas não conferem.")
	} else {
		id, err = a.st.CreateFirstUser(name, pw)
	}
	if err != nil {
		var ue UserError
		if !errors.As(err, &ue) {
			log.Print("primeiro acesso: ", err)
			err = UserError("Erro interno ao criar o administrador.")
		}
		w.WriteHeader(http.StatusBadRequest)
		a.render(w, "login", map[string]any{"Setup": !a.st.HasUsers(), "Error": err.Error(), "Name": name})
		return
	}
	log.Printf("administrador %q criado no primeiro acesso", name)
	a.startSession(w, r, id, name)
}

func (a *admin) demo(w http.ResponseWriter, r *http.Request, s session) {
	err := seedDemo(a.st, a.dataDir)
	if err != nil && err.Error() == "já existem produtos cadastrados; dados de teste não foram criados" {
		err = UserError(err.Error())
	}
	done(w, r, "/produtos", err, "Produtos de teste criados.")
}

func (a *admin) logout(w http.ResponseWriter, r *http.Request, s session) {
	if c, err := r.Cookie(a.cookie); err == nil {
		a.st.DeleteSession(c.Value)
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: a.cookie, Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ---------- helpers ----------

func (a *admin) render(w http.ResponseWriter, name string, data map[string]any) {
	data["Sales"] = a.sales // a tela de login muda de título conforme o servidor
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.tpl.ExecuteTemplate(w, name, data); err != nil {
		log.Print("template ", name, ": ", err)
	}
}

// page renderiza com sessão e mensagem flash (?ok= / ?erro=).
func (a *admin) page(w http.ResponseWriter, r *http.Request, s session, name string, data map[string]any) {
	data["User"] = s.name
	data["Ok"] = r.URL.Query().Get("ok")
	data["Err"] = r.URL.Query().Get("erro")
	a.render(w, name, data)
}

// done redireciona após um POST, levando sucesso ou erro de regra de negócio.
func done(w http.ResponseWriter, r *http.Request, to string, err error, okMsg string) {
	var ue UserError
	var se StockError
	sep := "?"
	if strings.Contains(to, "?") {
		sep = "&"
	}
	switch {
	case err == nil:
		to += sep + "ok=" + url.QueryEscape(okMsg)
	case errors.As(err, &ue):
		to += sep + "erro=" + url.QueryEscape(ue.Error())
	case errors.As(err, &se):
		to += sep + "erro=" + url.QueryEscape(se.Error())
	default:
		log.Print("erro admin: ", err)
		to += sep + "erro=" + url.QueryEscape("Erro interno; nada foi alterado. Veja o log.")
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, nil)
		return
	}
	log.Print("erro admin: ", err)
	http.Error(w, "Erro interno ao acessar os dados.", 500)
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func formInt(r *http.Request, k string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue(k)), 10, 64)
	return n
}

// parseMoney aceita "12,50", "12.50", "1.234,50" ou "12".
func parseMoney(s string) (int64, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "R$"))
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f < 0 || f > 1e7 {
		return 0, false
	}
	return int64(f*100 + 0.5), true
}

func brl(c int64) string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	ints := strconv.FormatInt(c/100, 10)
	for i := len(ints) - 3; i > 0; i -= 3 {
		ints = ints[:i] + "." + ints[i:]
	}
	return fmt.Sprintf("%sR$ %s,%02d", sign, ints, c%100)
}

func fmtDate(s string) string {
	t, err := time.Parse(timeFmt, s)
	if err != nil {
		return s
	}
	return t.Format("02/01/2006 15:04")
}

// ---------- categorias ----------

func (a *admin) categories(w http.ResponseWriter, r *http.Request, s session) {
	cats, err := a.st.Categories(false)
	if err != nil {
		fail(w, err)
		return
	}
	a.page(w, r, s, "categorias", map[string]any{"Categories": cats})
}

func (a *admin) saveCategory(w http.ResponseWriter, r *http.Request, s session) {
	err := a.st.SaveCategory(Category{
		ID: formInt(r, "id"), Name: r.FormValue("nome"), Icon: strings.TrimSpace(r.FormValue("icone")),
		Sort: int(formInt(r, "ordem")), Active: r.FormValue("ativo") != "",
	})
	done(w, r, "/categorias", err, "Categoria salva.")
}

// ---------- produtos ----------

func (a *admin) products(w http.ResponseWriter, r *http.Request, s session) {
	ps, err := a.st.Products(false)
	if err != nil {
		fail(w, err)
		return
	}
	a.page(w, r, s, "produtos", map[string]any{"Products": ps})
}

func (a *admin) productForm(w http.ResponseWriter, r *http.Request, s session) {
	cats, err := a.st.Categories(false)
	if err != nil {
		fail(w, err)
		return
	}
	data := map[string]any{"Categories": cats, "P": Product{Active: true}}
	if id := pathID(r); id != 0 {
		p, err := a.st.Product(id)
		if err != nil {
			fail(w, err)
			return
		}
		mv, err := a.st.Movements(id, "", "", 100)
		if err != nil {
			fail(w, err)
			return
		}
		data["P"], data["Movements"] = p, mv
	}
	a.page(w, r, s, "produto", data)
}

func (a *admin) saveProduct(w http.ResponseWriter, r *http.Request, s session) {
	id := pathID(r)
	back := "/produtos/" + strconv.FormatInt(id, 10)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		done(w, r, back, UserError("Formulário inválido ou imagem grande demais (máx. 16 MB)."), "")
		return
	}
	price, ok := parseMoney(r.FormValue("preco"))
	if !ok {
		done(w, r, back, UserError("Preço inválido."), "")
		return
	}
	p := Product{ID: id, CategoryID: formInt(r, "categoria"), Name: r.FormValue("nome"),
		Description: strings.TrimSpace(r.FormValue("descricao")), PriceCents: price,
		Stock: formInt(r, "estoque"), Active: r.FormValue("ativo") != ""}
	if id != 0 {
		old, err := a.st.Product(id)
		if err != nil {
			fail(w, err)
			return
		}
		p.Image = old.Image
	}
	if f, _, err := r.FormFile("foto"); err == nil {
		name, err := a.saveImage(f)
		f.Close()
		if err != nil {
			done(w, r, back, UserError("Não foi possível ler a imagem (use JPG, PNG ou WEBP)."), "")
			return
		}
		p.Image = name // ponytail: a foto anterior fica no disco (histórico/backup); limpar se espaço apertar
	} else if r.FormValue("remover_foto") != "" {
		p.Image = ""
	}
	newID, err := a.st.SaveProduct(p, s.userID)
	if err == nil {
		back = "/produtos/" + strconv.FormatInt(newID, 10)
	}
	done(w, r, back, err, "Produto salvo.")
}

// saveImage reduz a foto para no máx. 600px e grava como JPEG na pasta de imagens.
func (a *admin) saveImage(f io.Reader) (string, error) {
	src, _, err := image.Decode(io.LimitReader(f, 16<<20))
	if err != nil {
		return "", err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if m := max(w, h); m > 600 {
		w, h = w*600/m, h*600/m
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	rb := make([]byte, 12)
	rand.Read(rb)
	name := hex.EncodeToString(rb) + ".jpg"
	out, err := os.Create(filepath.Join(a.dataDir, "images", name))
	if err != nil {
		return "", err
	}
	if err := jpeg.Encode(out, dst, &jpeg.Options{Quality: 82}); err != nil {
		out.Close()
		return "", err
	}
	return name, out.Close()
}

func (a *admin) adjustStock(w http.ResponseWriter, r *http.Request, s session) {
	id := pathID(r)
	delta := formInt(r, "quantidade")
	if r.FormValue("sentido") == "saida" {
		delta = -delta
	}
	err := a.st.AdjustStock(id, delta, r.FormValue("tipo"), r.FormValue("motivo"), s.userID)
	done(w, r, "/produtos/"+strconv.FormatInt(id, 10), err, "Estoque atualizado.")
}

// ---------- pedidos ----------

func (a *admin) orders(w http.ResponseWriter, r *http.Request, s session) {
	q := r.URL.Query()
	f := OrderFilter{From: q.Get("de"), To: q.Get("ate"), Status: q.Get("situacao"), Name: strings.TrimSpace(q.Get("nome")), Limit: 300}
	if f.To != "" {
		f.To = nextDay(f.To)
	}
	list, err := a.st.Orders(f)
	if err != nil {
		fail(w, err)
		return
	}
	a.page(w, r, s, "pedidos", map[string]any{"Orders": list, "Q": q})
}

func (a *admin) order(w http.ResponseWriter, r *http.Request, s session) {
	o, err := a.st.Order(pathID(r))
	if err != nil {
		fail(w, err)
		return
	}
	a.page(w, r, s, "pedido", map[string]any{"O": o})
}

func (a *admin) settle(w http.ResponseWriter, r *http.Request, s session) {
	id := pathID(r)
	err := a.st.SettleOrder(id, r.FormValue("forma"), s.userID)
	done(w, r, "/pedidos/"+strconv.FormatInt(id, 10), err, "Pagamento recebido.")
}

func (a *admin) cancelItem(w http.ResponseWriter, r *http.Request, s session) {
	id := pathID(r)
	back := "/pedidos/" + strconv.FormatInt(id, 10)
	dev := r.FormValue("devolver")
	if dev != "sim" && dev != "nao" {
		done(w, r, back, UserError("Escolha se a quantidade volta ou não ao estoque."), "")
		return
	}
	// confere que o item pertence ao pedido da URL
	itemID := formInt(r, "item")
	var owner int64
	if err := a.st.db.QueryRow(`SELECT order_id FROM order_items WHERE id = ?`, itemID).Scan(&owner); err != nil || owner != id {
		done(w, r, back, UserError("Item não encontrado neste pedido."), "")
		return
	}
	err := a.st.CancelItem(itemID, formInt(r, "quantidade"), r.FormValue("motivo"), dev == "sim", s.userID)
	done(w, r, back, err, "Cancelamento registrado.")
}

func (a *admin) cancelOrder(w http.ResponseWriter, r *http.Request, s session) {
	id := pathID(r)
	back := "/pedidos/" + strconv.FormatInt(id, 10)
	dev := r.FormValue("devolver")
	if dev != "sim" && dev != "nao" {
		done(w, r, back, UserError("Escolha se as quantidades voltam ou não ao estoque."), "")
		return
	}
	err := a.st.CancelOrder(id, r.FormValue("motivo"), dev == "sim", s.userID)
	done(w, r, back, err, "Pedido cancelado por completo.")
}

func (a *admin) pending(w http.ResponseWriter, r *http.Request, s session) {
	name := strings.TrimSpace(r.URL.Query().Get("nome"))
	ps, err := a.st.PendingByPerson(name)
	if err != nil {
		fail(w, err)
		return
	}
	var total int64
	for _, p := range ps {
		total += p.AmountCents
	}
	a.page(w, r, s, "pendentes", map[string]any{"People": ps, "Name": name, "Total": total})
}

// period lê ?de=&ate= (YYYY-MM-DD); vazio = hoje.
func period(r *http.Request) (from, to string) {
	today := time.Now().Format("2006-01-02")
	from, to = r.URL.Query().Get("de"), r.URL.Query().Get("ate")
	if from == "" {
		from = today
	}
	if to == "" {
		to = today
	}
	return from, to
}

func (a *admin) ordersReport(w http.ResponseWriter, r *http.Request, s session, method, tpl string) {
	from, to := period(r)
	name := r.URL.Query().Get("nome")
	days, total, err := a.st.OrdersReport(from, to, method, name)
	if err != nil {
		fail(w, err)
		return
	}
	if tpl == "pdf" {
		file, write := "vendas", func(out io.Writer) error { return writeSalesPDF(out, from, to, days, total) }
		if method == "DEPOIS" {
			file, write = "pedidos-depois", func(out io.Writer) error { return writeLaterPDF(out, from, to, name, days, total) }
		}
		file += "_" + from
		if to != from {
			file += "_a_" + to
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+file+`.pdf"`)
		if err := write(w); err != nil {
			log.Print("pdf: ", err)
		}
		return
	}
	pdf := strings.TrimSuffix(r.URL.Path, "/") + ".pdf?" + url.Values{"de": {from}, "ate": {to}, "nome": {name}}.Encode()
	a.page(w, r, s, tpl, map[string]any{"From": from, "To": to, "Name": name, "Days": days, "T": total, "PDF": pdf})
}

func (a *admin) report(w http.ResponseWriter, r *http.Request, s session) {
	from, to := period(r)
	rep, err := a.st.BuildReport(from, to)
	if err != nil {
		fail(w, err)
		return
	}
	a.page(w, r, s, "relatorios", map[string]any{"R": rep})
}

// ---------- backup ----------

func (a *admin) backup(w http.ResponseWriter, r *http.Request, s session) {
	tmp := filepath.Join(a.dataDir, fmt.Sprintf("backup-%d.db", time.Now().UnixNano()))
	defer os.Remove(tmp)
	// VACUUM INTO gera uma cópia consistente mesmo com o banco em uso
	if _, err := a.st.db.Exec(`VACUUM INTO ?`, tmp); err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cantina-backup-%s.zip"`, time.Now().Format("2006-01-02-1504")))
	zw := zip.NewWriter(w)
	err := addFile(zw, tmp, "cantina.db")
	imgs, _ := os.ReadDir(filepath.Join(a.dataDir, "images"))
	for _, e := range imgs {
		if err == nil && !e.IsDir() {
			err = addFile(zw, filepath.Join(a.dataDir, "images", e.Name()), "images/"+e.Name())
		}
	}
	if err == nil {
		err = zw.Close()
	}
	if err != nil {
		log.Print("backup: ", err) // cabeçalho já enviado; o zip sai truncado e inválido
		return
	}
	log.Printf("backup gerado por %s", s.name)
}

func addFile(zw *zip.Writer, path, name string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dst, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, f)
	return err
}

// supervised: o processo roda sob o serviço do APK, que o reinicia se ele sair.
// Só assim a restauração pela tela é segura (ninguém mais está com o banco aberto).
var supervised bool

const pendingRestore = "restaurar.zip"

var exit = os.Exit // trocado nos testes

// restore recebe o zip pelo admin, confere e agenda a troca dos dados para a próxima inicialização;
// em seguida encerra o processo e o serviço do APK o reinicia (main aplica o zip antes de abrir o banco).
func (a *admin) restore(w http.ResponseWriter, r *http.Request, s session) {
	if !supervised {
		done(w, r, "/backup", UserError("Restauração pela tela só no app do tablet. No computador use: cantina restaurar ARQUIVO.zip"), "")
		return
	}
	tmp := filepath.Join(a.dataDir, "restaurar.tmp")
	defer os.Remove(tmp)
	confirmed, got := false, false
	r.Body = http.MaxBytesReader(w, r.Body, 2<<30) // ponytail: 2 GB, fotos inclusas
	reader, err := r.MultipartReader()
	if err != nil {
		done(w, r, "/backup", UserError("Envio inválido."), "")
		return
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			done(w, r, "/backup", UserError("Falha ao receber o arquivo. Tente de novo."), "")
			return
		}
		switch part.FormName() {
		case "confirmo":
			confirmed = true
		case "arquivo":
			if part.FileName() == "" {
				continue
			}
			f, err := os.Create(tmp)
			if err == nil {
				_, err = io.Copy(f, part)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
			}
			if err != nil {
				log.Print("restaurar: ", err)
				done(w, r, "/backup", UserError("Falha ao receber o arquivo (espaço ou tamanho). Nada foi alterado."), "")
				return
			}
			got = true
		}
	}
	switch {
	case !got:
		err = UserError("Escolha o arquivo de backup (.zip).")
	case !confirmed:
		err = UserError("Marque a confirmação de que os dados atuais serão substituídos.")
	default:
		err = checkBackup(tmp, a.dataDir)
	}
	if err == nil {
		err = os.Rename(tmp, filepath.Join(a.dataDir, pendingRestore))
	}
	if err != nil {
		done(w, r, "/backup", err, "")
		return
	}
	log.Printf("restauração de backup pedida por %s; reiniciando", s.name)
	a.render(w, "restaurando", map[string]any{})
	go func() {
		time.Sleep(time.Second) // deixa a resposta chegar ao tablet
		a.st.db.Close()
		exit(0)
	}()
}

// checkBackup confere o zip antes de qualquer troca: tem cantina.db, o banco abre e tem um administrador ativo.
func checkBackup(zipPath, dataDir string) error {
	bad := UserError("Este arquivo não é um backup válido da Cantina. Nada foi alterado.")
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return bad
	}
	defer zr.Close()
	test := filepath.Join(dataDir, "restaurar-teste.db")
	defer func() {
		for _, x := range []string{"", "-wal", "-shm"} {
			os.Remove(test + x)
		}
	}()
	found := false
	for _, f := range zr.File {
		if f.Name == "cantina.db" {
			found = true
			if err := extract(f, test); err != nil {
				return bad
			}
		}
	}
	if !found {
		return bad
	}
	db, err := openDB(test)
	if err != nil {
		log.Print("restaurar: ", err)
		return bad
	}
	defer db.Close()
	var admins int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = ? AND active = 1`, RoleAdmin).Scan(&admins); err != nil {
		return bad
	}
	if admins == 0 {
		return UserError("O backup não tem nenhum administrador ativo; ninguém conseguiria entrar no admin. Nada foi alterado.")
	}
	return nil
}

// applyPendingRestore aplica, antes de abrir o banco, o backup enviado pelo admin.
func applyPendingRestore(dataDir string) {
	zipPath := filepath.Join(dataDir, pendingRestore)
	if _, err := os.Stat(zipPath); err != nil {
		return
	}
	if err := restoreBackup(zipPath, dataDir); err != nil {
		log.Print("restauração falhou; dados atuais mantidos: ", err)
		os.Rename(zipPath, filepath.Join(dataDir, "restauracao-falhou-"+time.Now().Format("20060102-150405")+".zip"))
		return
	}
	os.Remove(zipPath)
}

// restoreBackup guarda os dados atuais em data/antes-da-restauracao-<data> e extrai o zip.
func restoreBackup(zipPath, dataDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	hasDB := false
	for _, f := range zr.File {
		hasDB = hasDB || f.Name == "cantina.db"
	}
	if !hasDB {
		return errors.New("arquivo não contém cantina.db")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	old := filepath.Join(dataDir, "antes-da-restauracao-"+time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(old, 0o755); err != nil {
		return err
	}
	files := []string{"cantina.db", "cantina.db-wal", "cantina.db-shm", "images"}
	for _, n := range files {
		if err := os.Rename(filepath.Join(dataDir, n), filepath.Join(old, n)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := extractBackup(zr, dataDir); err != nil {
		// volta os dados anteriores: uma restauração pela metade não pode substituir o banco bom
		for _, n := range files {
			os.RemoveAll(filepath.Join(dataDir, n))
			os.Rename(filepath.Join(old, n), filepath.Join(dataDir, n))
		}
		os.Remove(old)
		return err
	}
	log.Print("backup restaurado; dados anteriores guardados em ", old)
	return nil
}

func extractBackup(zr *zip.ReadCloser, dataDir string) error {
	if err := os.MkdirAll(filepath.Join(dataDir, "images"), 0o755); err != nil {
		return err
	}
	for _, f := range zr.File {
		name := filepath.Base(f.Name) // impede caminhos com ../
		var dst string
		switch {
		case f.Name == "cantina.db":
			dst = filepath.Join(dataDir, "cantina.db")
		case strings.HasPrefix(f.Name, "images/") && name != "" && name != "." && name != "images":
			dst = filepath.Join(dataDir, "images", name)
		default:
			continue
		}
		if err := extract(f, dst); err != nil {
			return err
		}
	}
	return nil
}

func extract(f *zip.File, dst string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
