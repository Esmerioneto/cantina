package main

import (
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// TestAccessLevels: VENDAS vende mas não entra no admin; ADMIN entra nos dois; sem login nada passa;
// desativar derruba a sessão aberta; o pedido registra quem vendeu.
func TestAccessLevels(t *testing.T) {
	st, me := newStore(t) // "admin" (ADMIN)
	must(t, st.CreateUser("caixa", "1234", RoleSales))
	p := product(t, st, "Pastel", 1000, 5)
	dir := t.TempDir()
	sales := httptest.NewServer(salesHandler(st, dir))
	adm := httptest.NewServer(adminHandler(st, dir, ""))
	defer sales.Close()
	defer adm.Close()

	client := func() *http.Client {
		jar, _ := cookiejar.New(nil)
		return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	status := func(c *http.Client, method, u, body string) int {
		req, _ := http.NewRequest(method, u, strings.NewReader(body))
		if method == "POST" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		res, err := c.Do(req)
		must(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	login := func(c *http.Client, base, name string) int {
		return status(c, "POST", base+"/login", url.Values{"nome": {name}, "senha": {"1234"}}.Encode())
	}

	anon := client()
	if status(anon, "GET", sales.URL+"/", "") != 303 || status(anon, "GET", sales.URL+"/api/catalog", "") != 401 {
		t.Fatal("vendas sem login deveria ser bloqueada")
	}

	caixa := client()
	if login(caixa, sales.URL, "caixa") != 303 || status(caixa, "GET", sales.URL+"/api/catalog", "") != 200 {
		t.Fatal("VENDAS deveria entrar nas vendas")
	}
	if login(caixa, adm.URL, "caixa") != 403 {
		t.Fatal("VENDAS não pode entrar no admin")
	}
	req, _ := http.NewRequest("POST", sales.URL+"/api/orders", strings.NewReader(`{"client_ref":"x1","payment_method":"PIX","items":[{"product_id":`+itoa(p)+`,"quantity":1}]}`))
	res, err := caixa.Do(req)
	must(t, err)
	res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("venda do caixa: %d", res.StatusCode)
	}
	if o, _ := st.Order(1); o.SellerName != "caixa" {
		t.Fatalf("vendedor = %q", o.SellerName)
	}

	boss := client()
	if login(boss, adm.URL, "admin") != 303 || status(boss, "GET", adm.URL+"/usuarios", "") != 200 {
		t.Fatal("ADMIN deveria entrar no admin")
	}
	// erro de template sai como página vazia (tela preta no tablet)
	for _, p := range []string{"/relatorios", "/relatorios/vendas", "/relatorios/depois", "/pedidos", "/pendentes", "/produtos", "/categorias", "/usuarios", "/sobre"} {
		res, err := boss.Get(adm.URL + p)
		must(t, err)
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if !strings.Contains(string(b), "</html>") {
			t.Fatalf("%s renderizou incompleto (%d bytes)", p, len(b))
		}
		if p == "/sobre" && !strings.Contains(string(b), "Exclusão de responsabilidade") {
			t.Fatal("/sobre sem o termo de responsabilidade")
		}
	}
	if login(boss, sales.URL, "admin") != 303 {
		t.Fatal("ADMIN deveria entrar nas vendas")
	}

	// rebaixar e desativar valem na hora, sem novo login
	us, _ := st.Users()
	var caixaID int64
	for _, u := range us {
		if u.Name == "caixa" {
			caixaID = u.ID
		}
	}
	must(t, st.SetUserActive(caixaID, false, me))
	if status(caixa, "GET", sales.URL+"/api/catalog", "") != 401 {
		t.Fatal("sessão de usuário desativado deveria cair")
	}
	must(t, st.SetUserRole(1, RoleSales, 99)) // outro admin rebaixa "admin"
	if status(boss, "GET", adm.URL+"/usuarios", "") != 303 {
		t.Fatal("admin rebaixado deveria perder o admin na hora")
	}
	if status(boss, "GET", sales.URL+"/api/catalog", "") != 200 {
		t.Fatal("rebaixado continua nas vendas")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// TestSalesSessionSurvivesRestart: o login das vendas vale num servidor novo (app reiniciado);
// o do admin não. Sair e desativar continuam derrubando a sessão.
func TestSalesSessionSurvivesRestart(t *testing.T) {
	st, me := newStore(t)
	must(t, st.CreateUser("caixa", "1234", RoleSales))
	dir := t.TempDir()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(base string) int {
		res, err := c.Get(base + "/api/catalog")
		must(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	post := func(u string, v url.Values) {
		res, err := c.PostForm(u, v)
		must(t, err)
		res.Body.Close()
	}

	// cookiejar separa por host:porta; reaproveita o mesmo endereço entre "reinícios"
	ln := httptest.NewUnstartedServer(salesHandler(st, dir))
	ln.Start()
	addr := ln.Listener.Addr().String()
	post(ln.URL+"/login", url.Values{"nome": {"caixa"}, "senha": {"1234"}})
	ln.Close()

	restart := func() *httptest.Server {
		srv := httptest.NewUnstartedServer(salesHandler(st, dir))
		l, err := net.Listen("tcp", addr)
		must(t, err)
		srv.Listener = l
		srv.Start()
		return srv
	}
	srv := restart()
	if get(srv.URL) != 200 {
		t.Fatal("login das vendas deveria sobreviver ao reinício")
	}
	post(srv.URL+"/logout", nil)
	if get(srv.URL) != 401 {
		t.Fatal("sair deveria encerrar a sessão")
	}
	post(srv.URL+"/login", url.Values{"nome": {"caixa"}, "senha": {"1234"}})
	srv.Close()

	us, _ := st.Users()
	for _, u := range us {
		if u.Name == "caixa" {
			must(t, st.SetUserActive(u.ID, false, me))
		}
	}
	srv = restart()
	defer srv.Close()
	if get(srv.URL) != 401 {
		t.Fatal("usuário desativado não pode continuar logado")
	}
}
