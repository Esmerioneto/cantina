package main

import (
	"fmt"
	"io"
	"time"

	"github.com/go-pdf/fpdf"
)

// Relatórios em PDF (A4 deitado) para compartilhar por WhatsApp/e-mail.
// Fonte Helvetica padrão (cp1252): cobre os acentos do português; emojis não entram.

type pdfCol struct {
	title string
	w     float64
	align string // "L" ou "R"
}

type pdfDoc struct {
	*fpdf.Fpdf
	tr   func(string) string
	cols []pdfCol
}

func newPDF(title, subtitle string) *pdfDoc {
	f := fpdf.New("L", "mm", "A4", "")
	d := &pdfDoc{Fpdf: f, tr: f.UnicodeTranslatorFromDescriptor("")}
	f.SetMargins(10, 10, 10)
	f.SetAutoPageBreak(false, 0)
	f.AliasNbPages("")
	f.SetTitle(title, true)
	gen := time.Now().Format("02/01/2006 15:04")
	f.SetFooterFunc(func() {
		f.SetY(-10)
		f.SetFont("Helvetica", "", 8)
		f.SetTextColor(110, 110, 110)
		f.CellFormat(0, 5, d.tr("Cantina da Igreja · gerado em "+gen), "", 0, "L", false, 0, "")
		f.CellFormat(0, 5, d.tr(fmt.Sprintf("Página %d/{nb}", f.PageNo())), "", 0, "R", false, 0, "")
	})
	f.AddPage()
	f.SetFont("Helvetica", "B", 15)
	f.CellFormat(0, 8, d.tr("Cantina da Igreja · "+title), "", 1, "L", false, 0, "")
	f.SetFont("Helvetica", "", 10)
	f.CellFormat(0, 6, d.tr(subtitle), "", 1, "L", false, 0, "")
	f.Ln(2)
	return d
}

// kpis escreve uma faixa de totais: pares rótulo/valor.
func (d *pdfDoc) kpis(kv ...string) {
	w := 277.0 / float64(len(kv)/2)
	d.SetFillColor(240, 240, 240)
	d.SetFont("Helvetica", "", 8)
	y := d.GetY()
	for i := 0; i < len(kv); i += 2 {
		d.SetXY(10+w*float64(i/2), y)
		d.CellFormat(w-2, 5, d.tr(kv[i]), "", 2, "L", true, 0, "")
	}
	d.SetFont("Helvetica", "B", 12)
	for i := 1; i < len(kv); i += 2 {
		d.SetXY(10+w*float64(i/2), y+5)
		d.CellFormat(w-2, 7, d.tr(kv[i]), "", 0, "L", true, 0, "")
	}
	d.SetXY(10, y+15)
}

func (d *pdfDoc) need(h float64) {
	if d.GetY()+h > 195 { // A4 deitado: 210mm - rodapé
		d.AddPage()
	}
}

func (d *pdfDoc) dayTitle(s string) {
	d.need(20)
	d.Ln(2)
	d.SetFont("Helvetica", "B", 11)
	d.CellFormat(0, 7, d.tr(s), "", 1, "L", false, 0, "")
	d.header()
}

func (d *pdfDoc) header() {
	d.SetFont("Helvetica", "B", 8)
	d.SetFillColor(225, 225, 225)
	for _, c := range d.cols {
		d.CellFormat(c.w, 6, d.tr(c.title), "B", 0, c.align, true, 0, "")
	}
	d.Ln(-1)
}

func (d *pdfDoc) row(bold bool, cells ...string) {
	if d.GetY()+6 > 195 {
		d.AddPage()
		d.header()
	}
	style := ""
	if bold {
		style = "B"
		d.SetFillColor(240, 240, 240)
	}
	d.SetFont("Helvetica", style, 8)
	for i, c := range d.cols {
		d.CellFormat(c.w, 6, d.fit(cells[i], c.w-2), "B", 0, c.align, bold, 0, "")
	}
	d.Ln(-1)
}

// fit corta o texto para caber na coluna.
func (d *pdfDoc) fit(s string, w float64) string {
	t := d.tr(s) // cp1252: 1 byte por caractere, dá para cortar por byte
	if d.GetStringWidth(t) <= w {
		return t
	}
	for len(t) > 1 && d.GetStringWidth(t+".") > w {
		t = t[:len(t)-1]
	}
	return t + "."
}

func neg(c int64) string {
	if c == 0 {
		return "-"
	}
	return "-" + brl(c)
}

func dash(c int64) string {
	if c == 0 {
		return "-"
	}
	return brl(c)
}

func statusLabel(r SalesRow) string {
	if r.NetCents == 0 {
		return "CANCELADO"
	}
	return r.Status
}

func dayLabel(s string) string {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}
	return [...]string{"domingo", "segunda", "terça", "quarta", "quinta", "sexta", "sábado"}[t.Weekday()] + ", " + t.Format("02/01/2006")
}

