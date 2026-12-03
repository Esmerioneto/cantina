package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newStore(t *testing.T) (*Store, int64) {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	st := &Store{db}
	must(t, st.SetUser("admin", "1234"))
	uid, ok := st.Login("admin", "1234")
	if !ok {
		t.Fatal("login falhou")
	}
	must(t, st.SaveCategory(Category{Name: "Lanches", Active: true}))
	return st, uid
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func product(t *testing.T, st *Store, name string, price, stock int64) int64 {
	t.Helper()
	id, err := st.SaveProduct(Product{CategoryID: 1, Name: name, PriceCents: price, Stock: stock, Active: true}, 1)
	must(t, err)
	return id
}

func order(ref, method, name string, items ...int64) OrderInput {
	in := OrderInput{ClientRef: ref, PaymentMethod: method, CustomerName: name}
	for i := 0; i < len(items); i += 2 {
		in.Items = append(in.Items, OrderItemInput{ProductID: items[i], Quantity: items[i+1]})
	}
	return in
}

func stock(t *testing.T, st *Store, id int64) int64 {
	p, err := st.Product(id)
	must(t, err)
	return p.Stock
}

func TestCreateOrderPaidAndPending(t *testing.T) {
	st, _ := newStore(t)
	burger := product(t, st, "Hambúrguer", 1500, 10)
	soda := product(t, st, "Refri", 600, 10)

	res, err := st.CreateOrder(order("a", "PIX", "", burger, 2, soda, 1))
	must(t, err)
	if res.Status != "PAGO" || res.TotalCents != 3600 {
		t.Fatalf("pedido pago inesperado: %+v", res)
	}
	o, _ := st.Order(res.ID)
	if o.Payment == nil || o.Payment.Method != "PIX" || o.Payment.AmountCents != 3600 {
		t.Fatalf("pagamento: %+v", o.Payment)
	}
	if stock(t, st, burger) != 8 {
		t.Fatal("estoque não baixou")
	}

	if _, err := st.CreateOrder(order("b", "DEPOIS", "  ", burger, 1)); !isUserErr(err) {
		t.Fatal("DEPOIS sem nome deveria falhar")
	}
	res, err = st.CreateOrder(order("c", "DEPOIS", " Maria  Silva ", burger, 1))
	must(t, err)
	if res.Status != "PENDENTE" || res.CustomerName != "Maria Silva" {
		t.Fatalf("pendente: %+v", res)
	}
	if o, _ := st.Order(res.ID); o.Payment != nil {
		t.Fatal("pedido pendente não pode ter pagamento")
	}
	if stock(t, st, burger) != 7 {
		t.Fatal("pendente também baixa estoque")
	}
}

func TestOrderStockRollbackAndIdempotency(t *testing.T) {
	st, _ := newStore(t)
	a := product(t, st, "A", 100, 5)
	b := product(t, st, "B", 100, 1)

	_, err := st.CreateOrder(order("x", "DINHEIRO", "", a, 2, b, 2))
	var se StockError
	if !errors.As(err, &se) || se.ProductID != b || se.Available != 1 {
		t.Fatalf("esperava StockError de B, veio %v", err)
	}
	if stock(t, st, a) != 5 {
		t.Fatal("falha deveria reverter a baixa de A")
	}
	if list, _ := st.Orders(OrderFilter{Limit: 10}); len(list) != 0 {
		t.Fatal("pedido com falha não pode ficar gravado")
	}

	r1, err := st.CreateOrder(order("y", "DINHEIRO", "", a, 1))
	must(t, err)
	r2, err := st.CreateOrder(order("y", "DINHEIRO", "", a, 1))
	must(t, err)
	if r1.ID != r2.ID || stock(t, st, a) != 4 {
		t.Fatal("reenvio com mesmo client_ref não pode duplicar")
	}

	if _, err := st.SaveProduct(Product{ID: a, CategoryID: 1, Name: "A", PriceCents: 100, Active: false}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateOrder(order("z", "DINHEIRO", "", a, 1)); !errors.As(err, &se) {
		t.Fatal("produto inativo não pode ser vendido")
	}
}

func TestConcurrentOrdersNeverOversell(t *testing.T) {
	st, _ := newStore(t)
	p := product(t, st, "Último bolo", 800, 5)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := st.CreateOrder(order(fmt.Sprint("r", i), "DINHEIRO", "", p, 1))
			if err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			} else if !errors.As(err, new(StockError)) {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if ok != 5 || stock(t, st, p) != 0 {
		t.Fatalf("vendeu %d, estoque %d", ok, stock(t, st, p))
	}
}

func TestSettlePending(t *testing.T) {
	st, uid := newStore(t)
	p := product(t, st, "P", 1000, 10)
	r, _ := st.CreateOrder(order("a", "DEPOIS", "João", p, 2))
	st.CreateOrder(order("b", "DEPOIS", "joão", p, 1))

	people, _ := st.PendingByPerson("jo")
	if len(people) != 1 || people[0].AmountCents != 3000 || people[0].Orders != 2 {
		t.Fatalf("saldo por pessoa: %+v", people)
	}
	if err := st.SettleOrder(r.ID, "DEPOIS", uid); !isUserErr(err) {
		t.Fatal("forma de baixa inválida aceita")
	}
	must(t, st.SettleOrder(r.ID, "DINHEIRO", uid))
	if err := st.SettleOrder(r.ID, "PIX", uid); !isUserErr(err) {
		t.Fatal("baixa dupla deveria falhar")
	}
	o, _ := st.Order(r.ID)
	if o.Status != "PAGO" || o.Payment.AmountCents != 2000 || o.Payment.UserName != "admin" {
		t.Fatalf("baixa: %+v %+v", o, o.Payment)
	}
	if stock(t, st, p) != 7 {
		t.Fatal("baixa financeira não mexe no estoque")
	}
}

func TestCancelItems(t *testing.T) {
	st, uid := newStore(t)
	p := product(t, st, "P", 500, 10)
	pend, _ := st.CreateOrder(order("a", "DEPOIS", "Ana", p, 4))
	paid, _ := st.CreateOrder(order("b", "PIX", "", p, 2))
	op, _ := st.Order(pend.ID)
	item := op.Items[0].ID

	if err := st.CancelItem(item, 1, " ", true, uid); !isUserErr(err) {
		t.Fatal("cancelamento sem motivo aceito")
	}
	must(t, st.CancelItem(item, 1, "desistiu", true, uid))
	must(t, st.CancelItem(item, 2, "caiu no chão", false, uid))
	if err := st.CancelItem(item, 2, "de novo", true, uid); !isUserErr(err) {
		t.Fatal("permitiu cancelar mais que o vendido")
	}
	op, _ = st.Order(pend.ID)
	if op.NetCents != 500 || op.TotalCents != 2000 || op.Items[0].CancelledQty != 3 || len(op.Cancellations) != 2 {
		t.Fatalf("pedido após cancelamentos: %+v", op)
	}
	if stock(t, st, p) != 10-6+1 {
		t.Fatalf("só a devolução escolhida volta ao estoque: %d", stock(t, st, p))
	}
	people, _ := st.PendingByPerson("")
	if people[0].AmountCents != 500 {
		t.Fatal("pendente deve ser reduzido pelo cancelamento")
	}
	must(t, st.SettleOrder(pend.ID, "PIX", uid))
	if o, _ := st.Order(pend.ID); o.Payment.AmountCents != 500 {
		t.Fatal("baixa deve usar o valor líquido")
	}

	// pedido já pago: vira crédito, recebimento original intacto
	opaid, _ := st.Order(paid.ID)
	must(t, st.CancelItem(opaid.Items[0].ID, 1, "troca", true, uid))
	opaid, _ = st.Order(paid.ID)
	if opaid.Payment.AmountCents != 1000 || opaid.NetCents != 500 || opaid.Cancellations[0].OrderStatus != "PAGO" {
		t.Fatalf("pedido pago cancelado: %+v", opaid)
	}

	// relatório distingue bruto, cancelado, líquido e recebido
	today := now()[:10]
	rep, err := st.BuildReport(today, today)
	must(t, err)
	if rep.GrossCents != 3000 || rep.CancelledCents != 2000 || rep.NetCents != 1000 ||
		rep.ReceivedTotal != 1500 || rep.ReceivedLater != 500 || rep.CreditCents != 500 || rep.AllPending != 0 {
		t.Fatalf("relatório: %+v", rep)
	}

	// devolução ao estoque é única por cancelamento
	var n int
	st.db.QueryRow(`SELECT COUNT(*) FROM stock_movements WHERE type='DEVOLUCAO'`).Scan(&n)
	if n != 2 {
		t.Fatalf("devoluções: %d", n)
	}
	if _, err := st.db.Exec(`INSERT INTO stock_movements(product_id, quantity, type, origin, cancellation_id, created_at) VALUES(?,1,'DEVOLUCAO','CANCELAMENTO',1,'x')`, p); err == nil {
		t.Fatal("banco aceitou devolução duplicada")
	}
}

func TestAdjustStock(t *testing.T) {
	st, uid := newStore(t)
	p := product(t, st, "P", 100, 3)
	if err := st.AdjustStock(p, -1, "AJUSTE", "", uid); !isUserErr(err) {
		t.Fatal("ajuste sem motivo aceito")
	}
	if err := st.AdjustStock(p, -4, "AJUSTE", "perda", uid); !isUserErr(err) {
		t.Fatal("estoque negativo aceito")
	}
	must(t, st.AdjustStock(p, -1, "AJUSTE", "perda", uid))
	must(t, st.AdjustStock(p, 5, "ENTRADA", "", uid))
	mv, _ := st.Movements(p, "", "", 10)
	if stock(t, st, p) != 7 || len(mv) != 3 {
		t.Fatalf("estoque %d, movimentos %d", stock(t, st, p), len(mv))
	}
}

func TestMoney(t *testing.T) {
	for in, want := range map[string]int64{"12,50": 1250, "12.5": 1250, "R$ 1.234,56": 123456, "8": 800, "0,1": 10} {
		if got, ok := parseMoney(in); !ok || got != want {
			t.Errorf("parseMoney(%q) = %d", in, got)
		}
	}
	if _, ok := parseMoney("abc"); ok {
		t.Error("aceitou texto")
	}
	if brl(123456) != "R$ 1.234,56" || brl(-50) != "-R$ 0,50" {
		t.Error(brl(123456), brl(-50))
	}
	if !checkPassword(hashPassword("x1"), "x1") || checkPassword(hashPassword("x1"), "x2") {
		t.Error("hash de senha")
	}
}

func isUserErr(err error) bool { var ue UserError; return errors.As(err, &ue) }

func TestCancelWholeOrder(t *testing.T) {
	st, uid := newStore(t)
	a := product(t, st, "A", 500, 10)
	b := product(t, st, "B", 300, 10)
	pend, _ := st.CreateOrder(order("p", "DEPOIS", "Rui", a, 2, b, 3))
	paid, _ := st.CreateOrder(order("q", "DINHEIRO", "", a, 1))

	// parcial antes do total: o total cancela só o que restou
	op, _ := st.Order(pend.ID)
	must(t, st.CancelItem(op.Items[1].ID, 1, "parcial", false, uid))
	if err := st.CancelOrder(pend.ID, "", true, uid); !isUserErr(err) {
		t.Fatal("cancelamento total sem motivo aceito")
	}
	must(t, st.CancelOrder(pend.ID, "evento cancelado", true, uid))
	op, _ = st.Order(pend.ID)
	if op.NetCents != 0 || len(op.Cancellations) != 3 || op.Items[1].CancelledQty != 3 {
		t.Fatalf("pedido pendente após cancelamento total: %+v", op)
	}
	if stock(t, st, a) != 10-2-1+2 || stock(t, st, b) != 10-3+2 {
		t.Fatalf("estoque A=%d B=%d", stock(t, st, a), stock(t, st, b))
	}
	if err := st.CancelOrder(pend.ID, "de novo", true, uid); !isUserErr(err) {
		t.Fatal("cancelou duas vezes")
	}
	if people, _ := st.PendingByPerson(""); len(people) != 0 {
		t.Fatalf("pedido zerado não pode aparecer como pendente: %+v", people)
	}
	if err := st.SettleOrder(pend.ID, "PIX", uid); !isUserErr(err) {
		t.Fatal("baixa de pedido zerado aceita")
	}

	// pedido pago cancelado por completo: recebimento intacto, valor vira crédito
	must(t, st.CancelOrder(paid.ID, "devolução", false, uid))
	o, _ := st.Order(paid.ID)
	if o.NetCents != 0 || o.Payment.AmountCents != 500 || o.Cancellations[0].OrderStatus != "PAGO" {
		t.Fatalf("pedido pago cancelado: %+v", o)
	}
}

func TestFirstUserAndDemo(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "t.db"))
	must(t, err)
	defer db.Close()
	st := &Store{db}
	if st.HasUsers() {
		t.Fatal("banco novo sem usuários")
	}
	if _, err := st.CreateFirstUser("admin", "12"); !isUserErr(err) {
		t.Fatal("senha curta aceita")
	}
	if _, err := st.CreateFirstUser("admin", "1234"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateFirstUser("outro", "1234"); !isUserErr(err) {
		t.Fatal("primeiro acesso não pode criar um segundo usuário")
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "images"), 0o755)
	must(t, seedDemo(st, dir))
	ps, _ := st.Products(true)
	if len(ps) != 9 || ps[0].Image == "" {
		t.Fatalf("demo: %d produtos", len(ps))
	}
	if seedDemo(st, dir) == nil {
		t.Fatal("demo duplicado")
	}
}

