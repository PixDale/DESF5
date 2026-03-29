package repository

import (
	"database/sql"

	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/domain/repository"
)

var _ repository.ClienteRepository = (*ClienteSQLite)(nil)

type ClienteSQLite struct {
	db *sql.DB
}

func NewClienteSQLite(db *sql.DB) *ClienteSQLite {
	return &ClienteSQLite{db: db}
}

func (r *ClienteSQLite) Create(c *entity.Cliente) (*entity.Cliente, error) {
	result, err := r.db.Exec(
		"INSERT INTO clientes (nome, email, telefone) VALUES (?, ?, ?)",
		c.Nome, c.Email, c.Telefone,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	c.ID = id
	return c, nil
}

func (r *ClienteSQLite) FindAll() ([]entity.Cliente, error) {
	rows, err := r.db.Query("SELECT id, nome, email, telefone FROM clientes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clientes []entity.Cliente
	for rows.Next() {
		var c entity.Cliente
		if err := rows.Scan(&c.ID, &c.Nome, &c.Email, &c.Telefone); err != nil {
			return nil, err
		}
		clientes = append(clientes, c)
	}
	return clientes, rows.Err()
}

func (r *ClienteSQLite) FindByID(id int64) (*entity.Cliente, error) {
	var c entity.Cliente
	err := r.db.QueryRow(
		"SELECT id, nome, email, telefone FROM clientes WHERE id = ?", id,
	).Scan(&c.ID, &c.Nome, &c.Email, &c.Telefone)
	if err == sql.ErrNoRows {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClienteSQLite) FindByNome(nome string) ([]entity.Cliente, error) {
	rows, err := r.db.Query(
		"SELECT id, nome, email, telefone FROM clientes WHERE nome LIKE ? ORDER BY id",
		"%"+nome+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clientes []entity.Cliente
	for rows.Next() {
		var c entity.Cliente
		if err := rows.Scan(&c.ID, &c.Nome, &c.Email, &c.Telefone); err != nil {
			return nil, err
		}
		clientes = append(clientes, c)
	}
	return clientes, rows.Err()
}

func (r *ClienteSQLite) Update(c *entity.Cliente) (*entity.Cliente, error) {
	_, err := r.db.Exec(
		"UPDATE clientes SET nome = ?, email = ?, telefone = ? WHERE id = ?",
		c.Nome, c.Email, c.Telefone, c.ID,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *ClienteSQLite) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM clientes WHERE id = ?", id)
	return err
}

func (r *ClienteSQLite) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM clientes").Scan(&count)
	return count, err
}
