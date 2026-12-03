package main

import "strings"

type Report struct {
	From, To string // datas YYYY-MM-DD (inclusive)

	// pedidos criados no período
	Orders         int64
	GrossCents     int64 // valor vendido (já com descontos)
	DiscountCents  int64 // descontos concedidos (itens + pedido)
	CancelledCents int64 // cancelamentos desses pedidos
	NetCents       int64
	PendingCents   int64 // parte líquida desses pedidos ainda em aberto

	// recebimentos registrados no período (pela data do pagamento)
	ReceivedByMethod map[string]int64
	ReceivedTotal    int64
	ReceivedLater    int64 // baixas de pedidos "DEPOIS"

	CreditCents  int64 // cancelamentos no período sobre pedidos já pagos (crédito a devolver)
	AllPending   int64 // total em aberto hoje, todas as datas

	ByProduct     []ProductSales
	Cancellations []Cancellation
	Stock         []Product
	Movements     []Movement
}

type ProductSales struct {
	Name           string
	Quantity       int64
	CancelledQty   int64
	GrossCents     int64
	NetCents       int64
}

// BuildReport: from/to no formato YYYY-MM-DD; to é inclusivo.
func (s *Store) BuildReport(from, to string) (Report, error) {
	r := Report{From: from, To: to, ReceivedByMethod: map[string]int64{"DINHEIRO": 0, "PIX": 0}}
	lo, hi := from, nextDay(to)

	err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(o.total_cents),0), COALESCE(SUM(n.net_cents),0),
			COALESCE(SUM(CASE WHEN o.status = 'PENDENTE' THEN n.net_cents END),0)
		FROM orders o JOIN order_net n ON n.order_id = o.id WHERE o.created_at >= ? AND o.created_at < ?`, lo, hi).
		Scan(&r.Orders, &r.GrossCents, &r.NetCents, &r.PendingCents)
	if err != nil {
		return r, err
	}
	r.CancelledCents = r.GrossCents - r.NetCents
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(i.unit_price_cents * i.quantity - i.net_cents),0)
		FROM order_items i JOIN orders o ON o.id = i.order_id WHERE o.created_at >= ? AND o.created_at < ?`, lo, hi).
		Scan(&r.DiscountCents); err != nil {
		return r, err
	}

	rows, err := s.db.Query(`SELECT p.method, o.payment_method = 'DEPOIS', SUM(p.amount_cents) FROM payments p JOIN orders o ON o.id = p.order_id
		WHERE p.paid_at >= ? AND p.paid_at < ? GROUP BY 1, 2`, lo, hi)
	if err != nil {
		return r, err
	}
	for rows.Next() {
		var m string
		var later bool
		var v int64
		if err := rows.Scan(&m, &later, &v); err != nil {
			rows.Close()
			return r, err
		}
		r.ReceivedByMethod[m] += v
		r.ReceivedTotal += v
		if later {
			r.ReceivedLater += v
		}
	}
	rows.Close()

	if err := s.db.QueryRow(`SELECT COALESCE(SUM(amount_cents),0) FROM item_cancellations WHERE order_status = 'PAGO' AND created_at >= ? AND created_at < ?`, lo, hi).
		Scan(&r.CreditCents); err != nil {
		return r, err
	}
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(n.net_cents),0) FROM orders o JOIN order_net n ON n.order_id = o.id WHERE o.status = 'PENDENTE'`).
		Scan(&r.AllPending); err != nil {
		return r, err
	}

	rows, err = s.db.Query(`SELECT i.product_name, SUM(i.quantity), SUM(i.cancelled_qty), SUM(i.quantity * i.unit_price_cents),
			SUM(i.net_cents - COALESCE((SELECT SUM(c.amount_cents) FROM item_cancellations c WHERE c.order_item_id = i.id),0))
		FROM order_items i JOIN orders o ON o.id = i.order_id WHERE o.created_at >= ? AND o.created_at < ?
		GROUP BY i.product_id ORDER BY 5 DESC`, lo, hi)
	if err != nil {
		return r, err
	}
	for rows.Next() {
		var p ProductSales
		if err := rows.Scan(&p.Name, &p.Quantity, &p.CancelledQty, &p.GrossCents, &p.NetCents); err != nil {
			rows.Close()
			return r, err
		}
		r.ByProduct = append(r.ByProduct, p)
	}
	rows.Close()

	if r.Cancellations, err = s.Cancellations(0, lo, hi); err != nil {
		return r, err
	}
	if r.Stock, err = s.Products(false); err != nil {
		return r, err
	}
	r.Movements, err = s.Movements(0, lo, hi, 500)
	return r, err
}

// ---------- relatórios pedido a pedido ----------

type SalesRow struct {
	ID         int64
	CreatedAt  string
	Method     string
	Status     string
	Customer   string
	Seller     string
	GrossCents int64 // preço de tabela
	TotalCents int64 // vendido = tabela - descontos
	NetCents   int64 // vendido - cancelamentos
	PaidCents  int64 // recebido (0 se pendente)
	PaidAt     string
}

func (r SalesRow) Discount() int64  { return r.GrossCents - r.TotalCents }
func (r SalesRow) Cancelled() int64 { return r.TotalCents - r.NetCents }
func (r SalesRow) Pending() int64 {
	if r.Status == "PENDENTE" {
		return r.NetCents
	}
	return 0
}

type SalesTotals struct {
	Orders, Gross, Discount, Total, Cancelled, Net, Paid, Pending int64
}

func (t *SalesTotals) add(r SalesRow) {
	t.Orders++
	t.Gross += r.GrossCents
	t.Discount += r.Discount()
	t.Total += r.TotalCents
	t.Cancelled += r.Cancelled()
	t.Net += r.NetCents
	t.Paid += r.PaidCents
	t.Pending += r.Pending()
}

type SalesDay struct {
	Date string // YYYY-MM-DD
	Rows []SalesRow
	SalesTotals
}

// OrdersReport lista os pedidos criados entre from e to (YYYY-MM-DD, inclusivo), agrupados por dia.
// method "" = todas as formas; name filtra a pessoa (pedidos "Depois").
func (s *Store) OrdersReport(from, to, method, name string) ([]SalesDay, SalesTotals, error) {
	var days []SalesDay
	var all SalesTotals
	rows, err := s.db.Query(`SELECT o.id, o.created_at, o.payment_method, o.status, o.customer_name,
			COALESCE((SELECT name FROM users WHERE id = o.user_id),''),
			(SELECT COALESCE(SUM(unit_price_cents * quantity),0) FROM order_items WHERE order_id = o.id),
			o.total_cents, n.net_cents, COALESCE(p.amount_cents,0), COALESCE(p.paid_at,'')
		FROM orders o JOIN order_net n ON n.order_id = o.id LEFT JOIN payments p ON p.order_id = o.id
		WHERE o.created_at >= ?1 AND o.created_at < ?2 AND (?3 = '' OR o.payment_method = ?3)
		  AND (?4 = '' OR o.customer_name LIKE '%' || ?4 || '%')
		ORDER BY o.created_at, o.id`, from, nextDay(to), method, strings.TrimSpace(name))
	if err != nil {
		return nil, all, err
	}
	defer rows.Close()
	for rows.Next() {
		var r SalesRow
		if err := rows.Scan(&r.ID, &r.CreatedAt, &r.Method, &r.Status, &r.Customer, &r.Seller,
			&r.GrossCents, &r.TotalCents, &r.NetCents, &r.PaidCents, &r.PaidAt); err != nil {
			return nil, all, err
		}
		day := r.CreatedAt[:10]
		if len(days) == 0 || days[len(days)-1].Date != day {
			days = append(days, SalesDay{Date: day})
		}
		d := &days[len(days)-1]
		d.Rows = append(d.Rows, r)
		d.add(r)
		all.add(r)
	}
	return days, all, rows.Err()
}