func TestDiscounts(t *testing.T) {
	st, uid := newStore(t)
	a := product(t, st, "A", 1000, 10)
	b := product(t, st, "B", 333, 10)

	in := order("d1", "DEPOIS", "Ana", a, 3, b, 1)
	in.Items[0].DiscountCents = 500 // 3000 → 2500
	in.DiscountCents = 100          // 2833 → 2733, rateado
	res, err := st.CreateOrder(in)
	must(t, err)
	if res.TotalCents != 2733 {
		t.Fatalf("total com desconto = %d, quero 2733", res.TotalCents)
	}
	o, _ := st.Order(res.ID)
	if o.GrossCents != 3333 || o.DiscountCents != 100 || o.Items[0].NetCents+o.Items[1].NetCents != 2733 {
		t.Fatalf("pedido: %+v", o)
	}
	// cancelamento parcial é proporcional ao valor com desconto; cancelar tudo zera exatamente
	must(t, st.CancelItem(o.Items[0].ID, 1, "teste", true, uid))
	o, _ = st.Order(res.ID)
	if want := 2733 - o.Items[0].NetCents/3; o.NetCents != want {
		t.Fatalf("líquido após cancelar 1 = %d, quero %d", o.NetCents, want)
	}
	must(t, st.CancelOrder(res.ID, "teste", true, uid))
	o, _ = st.Order(res.ID)
	if o.NetCents != 0 {
		t.Fatalf("pedido cancelado com líquido %d", o.NetCents)
	}

	bad := order("d2", "PIX", "", a, 1)
	bad.Items[0].DiscountCents = 1001
	if _, err := st.CreateOrder(bad); !isUserErr(err) {
		t.Fatal("desconto maior que o item deveria falhar")
	}
	bad = order("d3", "PIX", "", a, 1)
	bad.DiscountCents = 1000
	if _, err := st.CreateOrder(bad); !isUserErr(err) {
		t.Fatal("desconto que zera o pedido deveria falhar")
	}
	if stock(t, st, a) != 10 {
		t.Fatal("estoque não voltou após cancelamento e pedidos recusados")
	}
}

