package main

import (
	"embed"
	"errors"
)

//go:embed planejamento/demo/*.jpg
var demoFS embed.FS

// seedDemo cadastra categorias e produtos de teste iguais à imagem de referência.
// As fotos (planejamento/demo) ficam embutidas no executável.
func seedDemo(st *Store, dataDir string) error {
	var n int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM products`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("já existem produtos cadastrados; dados de teste não foram criados")
	}
	cats := []Category{{Name: "Lanches", Icon: "🍔"}, {Name: "Bebidas", Icon: "🥤"}, {Name: "Salgados", Icon: "🥟"}, {Name: "Doces", Icon: "🍰"}, {Name: "Diversos", Icon: "⭐"}}
	ids := map[string]int64{}
	for i, c := range cats {
		c.Sort, c.Active = i+1, true
		if err := st.SaveCategory(c); err != nil {
			return err
		}
		var id int64
		if err := st.db.QueryRow(`SELECT id FROM categories WHERE name = ?`, c.Name).Scan(&id); err != nil {
			return err
		}
		ids[c.Name] = id
	}
	a := &admin{dataDir: dataDir}
	for _, p := range []struct {
		cat, name, photo string
		price, stock     int64
	}{
		{"Lanches", "Hambúrguer", "hamburguer", 1500, 20},
		{"Lanches", "Cachorro Quente", "cachorro", 1200, 20},
		{"Lanches", "Batata Frita", "batata", 1000, 20},
		{"Salgados", "Pastel", "pastel", 800, 30},
		{"Salgados", "Coxinha", "coxinha", 800, 30},
		{"Bebidas", "Refrigerante Lata", "refri", 600, 48},
		{"Bebidas", "Suco Natural", "suco", 800, 20},
		{"Bebidas", "Água Mineral", "agua", 400, 48},
		{"Doces", "Bolo Caseiro", "bolo", 800, 15},
	} {
		img := ""
		if f, err := demoFS.Open("planejamento/demo/" + p.photo + ".jpg"); err == nil {
			img, err = a.saveImage(f)
			f.Close()
			if err != nil {
				return err
			}
		}
		if _, err := st.SaveProduct(Product{CategoryID: ids[p.cat], Name: p.name, Image: img, PriceCents: p.price, Stock: p.stock, Active: true}, 0); err != nil {
			return err
		}
	}
	return nil
}
