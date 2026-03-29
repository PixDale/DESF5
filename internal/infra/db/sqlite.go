package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func NewSQLiteDB(dataSourceName string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("setting journal mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enabling foreign keys: %w", err)
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS clientes (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		nome      TEXT NOT NULL,
		email     TEXT NOT NULL,
		telefone  TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS produtos (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		nome      TEXT NOT NULL,
		descricao TEXT NOT NULL DEFAULT '',
		preco     REAL NOT NULL
	);

	CREATE TABLE IF NOT EXISTS pedidos (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		cliente_id INTEGER NOT NULL,
		data       TEXT    NOT NULL,
		status     TEXT    NOT NULL DEFAULT 'PENDENTE',
		total      REAL    NOT NULL DEFAULT 0,
		FOREIGN KEY (cliente_id) REFERENCES clientes(id)
	);

	CREATE TABLE IF NOT EXISTS pedido_itens (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		pedido_id      INTEGER NOT NULL,
		produto_id     INTEGER NOT NULL,
		quantidade     INTEGER NOT NULL,
		preco_unitario REAL    NOT NULL,
		FOREIGN KEY (pedido_id)  REFERENCES pedidos(id)  ON DELETE CASCADE,
		FOREIGN KEY (produto_id) REFERENCES produtos(id)
	);
	`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("creating tables: %w", err)
	}
	return nil
}