func TestUsers(t *testing.T) {
	st, me := newStore(t)
	must(t, st.CreateUser("Maria", "abcd", RoleAdmin))
	if err := st.CreateUser(" Maria ", "outra", RoleSales); !isUserErr(err) {
		t.Fatal("nome repetido deveria falhar")
	}
	maria, ok := st.Login("Maria", "abcd")
	if !ok {
		t.Fatal("login da Maria falhou")
	}
	if err := st.SetUserActive(me, false, me); !isUserErr(err) {
		t.Fatal("desativar a si mesmo deveria falhar")
	}
	must(t, st.SetUserActive(maria, false, me))
	if _, ok := st.Login("Maria", "abcd"); ok || st.UserRole(maria) != "" {
		t.Fatal("inativo não pode entrar")
	}
	must(t, st.SetUserActive(maria, true, me))
	must(t, st.SetPassword(maria, "nova1"))
	if _, ok := st.Login("Maria", "nova1"); !ok {
		t.Fatal("senha nova não funcionou")
	}
	must(t, st.SetUserRole(maria, RoleSales, me))
	if err := st.SetUserRole(me, RoleSales, me); !isUserErr(err) {
		t.Fatal("mudar o próprio nível deveria falhar")
	}
	must(t, st.SetUserActive(maria, false, me))
	must(t, st.SetUser("Maria", "cli1")) // linha de comando reativa como ADMIN
	if st.UserRole(maria) != RoleAdmin {
		t.Fatal("SetUser deveria voltar a ADMIN")
	}
	if _, ok := st.Login("Maria", "cli1"); !ok {
		t.Fatal("SetUser deveria reativar")
	}
}

