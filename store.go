package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// UserError é um erro de regra de negócio, exibível ao operador.
type UserError string

func (e UserError) Error() string { return string(e) }

// StockError: estoque insuficiente na confirmação do pedido.
type StockError struct {
	ProductID int64
	Name      string
	Available int64
}

func (e StockError) Error() string {
	if e.Available <= 0 {
		return fmt.Sprintf("%s está sem estoque.", e.Name)
	}
	return fmt.Sprintf("Estoque insuficiente de %s: restam %d.", e.Name, e.Available)
}

type Store struct{ db *sql.DB }

func (s *Store) tx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// ---------- categorias ----------

type Category struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Icon   string `json:"icon"`
	Sort   int    `json:"-"`
	Active bool   `json:"-"`
}

func (s *Store) Categories(activeOnly bool) ([]Category, error) {
	q := `SELECT id, name, icon, sort, active FROM categories`
	if activeOnly {
		q += ` WHERE active = 1`
	}
	rows, err := s.db.Query(q + ` ORDER BY sort, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Icon, &c.Sort, &c.Active); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) SaveCategory(c Category) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return UserError("Informe o nome da categoria.")
	}
	var err error
	if c.ID == 0 {
		_, err = s.db.Exec(`INSERT INTO categories(name, icon, sort, active) VALUES(?,?,?,?)`, c.Name, c.Icon, c.Sort, c.Active)
	} else {
		_, err = s.db.Exec(`UPDATE categories SET name=?, icon=?, sort=?, active=? WHERE id=?`, c.Name, c.Icon, c.Sort, c.Active, c.ID)
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return UserError("Já existe uma categoria com esse nome.")
	}
	return err
}

// ---------- produtos ----------

type Product struct {
	ID           int64  `json:"id"`
	CategoryID   int64  `json:"category_id"`
	CategoryName string `json:"-"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Image        string `json:"image"`
	PriceCents   int64  `json:"price_cents"`
	Stock        int64  `json:"stock"`
	Active       bool   `json:"-"`
	UpdatedAt    string `json:"-"`
}

const productCols = `p.id, p.category_id, c.name, p.name, p.description, p.image, p.price_cents, p.stock, p.active, p.updated_at
	FROM products p JOIN categories c ON c.id = p.category_id`

func scanProduct(sc interface{ Scan(...any) error }) (Product, error) {
	var p Product
	err := sc.Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.Description, &p.Image, &p.PriceCents, &p.Stock, &p.Active, &p.UpdatedAt)
	return p, err
}

