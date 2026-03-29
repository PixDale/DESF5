package repository

import (
	"database/sql"

	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/domain/repository"
)

var _ repository.ProdutoRepository = (*ProdutoSQLite)(nil)

type ProdutoSQLite struct {
	db *sql.DB
}

func NewProdutoSQLite(db *sql.DB) *ProdutoSQLite {
	return &ProdutoSQLite{db: db}
}

func (r *ProdutoSQLite) Create(p *entity.Produto) (*entity.Produto, error) {
	result, err := r.db.Exec(
		"INSERT INTO produtos (nome, descricao, preco) VALUES (?, ?, ?)",
		p.Nome, p.Descricao, p.Preco,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	p.ID = id
	return p, nil
}

func (r *ProdutoSQLite) FindAll() ([]entity.Produto, error) {
	rows, err := r.db.Query("SELECT id, nome, descricao, preco FROM produtos ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var produtos []entity.Produto
	for rows.Next() {
		var p entity.Produto
		if err := rows.Scan(&p.ID, &p.Nome, &p.Descricao, &p.Preco); err != nil {
			return nil, err
		}
		produtos = append(produtos, p)
	}
	return produtos, rows.Err()
}

func (r *ProdutoSQLite) FindByID(id int64) (*entity.Produto, error) {
	var p entity.Produto
	err := r.db.QueryRow(
		"SELECT id, nome, descricao, preco FROM produtos WHERE id = ?", id,
	).Scan(&p.ID, &p.Nome, &p.Descricao, &p.Preco)
	if err == sql.ErrNoRows {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProdutoSQLite) FindByNome(nome string) ([]entity.Produto, error) {
	rows, err := r.db.Query(
		"SELECT id, nome, descricao, preco FROM produtos WHERE nome LIKE ? ORDER BY id",
		"%"+nome+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var produtos []entity.Produto
	for rows.Next() {
		var p entity.Produto
		if err := rows.Scan(&p.ID, &p.Nome, &p.Descricao, &p.Preco); err != nil {
			return nil, err
		}
		produtos = append(produtos, p)
	}
	return produtos, rows.Err()
}

func (r *ProdutoSQLite) Update(p *entity.Produto) (*entity.Produto, error) {
	_, err := r.db.Exec(
		"UPDATE produtos SET nome = ?, descricao = ?, preco = ? WHERE id = ?",
		p.Nome, p.Descricao, p.Preco, p.ID,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ProdutoSQLite) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM produtos WHERE id = ?", id)
	return err
}

func (r *ProdutoSQLite) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM produtos").Scan(&count)
	return count, err
}