func periodLabel(from, to string) string {
	f := func(s string) string {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t.Format("02/01/2006")
		}
		return s
	}
	if from == to {
		return "Dia " + f(from)
	}
	return "Período de " + f(from) + " a " + f(to)
}

func writeSalesPDF(w io.Writer, from, to string, days []SalesDay, t SalesTotals) error {
	d := newPDF("Vendas por pedido", periodLabel(from, to))
	d.kpis("Pedidos", fmt.Sprint(t.Orders), "Preço de tabela", brl(t.Gross), "Descontos", "-"+brl(t.Discount),
		"Total vendido", brl(t.Total), "Cancelamentos", "-"+brl(t.Cancelled), "Líquido", brl(t.Net))
	d.cols = []pdfCol{{"Pedido", 16, "L"}, {"Hora", 13, "L"}, {"Pagamento", 24, "L"}, {"Situação", 24, "L"},
		{"Pessoa", 50, "L"}, {"Vendedor", 40, "L"}, {"Tabela", 22, "R"}, {"Desconto", 22, "R"},
		{"Vendido", 22, "R"}, {"Cancelado", 22, "R"}, {"Líquido", 22, "R"}}
	for _, day := range days {
		d.dayTitle(dayLabel(day.Date))
		for _, r := range day.Rows {
			d.row(false, fmt.Sprint("#", r.ID), r.CreatedAt[11:16], r.Method, statusLabel(r), r.Customer, r.Seller,
				brl(r.GrossCents), neg(r.Discount()), brl(r.TotalCents), neg(r.Cancelled()), brl(r.NetCents))
		}
		d.row(true, "", "", "", "", fmt.Sprint("Total do dia · ", day.Orders, " pedido(s)"), "",
			brl(day.Gross), neg(day.Discount), brl(day.Total), neg(day.Cancelled), brl(day.Net))
	}
	if len(days) == 0 {
		d.SetFont("Helvetica", "", 10)
		d.CellFormat(0, 8, d.tr("Nenhum pedido no período."), "", 1, "L", false, 0, "")
	} else if len(days) > 1 {
		d.need(10)
		d.Ln(2)
		d.row(true, "", "", "", "", fmt.Sprint("Total do período · ", t.Orders, " pedido(s)"), "",
			brl(t.Gross), neg(t.Discount), brl(t.Total), neg(t.Cancelled), brl(t.Net))
	}
	d.Ln(3)
	d.SetFont("Helvetica", "", 8)
	d.CellFormat(0, 5, d.tr("Vendido = preço de tabela - descontos (no item e no pedido). Líquido = vendido - cancelamentos."), "", 1, "L", false, 0, "")
	return d.Output(w)
}

func writeLaterPDF(w io.Writer, from, to, name string, days []SalesDay, t SalesTotals) error {
	sub := periodLabel(from, to)
	if name != "" {
		sub += " · Pessoa: " + name
	}
	d := newPDF("Pedidos \"Depois\"", sub)
	d.kpis("Pedidos \"Depois\"", fmt.Sprint(t.Orders), "Total comprado", brl(t.Net), "Já pago", brl(t.Paid), "Ainda pendente", brl(t.Pending))
	d.cols = []pdfCol{{"Pedido", 16, "L"}, {"Hora", 13, "L"}, {"Pessoa", 60, "L"}, {"Vendedor", 40, "L"},
		{"Comprado", 28, "R"}, {"Situação", 26, "L"}, {"Pago em", 36, "L"}, {"Pago", 28, "R"}, {"Pendente", 30, "R"}}
	for _, day := range days {
		d.dayTitle(dayLabel(day.Date))
		for _, r := range day.Rows {
			paidAt := "-"
			if r.PaidAt != "" {
				paidAt = fmtDate(r.PaidAt)
			}
			d.row(false, fmt.Sprint("#", r.ID), r.CreatedAt[11:16], r.Customer, r.Seller,
				brl(r.NetCents), statusLabel(r), paidAt, dash(r.PaidCents), dash(r.Pending()))
		}
		d.row(true, "", "", fmt.Sprint("Total do dia · ", day.Orders, " pedido(s)"), "", brl(day.Net), "", "", brl(day.Paid), brl(day.Pending))
	}
	if len(days) == 0 {
		d.SetFont("Helvetica", "", 10)
		d.CellFormat(0, 8, d.tr("Nenhum pedido \"Depois\" no período."), "", 1, "L", false, 0, "")
	} else if len(days) > 1 {
		d.need(10)
		d.Ln(2)
		d.row(true, "", "", fmt.Sprint("Total do período · ", t.Orders, " pedido(s)"), "", brl(t.Net), "", "", brl(t.Paid), brl(t.Pending))
	}
	d.Ln(3)
	d.SetFont("Helvetica", "", 8)
	d.CellFormat(0, 5, d.tr("Pedidos \"Depois\" criados no período (pela data da compra). Comprado = valor já com descontos e sem os itens cancelados."), "", 1, "L", false, 0, "")
	return d.Output(w)
}