// Products lista produtos; activeOnly também exige categoria ativa (catálogo de vendas).
func (s *Store) Products(activeOnly bool) ([]Product, error) {
	q := `SELECT ` + productCols
	if activeOnly {
		q += ` WHERE p.active = 1 AND c.active = 1`
	}
	rows, err := s.db.Query(q + ` ORDER BY c.sort, c.name, p.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Product(id int64) (Product, error) {
	return scanProduct(s.db.QueryRow(`SELECT `+productCols+` WHERE p.id = ?`, id))
}

// SaveProduct cria ou atualiza. O estoque só é definido na criação; depois, apenas via AdjustStock.
func (s *Store) SaveProduct(p Product, userID int64) (int64, error) {
	p.Name = strings.TrimSpace(p.Name)
	switch {
	case p.Name == "":
		return 0, UserError("Informe o nome do produto.")
	case p.PriceCents < 0:
		return 0, UserError("Preço inválido.")
	case p.Stock < 0:
		return 0, UserError("Estoque inválido.")
	case p.CategoryID == 0:
		return 0, UserError("Selecione a categoria.")
	}
	t := now()
	err := s.tx(func(tx *sql.Tx) error {
		if p.ID != 0 {
			_, err := tx.Exec(`UPDATE products SET category_id=?, name=?, description=?, image=?, price_cents=?, active=?, updated_at=? WHERE id=?`,
				p.CategoryID, p.Name, p.Description, p.Image, p.PriceCents, p.Active, t, p.ID)
			return err
		}
		res, err := tx.Exec(`INSERT INTO products(category_id, name, description, image, price_cents, stock, active, created_at, updated_at) VALUES(?,?,?,?,?,?,?,?,?)`,
			p.CategoryID, p.Name, p.Description, p.Image, p.PriceCents, p.Stock, p.Active, t, t)
		if err != nil {
			return err
		}
		p.ID, _ = res.LastInsertId()
		if p.Stock > 0 {
			_, err = tx.Exec(`INSERT INTO stock_movements(product_id, quantity, type, origin, user_id, note, created_at) VALUES(?,?,'ENTRADA','CADASTRO',?,'Estoque inicial',?)`,
				p.ID, p.Stock, nullID(userID), t)
		}
		return err
	})
	return p.ID, err
}

// AdjustStock aplica uma entrada (delta > 0) ou ajuste manual (delta com sinal) com motivo.
func (s *Store) AdjustStock(productID, delta int64, typ, note string, userID int64) error {
	note = strings.TrimSpace(note)
	switch {
	case delta == 0:
		return UserError("Informe a quantidade.")
	case typ != "ENTRADA" && typ != "AJUSTE":
		return UserError("Tipo de movimentação inválido.")
	case typ == "ENTRADA" && delta < 0:
		return UserError("Entrada deve ser positiva; use ajuste para reduzir.")
	case typ == "AJUSTE" && note == "":
		return UserError("Informe o motivo do ajuste.")
	}
	return s.tx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE products SET stock = stock + ?, updated_at = ? WHERE id = ? AND stock + ? >= 0`, delta, now(), productID, delta)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return UserError("O ajuste deixaria o estoque negativo.")
		}
		_, err = tx.Exec(`INSERT INTO stock_movements(product_id, quantity, type, origin, user_id, note, created_at) VALUES(?,?,?,'AJUSTE',?,?,?)`,
			productID, delta, typ, userID, note, now())
		return err
	})
}

type Movement struct {
	ID          int64
	ProductID   int64
	ProductName string
	Quantity    int64
	Type        string
	Origin      string
	OrderID     sql.NullInt64
	UserName    string
	Note        string
	CreatedAt   string
}