func TestOrdersReport(t *testing.T) {
	st, uid := newStore(t)
	a := product(t, st, "A", 1000, 50)

	in := order("r1", "PIX", "", a, 3) // 3000 - 500 = 2500 vendido
	in.DiscountCents = 500
	_, err := st.CreateOrder(in)
	must(t, err)
	_, err = st.CreateOrder(order("r2", "DEPOIS", "Ana", a, 2)) // 2000 pendente
	must(t, err)
	r3, err := st.CreateOrder(order("r3", "DEPOIS", "Bia", a, 1)) // 1000, depois paga
	must(t, err)
	must(t, st.SettleOrder(r3.ID, "PIX", uid))

	today := time.Now().Format("2006-01-02")
	days, all, err := st.OrdersReport(today, today, "", "")
	must(t, err)
	if len(days) != 1 || all.Orders != 3 || all.Gross != 6000 || all.Discount != 500 || all.Total != 5500 || all.Net != 5500 {
		t.Fatalf("vendas: %+v", all)
	}
	_, dep, err := st.OrdersReport(today, today, "DEPOIS", "")
	must(t, err)
	if dep.Orders != 2 || dep.Net != 3000 || dep.Paid != 1000 || dep.Pending != 2000 {
		t.Fatalf("depois: %+v", dep)
	}
	_, ana, err := st.OrdersReport(today, today, "DEPOIS", "an")
	must(t, err)
	if ana.Orders != 1 || ana.Pending != 2000 {
		t.Fatalf("filtro por nome: %+v", ana)
	}
}

func TestReportPDF(t *testing.T) {
	st, _ := newStore(t)
	a := product(t, st, "Pão de queijo", 500, 50)
	_, err := st.CreateOrder(order("p1", "DEPOIS", "José da Conceição", a, 2))
	must(t, err)
	today := time.Now().Format("2006-01-02")
	days, tot, err := st.OrdersReport(today, today, "", "")
	must(t, err)
	var b bytes.Buffer
	must(t, writeSalesPDF(&b, today, today, days, tot))
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF-")) || b.Len() < 1000 {
		t.Fatal("PDF de vendas inválido")
	}
	b.Reset()
	must(t, writeLaterPDF(&b, today, today, "", days, tot))
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF-")) {
		t.Fatal("PDF de pedidos Depois inválido")
	}
}
