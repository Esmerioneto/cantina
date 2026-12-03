package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRestoreFromAdmin: baixa um backup, muda os dados, restaura pela tela e confere que o
// reinício (applyPendingRestore) volta ao estado do backup. Arquivo inválido não altera nada.
func TestRestoreFromAdmin(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "cantina.db")
	db, err := openDB(dbPath)
	must(t, err)
	st := &Store{db}
	must(t, st.SetUser("admin", "1234"))
	must(t, st.SaveCategory(Category{Name: "Antes", Active: true}))

	supervised = true
	exited := make(chan int, 1)
	exit = func(code int) { exited <- code }
	defer func() { supervised, exit = false, os.Exit }()

	srv := httptest.NewServer(adminHandler(st, dir, dbPath))
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	res, err := c.PostForm(srv.URL+"/login", url.Values{"nome": {"admin"}, "senha": {"1234"}})
	must(t, err)
	res.Body.Close()

	res, err = c.Get(srv.URL + "/backup.zip")
	must(t, err)
	backup, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.Header.Get("Content-Type") != "application/zip" {
		t.Fatalf("backup: %s", res.Header.Get("Content-Type"))
	}
	must(t, st.SaveCategory(Category{Name: "Depois do backup", Active: true}))

	upload := func(name string, data []byte, confirm bool) string {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		if confirm {
			mw.WriteField("confirmo", "1")
		}
		fw, _ := mw.CreateFormFile("arquivo", name)
		fw.Write(data)
		mw.Close()
		res, err := c.Post(srv.URL+"/backup/restaurar", mw.FormDataContentType(), &b)
		must(t, err)
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return string(body)
	}

	if body := upload("x.zip", []byte("não é zip"), true); !strings.Contains(body, "não é um backup válido") {
		t.Fatal("arquivo inválido deveria ser recusado")
	}
	if body := upload("b.zip", backup, false); !strings.Contains(body, "Marque a confirmação") {
		t.Fatal("sem confirmação deveria ser recusado")
	}
	if _, err := os.Stat(filepath.Join(dir, pendingRestore)); err == nil {
		t.Fatal("recusas não podem agendar restauração")
	}

	if body := upload("b.zip", backup, true); !strings.Contains(body, "Restaurando o backup") {
		t.Fatalf("restauração não aceita: %.300s", body)
	}
	if code := <-exited; code != 0 {
		t.Fatalf("saída %d", code)
	}

	// "reinício": aplica o zip pendente e reabre o banco
	applyPendingRestore(dir)
	if _, err := os.Stat(filepath.Join(dir, pendingRestore)); err == nil {
		t.Fatal("zip pendente deveria ser removido")
	}
	db2, err := openDB(dbPath)
	must(t, err)
	defer db2.Close()
	cats, err := (&Store{db2}).Categories(false)
	must(t, err)
	if len(cats) != 1 || cats[0].Name != "Antes" {
		t.Fatalf("categorias após restaurar: %+v", cats)
	}
	old, _ := filepath.Glob(filepath.Join(dir, "antes-da-restauracao-*", "cantina.db"))
	if len(old) != 1 {
		t.Fatal("dados anteriores deveriam ficar guardados")
	}
}