// Movements: productID 0 = todos; from/to vazios = sem limite.
func (s *Store) Movements(productID int64, from, to string, limit int) ([]Movement, error) {
	q := `SELECT m.id, m.product_id, p.name, m.quantity, m.type, m.origin, m.order_id, COALESCE(u.name,''), m.note, m.created_at
		FROM stock_movements m JOIN products p ON p.id = m.product_id LEFT JOIN users u ON u.id = m.user_id
		WHERE (?1 = 0 OR m.product_id = ?1) AND (?2 = '' OR m.created_at >= ?2) AND (?3 = '' OR m.created_at < ?3)
		ORDER BY m.id DESC LIMIT ?4`
	rows, err := s.db.Query(q, productID, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Movement
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.ProductName, &m.Quantity, &m.Type, &m.Origin, &m.OrderID, &m.UserName, &m.Note, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ---------- pedidos ----------

type OrderInput struct {
	ClientRef     string           `json:"client_ref"`
	PaymentMethod string           `json:"payment_method"`
	CustomerName  string           `json:"customer_name"`
	DiscountCents int64            `json:"discount_cents"` // desconto no total do pedido
	UserID        int64            `json:"-"`              // vendedor, vem da sessão (nunca do cliente)
	Items         []OrderItemInput `json:"items"`
}

type OrderItemInput struct {
	ProductID     int64 `json:"product_id"`
	Quantity      int64 `json:"quantity"`
	DiscountCents int64 `json:"discount_cents"` // desconto na linha (não por unidade)
}

type OrderResult struct {
	ID            int64  `json:"id"`
	PaymentMethod string `json:"payment_method"`
	Status        string `json:"status"`
	CustomerName  string `json:"customer_name"`
	TotalCents    int64  `json:"total_cents"`
}

// CreateOrder grava pedido, itens, pagamento e baixa de estoque numa única transação.
// Preço vem sempre do banco. client_ref torna a criação idempotente.
func (s *Store) CreateOrder(in OrderInput) (OrderResult, error) {
	in.CustomerName = strings.Join(strings.Fields(in.CustomerName), " ")
	in.ClientRef = strings.TrimSpace(in.ClientRef)
	switch {
	case in.ClientRef == "" || len(in.ClientRef) > 64:
		return OrderResult{}, UserError("Identificador do pedido inválido.")
	case len(in.Items) == 0:
		return OrderResult{}, UserError("O pedido está vazio.")
	case in.PaymentMethod != "DINHEIRO" && in.PaymentMethod != "PIX" && in.PaymentMethod != "DEPOIS":
		return OrderResult{}, UserError("Selecione a forma de pagamento.")
	case in.PaymentMethod == "DEPOIS" && in.CustomerName == "":
		return OrderResult{}, UserError("Informe o nome da pessoa para pagamento posterior.")
	case len(in.CustomerName) > 100:
		return OrderResult{}, UserError("Nome muito longo.")
	}
	if in.DiscountCents < 0 {
		return OrderResult{}, UserError("Desconto inválido.")
	}
	// agrupa itens repetidos
	qty, disc := map[int64]int64{}, map[int64]int64{}
	var ids []int64
	for _, it := range in.Items {
		if it.Quantity <= 0 || it.Quantity > 1000 {
			return OrderResult{}, UserError("Quantidade inválida.")
		}
		if it.DiscountCents < 0 {
			return OrderResult{}, UserError("Desconto inválido.")
		}
		if qty[it.ProductID] == 0 {
			ids = append(ids, it.ProductID)
		}
		qty[it.ProductID] += it.Quantity
		disc[it.ProductID] += it.DiscountCents
	}

	res := OrderResult{PaymentMethod: in.PaymentMethod, Status: "PAGO", CustomerName: in.CustomerName}
	if in.PaymentMethod == "DEPOIS" {
		res.Status = "PENDENTE"
	}
	err := s.tx(func(tx *sql.Tx) error {
		// repetição do mesmo envio: devolve o pedido já gravado
		err := tx.QueryRow(`SELECT id, payment_method, status, customer_name, total_cents FROM orders WHERE client_ref = ?`, in.ClientRef).
			Scan(&res.ID, &res.PaymentMethod, &res.Status, &res.CustomerName, &res.TotalCents)
		if err == nil {
			return nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		t := now()
		r, err := tx.Exec(`INSERT INTO orders(client_ref, created_at, payment_method, status, customer_name, total_cents, discount_cents, user_id) VALUES(?,?,?,?,?,0,?,?)`,
			in.ClientRef, t, in.PaymentMethod, res.Status, in.CustomerName, in.DiscountCents, nullID(in.UserID))
		if err != nil {
			return err
		}
		res.ID, _ = r.LastInsertId()
		type line struct {
			pid, q, price, disc, net int64
			name                     string
		}
		lines := make([]line, 0, len(ids))
		var sum int64 // soma das linhas após o desconto do item
		for _, pid := range ids {
			l := line{pid: pid, q: qty[pid], disc: disc[pid]}
			var stock int64
			var active bool
			err := tx.QueryRow(`SELECT p.name, p.price_cents, p.stock, p.active AND c.active FROM products p JOIN categories c ON c.id = p.category_id WHERE p.id = ?`, pid).
				Scan(&l.name, &l.price, &stock, &active)
			if errors.Is(err, sql.ErrNoRows) {
				return UserError("Produto não encontrado.")
			} else if err != nil {
				return err
			}
			if !active {
				return StockError{pid, l.name, 0}
			}
			if stock < l.q {
				return StockError{pid, l.name, stock}
			}
			if l.disc > l.price*l.q {
				return UserError(fmt.Sprintf("Desconto de %s maior que o valor do item.", l.name))
			}
			l.net = l.price*l.q - l.disc
			sum += l.net
			lines = append(lines, l)
		}
		if in.DiscountCents >= sum {
			// ponytail: pedido de valor zero ficaria igual a um cancelado nas telas do admin
			return UserError("O desconto não pode zerar o pedido.")
		}
		// rateia o desconto do pedido pelas linhas, proporcional ao valor; sobra de centavos vai 1 a 1
		left := in.DiscountCents
		for i := range lines {
			share := in.DiscountCents * lines[i].net / sum
			lines[i].net -= share
			left -= share
		}
		for i := 0; left > 0; i++ {
			if lines[i].net > 0 {
				lines[i].net--
				left--
			}
		}
		for _, l := range lines {
			if _, err := tx.Exec(`UPDATE products SET stock = stock - ? WHERE id = ?`, l.q, l.pid); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO order_items(order_id, product_id, product_name, unit_price_cents, quantity, discount_cents, net_cents) VALUES(?,?,?,?,?,?,?)`,
				res.ID, l.pid, l.name, l.price, l.q, l.disc, l.net); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO stock_movements(product_id, quantity, type, origin, order_id, created_at) VALUES(?,?,'VENDA','PEDIDO',?,?)`,
				l.pid, -l.q, res.ID, t); err != nil {
				return err
			}
			res.TotalCents += l.net
		}
		if _, err := tx.Exec(`UPDATE orders SET total_cents = ? WHERE id = ?`, res.TotalCents, res.ID); err != nil {
			return err
		}
		if res.Status == "PAGO" {
			_, err = tx.Exec(`INSERT INTO payments(order_id, method, amount_cents, paid_at) VALUES(?,?,?,?)`, res.ID, in.PaymentMethod, res.TotalCents, t)
		}
		return err
	})
	return res, err
}

// SettleOrder dá baixa integral em um pedido pendente. Não movimenta estoque.
func (s *Store) SettleOrder(orderID int64, method string, userID int64) error {
	if method != "DINHEIRO" && method != "PIX" {
		return UserError("Selecione a forma de pagamento recebida.")
	}
	return s.tx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE orders SET status = 'PAGO' WHERE id = ? AND status = 'PENDENTE'
			AND (SELECT net_cents FROM order_net WHERE order_id = orders.id) > 0`, orderID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return UserError("Este pedido não está pendente (ou foi totalmente cancelado).")
		}
		_, err = tx.Exec(`INSERT INTO payments(order_id, method, amount_cents, paid_at, user_id)
			SELECT order_id, ?, net_cents, ?, ? FROM order_net WHERE order_id = ?`, method, now(), userID, orderID)
		return err
	})
}

// CancelItem cancela parte ou toda a quantidade de um item já finalizado.
func (s *Store) CancelItem(itemID, qty int64, reason string, returnToStock bool, userID int64) error {
	reason = strings.TrimSpace(reason)
	if qty <= 0 {
		return UserError("Informe a quantidade a cancelar.")
	}
	if reason == "" {
		return UserError("Informe o motivo do cancelamento.")
	}
	return s.tx(func(tx *sql.Tx) error { return cancelItemTx(tx, itemID, qty, reason, returnToStock, userID) })
}

// CancelOrder cancela todo o saldo restante de todos os itens do pedido, numa única transação.
func (s *Store) CancelOrder(orderID int64, reason string, returnToStock bool, userID int64) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return UserError("Informe o motivo do cancelamento.")
	}
	return s.tx(func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT id, quantity - cancelled_qty FROM order_items WHERE order_id = ? AND cancelled_qty < quantity`, orderID)
		if err != nil {
			return err
		}
		type rem struct{ id, qty int64 }
		var items []rem
		for rows.Next() {
			var r rem
			if err := rows.Scan(&r.id, &r.qty); err != nil {
				rows.Close()
				return err
			}
			items = append(items, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(items) == 0 {
			return UserError("Este pedido já está totalmente cancelado.")
		}
		for _, r := range items {
			if err := cancelItemTx(tx, r.id, r.qty, reason, returnToStock, userID); err != nil {
				return err
			}
		}
		return nil
	})
}

func cancelItemTx(tx *sql.Tx, itemID, qty int64, reason string, returnToStock bool, userID int64) error {
	// a condição no UPDATE impede cancelar a mesma quantidade duas vezes, mesmo em concorrência
	res, err := tx.Exec(`UPDATE order_items SET cancelled_qty = cancelled_qty + ?1 WHERE id = ?2 AND cancelled_qty + ?1 <= quantity`, qty, itemID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return UserError("Quantidade maior que a disponível para cancelamento.")
	}
	var orderID, productID, price, quantity, net, after int64
	var status string
	if err := tx.QueryRow(`SELECT i.order_id, i.product_id, i.unit_price_cents, i.quantity, i.net_cents, i.cancelled_qty, o.status FROM order_items i JOIN orders o ON o.id = i.order_id WHERE i.id = ?`, itemID).
		Scan(&orderID, &productID, &price, &quantity, &net, &after, &status); err != nil {
		return err
	}
	// valor proporcional ao líquido da linha (já com descontos), acumulado: cancelar tudo devolve exatamente net_cents
	amount := net*after/quantity - net*(after-qty)/quantity
	t := now()
	r, err := tx.Exec(`INSERT INTO item_cancellations(order_item_id, quantity, unit_price_cents, amount_cents, reason, return_to_stock, order_status, user_id, created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		itemID, qty, price, amount, reason, returnToStock, status, userID, t)
	if err != nil {
		return err
	}
	if !returnToStock {
		return nil
	}
	cid, _ := r.LastInsertId()
	if _, err := tx.Exec(`UPDATE products SET stock = stock + ?, updated_at = ? WHERE id = ?`, qty, t, productID); err != nil {
		return err
	}
	// cancellation_id é UNIQUE: a devolução nunca é registrada duas vezes
	_, err = tx.Exec(`INSERT INTO stock_movements(product_id, quantity, type, origin, order_id, cancellation_id, user_id, note, created_at) VALUES(?,?,'DEVOLUCAO','CANCELAMENTO',?,?,?,?,?)`,
		productID, qty, orderID, cid, userID, reason, t)
	return err
}

type Order struct {
	ID            int64
	CreatedAt     string
	PaymentMethod string
	Status        string
	CustomerName  string
	TotalCents    int64 // cobrado, já com descontos
	GrossCents    int64 // soma dos preços de tabela
	DiscountCents int64 // desconto no total do pedido
	NetCents      int64
	SellerName    string
	Items         []OrderItem
	Cancellations []Cancellation
	Payment       *Payment
}

type OrderItem struct {
	ID             int64
	ProductID      int64
	ProductName    string
	UnitPriceCents int64
	Quantity       int64
	CancelledQty   int64
	DiscountCents  int64 // desconto da linha
	NetCents       int64 // valor final da linha (descontos do item e do pedido)
	ValidCents     int64 // NetCents menos cancelamentos
}

func (i OrderItem) Remaining() int64 { return i.Quantity - i.CancelledQty }

type Cancellation struct {
	ID            int64
	OrderID       int64
	ProductName   string
	Quantity      int64
	AmountCents   int64
	Reason        string
	ReturnToStock bool
	OrderStatus   string
	UserName      string
	CreatedAt     string
}

type Payment struct {
	Method      string
	AmountCents int64
	PaidAt      string
	UserName    string
}

type OrderFilter struct {
	From, To, Status, Name string
	Limit                  int
}

func (s *Store) Orders(f OrderFilter) ([]Order, error) {
	rows, err := s.db.Query(`SELECT o.id, o.created_at, o.payment_method, o.status, o.customer_name, o.total_cents, n.net_cents
		FROM orders o JOIN order_net n ON n.order_id = o.id
		WHERE (?1 = '' OR o.created_at >= ?1) AND (?2 = '' OR o.created_at < ?2) AND (?3 = '' OR o.status = ?3)
		  AND (?4 = '' OR o.customer_name LIKE '%' || ?4 || '%')
		ORDER BY o.id DESC LIMIT ?5`, f.From, f.To, f.Status, f.Name, f.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.CreatedAt, &o.PaymentMethod, &o.Status, &o.CustomerName, &o.TotalCents, &o.NetCents); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) Order(id int64) (Order, error) {
	var o Order
	err := s.db.QueryRow(`SELECT o.id, o.created_at, o.payment_method, o.status, o.customer_name, o.total_cents, n.net_cents, o.discount_cents,
			(SELECT COALESCE(SUM(unit_price_cents * quantity),0) FROM order_items WHERE order_id = o.id),
			COALESCE((SELECT name FROM users WHERE id = o.user_id),'')
		FROM orders o JOIN order_net n ON n.order_id = o.id WHERE o.id = ?`, id).
		Scan(&o.ID, &o.CreatedAt, &o.PaymentMethod, &o.Status, &o.CustomerName, &o.TotalCents, &o.NetCents, &o.DiscountCents, &o.GrossCents, &o.SellerName)
	if err != nil {
		return o, err
	}
	rows, err := s.db.Query(`SELECT i.id, i.product_id, i.product_name, i.unit_price_cents, i.quantity, i.cancelled_qty, i.discount_cents, i.net_cents,
			i.net_cents - COALESCE((SELECT SUM(amount_cents) FROM item_cancellations WHERE order_item_id = i.id),0)
		FROM order_items i WHERE i.order_id = ? ORDER BY i.id`, id)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	for rows.Next() {
		var i OrderItem
		if err := rows.Scan(&i.ID, &i.ProductID, &i.ProductName, &i.UnitPriceCents, &i.Quantity, &i.CancelledQty, &i.DiscountCents, &i.NetCents, &i.ValidCents); err != nil {
			return o, err
		}
		o.Items = append(o.Items, i)
	}
	if o.Cancellations, err = s.Cancellations(id, "", ""); err != nil {
		return o, err
	}
	var p Payment
	err = s.db.QueryRow(`SELECT p.method, p.amount_cents, p.paid_at, COALESCE(u.name,'') FROM payments p LEFT JOIN users u ON u.id = p.user_id WHERE p.order_id = ?`, id).
		Scan(&p.Method, &p.AmountCents, &p.PaidAt, &p.UserName)
	if err == nil {
		o.Payment = &p
	} else if !errors.Is(err, sql.ErrNoRows) {
		return o, err
	}
	return o, nil
}

// Cancellations: orderID 0 = todos; from/to filtram pela data do cancelamento.
func (s *Store) Cancellations(orderID int64, from, to string) ([]Cancellation, error) {
	rows, err := s.db.Query(`SELECT c.id, i.order_id, i.product_name, c.quantity, c.amount_cents, c.reason, c.return_to_stock, c.order_status, u.name, c.created_at
		FROM item_cancellations c JOIN order_items i ON i.id = c.order_item_id JOIN users u ON u.id = c.user_id
		WHERE (?1 = 0 OR i.order_id = ?1) AND (?2 = '' OR c.created_at >= ?2) AND (?3 = '' OR c.created_at < ?3)
		ORDER BY c.id`, orderID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Cancellation
	for rows.Next() {
		var c Cancellation
		if err := rows.Scan(&c.ID, &c.OrderID, &c.ProductName, &c.Quantity, &c.AmountCents, &c.Reason, &c.ReturnToStock, &c.OrderStatus, &c.UserName, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type PendingPerson struct {
	Name        string
	Orders      int64
	AmountCents int64
	Oldest      string
}

func (s *Store) PendingByPerson(search string) ([]PendingPerson, error) {
	rows, err := s.db.Query(`SELECT o.customer_name, COUNT(*), SUM(n.net_cents), MIN(o.created_at)
		FROM orders o JOIN order_net n ON n.order_id = o.id
		WHERE o.status = 'PENDENTE' AND n.net_cents > 0 AND (?1 = '' OR o.customer_name LIKE '%' || ?1 || '%')
		GROUP BY o.customer_name COLLATE NOCASE ORDER BY o.customer_name COLLATE NOCASE`, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PendingPerson
	for rows.Next() {
		var p PendingPerson
		if err := rows.Scan(&p.Name, &p.Orders, &p.AmountCents, &p.Oldest); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ---------- usuários ----------

func hashPassword(pw string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, _ := pbkdf2.Key(sha256.New, pw, salt, 100_000, 32)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(key)
}

func checkPassword(hash, pw string) bool {
	saltHex, keyHex, ok := strings.Cut(hash, ":")
	salt, err1 := hex.DecodeString(saltHex)
	want, err2 := hex.DecodeString(keyHex)
	if !ok || err1 != nil || err2 != nil {
		return false
	}
	got, _ := pbkdf2.Key(sha256.New, pw, salt, 100_000, 32)
	return subtle.ConstantTimeCompare(got, want) == 1
}

// SetUser cria o usuário ou troca a senha se já existir.
// SetUser cria ou troca a senha pela linha de comando; também reativa como ADMIN (recuperação de acesso).
func (s *Store) SetUser(name, pw string) error {
	name = strings.TrimSpace(name)
	if err := validUser(name, pw); err != nil {
		return err
	}
	_, err := s.db.Exec(`INSERT INTO users(name, pass_hash, created_at) VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET pass_hash = excluded.pass_hash, active = 1, role = 'ADMIN'`,
		name, hashPassword(pw), now())
	return err
}

func validUser(name, pw string) error {
	switch {
	case name == "" || len(pw) < 4:
		return UserError("Nome obrigatório e senha com no mínimo 4 caracteres.")
	case len(name) > 60:
		return UserError("Nome muito longo.")
	}
	return nil
}

const (
	RoleAdmin = "ADMIN"  // admin e vendas
	RoleSales = "VENDAS" // só vendas
)

type User struct {
	ID        int64
	Name      string
	Role      string
	Active    bool
	CreatedAt string
}

func (s *Store) Users() ([]User, error) {
	rows, err := s.db.Query(`SELECT id, name, role, active, created_at FROM users ORDER BY active DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Role, &u.Active, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CreateUser cria um novo administrador pela tela; não sobrescreve um nome existente.
func (s *Store) CreateUser(name, pw, role string) error {
	name = strings.TrimSpace(name)
	if err := validUser(name, pw); err != nil {
		return err
	}
	if role != RoleAdmin && role != RoleSales {
		return UserError("Selecione o nível de acesso.")
	}
	res, err := s.db.Exec(`INSERT INTO users(name, pass_hash, created_at, role) VALUES(?,?,?,?) ON CONFLICT(name) DO NOTHING`, name, hashPassword(pw), now(), role)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return UserError("Já existe um usuário com esse nome.")
	}
	return nil
}

func (s *Store) SetPassword(id int64, pw string) error {
	if len(pw) < 4 {
		return UserError("A senha precisa ter no mínimo 4 caracteres.")
	}
	res, err := s.db.Exec(`UPDATE users SET pass_hash = ? WHERE id = ?`, hashPassword(pw), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return UserError("Usuário não encontrado.")
	}
	return nil
}

// SetUserActive ativa/desativa. Ninguém desativa a si mesmo, então sempre sobra ao menos um ativo.
func (s *Store) SetUserActive(id int64, active bool, byUserID int64) error {
	if !active && id == byUserID {
		return UserError("Você não pode desativar o seu próprio acesso.")
	}
	res, err := s.db.Exec(`UPDATE users SET active = ? WHERE id = ?`, active, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return UserError("Usuário não encontrado.")
	}
	return nil
}

// SetUserRole muda o nível. Ninguém muda o próprio, então sempre sobra o administrador que está mexendo.
func (s *Store) SetUserRole(id int64, role string, byUserID int64) error {
	if role != RoleAdmin && role != RoleSales {
		return UserError("Selecione o nível de acesso.")
	}
	if id == byUserID {
		return UserError("Você não pode mudar o seu próprio nível de acesso.")
	}
	res, err := s.db.Exec(`UPDATE users SET role = ? WHERE id = ?`, role, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return UserError("Usuário não encontrado.")
	}
	return nil
}

// ---------- sessões persistentes (vendas) ----------

const salesSessionTTL = 90 * 24 * time.Hour // renovada com o uso: só expira após 90 dias parado

func tokenHash(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

func (s *Store) SaveSession(tok string, userID int64) error {
	t := now()
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE expires < ?`, t); err != nil {
		return err
	}
	_, err := s.db.Exec(`INSERT INTO sessions(token_hash, user_id, expires) VALUES(?,?,?)`,
		tokenHash(tok), userID, time.Now().Add(salesSessionTTL).Format(timeFmt))
	return err
}

// SessionUser devolve o usuário ativo dono do token, ou ok=false. Renova a validade no máximo 1x por dia.
func (s *Store) SessionUser(tok string) (id int64, name, role string, ok bool) {
	h, t := tokenHash(tok), now()
	err := s.db.QueryRow(`SELECT u.id, u.name, u.role FROM sessions x JOIN users u ON u.id = x.user_id
		WHERE x.token_hash = ? AND x.expires > ? AND u.active`, h, t).Scan(&id, &name, &role)
	if err != nil {
		return 0, "", "", false
	}
	s.db.Exec(`UPDATE sessions SET expires = ?1 WHERE token_hash = ?2 AND expires < ?3`,
		time.Now().Add(salesSessionTTL).Format(timeFmt), h, time.Now().Add(salesSessionTTL-24*time.Hour).Format(timeFmt))
	return id, name, role, true
}

func (s *Store) DeleteSession(tok string) {
	s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash(tok))
}

// UserRole devolve o nível de um usuário ativo, ou "" se inativo/inexistente. Conferido a cada requisição.
func (s *Store) UserRole(id int64) string {
	var role string
	s.db.QueryRow(`SELECT role FROM users WHERE id = ? AND active`, id).Scan(&role)
	return role
}

// CreateFirstUser só funciona enquanto não houver nenhum usuário (primeiro acesso).
func (s *Store) CreateFirstUser(name, pw string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(pw) < 4 {
		return 0, UserError("Nome obrigatório e senha com no mínimo 4 caracteres.")
	}
	res, err := s.db.Exec(`INSERT INTO users(name, pass_hash, created_at) SELECT ?,?,? WHERE NOT EXISTS (SELECT 1 FROM users)`, name, hashPassword(pw), now())
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, UserError("O administrador já foi criado; faça login.")
	}
	return res.LastInsertId()
}

func (s *Store) HasUsers() bool {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n > 0
}

func (s *Store) Login(name, pw string) (int64, bool) {
	var id int64
	var hash string
	if err := s.db.QueryRow(`SELECT id, pass_hash FROM users WHERE name = ? AND active`, strings.TrimSpace(name)).Scan(&id, &hash); err != nil {
		checkPassword("00:00", pw) // tempo semelhante para usuário inexistente
		return 0, false
	}
	return id, checkPassword(hash, pw)
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}
