package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Migrações versionadas: só acrescente ao final, nunca edite uma já aplicada.
var migrations = []string{
	`CREATE TABLE users(
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		pass_hash TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE TABLE categories(
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		icon TEXT NOT NULL DEFAULT '',
		sort INTEGER NOT NULL DEFAULT 0,
		active INTEGER NOT NULL DEFAULT 1
	);
	CREATE TABLE products(
		id INTEGER PRIMARY KEY,
		category_id INTEGER NOT NULL REFERENCES categories(id),
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		image TEXT NOT NULL DEFAULT '',
		price_cents INTEGER NOT NULL CHECK(price_cents >= 0),
		stock INTEGER NOT NULL DEFAULT 0 CHECK(stock >= 0),
		active INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE orders(
		id INTEGER PRIMARY KEY,
		client_ref TEXT NOT NULL UNIQUE,
		created_at TEXT NOT NULL,
		payment_method TEXT NOT NULL CHECK(payment_method IN ('DINHEIRO','PIX','DEPOIS')),
		status TEXT NOT NULL CHECK(status IN ('PAGO','PENDENTE')),
		customer_name TEXT NOT NULL DEFAULT '',
		total_cents INTEGER NOT NULL
	);
	CREATE INDEX orders_created ON orders(created_at);
	CREATE INDEX orders_status ON orders(status, customer_name);
	CREATE TABLE order_items(
		id INTEGER PRIMARY KEY,
		order_id INTEGER NOT NULL REFERENCES orders(id),
		product_id INTEGER NOT NULL REFERENCES products(id),
		product_name TEXT NOT NULL,
		unit_price_cents INTEGER NOT NULL,
		quantity INTEGER NOT NULL CHECK(quantity > 0),
		cancelled_qty INTEGER NOT NULL DEFAULT 0 CHECK(cancelled_qty BETWEEN 0 AND quantity)
	);
	CREATE INDEX order_items_order ON order_items(order_id);
	CREATE TABLE payments(
		id INTEGER PRIMARY KEY,
		order_id INTEGER NOT NULL UNIQUE REFERENCES orders(id),
		method TEXT NOT NULL CHECK(method IN ('DINHEIRO','PIX')),
		amount_cents INTEGER NOT NULL,
		paid_at TEXT NOT NULL,
		user_id INTEGER REFERENCES users(id)
	);
	CREATE TABLE item_cancellations(
		id INTEGER PRIMARY KEY,
		order_item_id INTEGER NOT NULL REFERENCES order_items(id),
		quantity INTEGER NOT NULL CHECK(quantity > 0),
		unit_price_cents INTEGER NOT NULL,
		amount_cents INTEGER NOT NULL,
		reason TEXT NOT NULL CHECK(trim(reason) <> ''),
		return_to_stock INTEGER NOT NULL CHECK(return_to_stock IN (0,1)),
		order_status TEXT NOT NULL,
		user_id INTEGER NOT NULL REFERENCES users(id),
		created_at TEXT NOT NULL
	);
	CREATE TABLE stock_movements(
		id INTEGER PRIMARY KEY,
		product_id INTEGER NOT NULL REFERENCES products(id),
		quantity INTEGER NOT NULL,
		type TEXT NOT NULL CHECK(type IN ('ENTRADA','VENDA','AJUSTE','DEVOLUCAO')),
		origin TEXT NOT NULL CHECK(origin IN ('PEDIDO','CANCELAMENTO','AJUSTE','CADASTRO')),
		order_id INTEGER REFERENCES orders(id),
		cancellation_id INTEGER UNIQUE REFERENCES item_cancellations(id),
		user_id INTEGER REFERENCES users(id),
		note TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	);
	CREATE INDEX stock_movements_product ON stock_movements(product_id, created_at);
	CREATE INDEX stock_movements_created ON stock_movements(created_at);
	CREATE INDEX item_cancellations_item ON item_cancellations(order_item_id);
	-- valor líquido = valor original - cancelamentos
	CREATE VIEW order_net AS
		SELECT o.id AS order_id, o.total_cents - COALESCE((
			SELECT SUM(c.amount_cents) FROM item_cancellations c
			JOIN order_items i ON i.id = c.order_item_id WHERE i.order_id = o.id), 0) AS net_cents
		FROM orders o;`,
	// descontos: orders.total_cents passa a ser o valor cobrado (já com descontos);
	// order_items.net_cents é o valor final da linha, base proporcional dos cancelamentos.
	`ALTER TABLE orders ADD COLUMN discount_cents INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE order_items ADD COLUMN discount_cents INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE order_items ADD COLUMN net_cents INTEGER NOT NULL DEFAULT 0;
	UPDATE order_items SET net_cents = unit_price_cents * quantity;`,
	// administradores desativados não entram; nunca são excluídos (histórico guarda quem fez cada ação)
	`ALTER TABLE users ADD COLUMN active INTEGER NOT NULL DEFAULT 1;`,
	// nível de acesso: ADMIN entra no admin e nas vendas; VENDAS só nas vendas. orders.user_id = quem vendeu.
	`ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'ADMIN' CHECK(role IN ('ADMIN','VENDAS'));
	ALTER TABLE orders ADD COLUMN user_id INTEGER REFERENCES users(id);`,
	// sessões das vendas sobrevivem a reinícios; guarda só o SHA-256 do token
	`CREATE TABLE sessions(
		token_hash TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id),
		expires TEXT NOT NULL
	);`,
}

func openDB(path string) (*sql.DB, error) {
	// _txlock=immediate: toda transação pega o lock de escrita logo no início,
	// evitando SQLITE_BUSY ao promover leitura→escrita com dois processos (vendas + admin).
	dsn := "file:" + path + "?_txlock=immediate&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return err
	}
	var v int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&v); err != nil {
		return err
	}
	for i := v; i < len(migrations); i++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migração %d: %w", i+1, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations VALUES(?,?)`, i+1, now()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

const timeFmt = "2006-01-02 15:04:05"

func now() string { return time.Now().Format(timeFmt) }
