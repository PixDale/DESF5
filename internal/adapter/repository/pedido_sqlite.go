package repository

import (
	"database/sql"
	"time"

	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/domain/repository"
)

var _ repository.PedidoRepository = (*PedidoSQLite)(nil)

const timeLayout = time.RFC3339

type PedidoSQLite struct {
	db *sql.DB
}

func NewPedidoSQLite(db *sql.DB) *PedidoSQLite {
	return &PedidoSQLite{db: db}
}

func (r *PedidoSQLite) Create(p *entity.Pedido) (*entity.Pedido, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		"INSERT INTO pedidos (cliente_id, data, status, total) VALUES (?, ?, ?, ?)",
		p.ClienteID, p.Data.Format(timeLayout), p.Status, p.Total,
	)
	if err != nil {
		return nil, err
	}
	pedidoID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	p.ID = pedidoID

	for i := range p.Itens {
		item := &p.Itens[i]
		res, err := tx.Exec(
			"INSERT INTO pedido_itens (pedido_id, produto_id, quantidade, preco_unitario) VALUES (?, ?, ?, ?)",
			pedidoID, item.ProdutoID, item.Quantidade, item.PrecoUnitario,
		)
		if err != nil {
			return nil, err
		}
		itemID, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		item.ID = itemID
		item.PedidoID = pedidoID
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PedidoSQLite) FindAll() ([]entity.Pedido, error) {
	rows, err := r.db.Query("SELECT id, cliente_id, data, status, total FROM pedidos ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pedidos []entity.Pedido
	for rows.Next() {
		var p entity.Pedido
		var dataStr string
		if err := rows.Scan(&p.ID, &p.ClienteID, &dataStr, &p.Status, &p.Total); err != nil {
			return nil, err
		}
		p.Data, _ = time.Parse(timeLayout, dataStr)
		pedidos = append(pedidos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range pedidos {
		itens, err := r.findItensByPedidoID(pedidos[i].ID)
		if err != nil {
			return nil, err
		}
		pedidos[i].Itens = itens
	}
	return pedidos, nil
}

func (r *PedidoSQLite) FindByID(id int64) (*entity.Pedido, error) {
	var p entity.Pedido
	var dataStr string
	err := r.db.QueryRow(
		"SELECT id, cliente_id, data, status, total FROM pedidos WHERE id = ?", id,
	).Scan(&p.ID, &p.ClienteID, &dataStr, &p.Status, &p.Total)
	if err == sql.ErrNoRows {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Data, _ = time.Parse(timeLayout, dataStr)

	itens, err := r.findItensByPedidoID(p.ID)
	if err != nil {
		return nil, err
	}
	p.Itens = itens
	return &p, nil
}

func (r *PedidoSQLite) FindByNome(nome string) ([]entity.Pedido, error) {
	rows, err := r.db.Query(
		`SELECT p.id, p.cliente_id, p.data, p.status, p.total
		 FROM pedidos p
		 JOIN clientes c ON c.id = p.cliente_id
		 WHERE c.nome LIKE ? ORDER BY p.id`,
		"%"+nome+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pedidos []entity.Pedido
	for rows.Next() {
		var p entity.Pedido
		var dataStr string
		if err := rows.Scan(&p.ID, &p.ClienteID, &dataStr, &p.Status, &p.Total); err != nil {
			return nil, err
		}
		p.Data, _ = time.Parse(timeLayout, dataStr)
		pedidos = append(pedidos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range pedidos {
		itens, err := r.findItensByPedidoID(pedidos[i].ID)
		if err != nil {
			return nil, err
		}
		pedidos[i].Itens = itens
	}
	return pedidos, nil
}

func (r *PedidoSQLite) Update(p *entity.Pedido) (*entity.Pedido, error) {
	_, err := r.db.Exec(
		"UPDATE pedidos SET status = ? WHERE id = ?",
		p.Status, p.ID,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PedidoSQLite) Delete(id int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM pedido_itens WHERE pedido_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM pedidos WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PedidoSQLite) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM pedidos").Scan(&count)
	return count, err
}

func (r *PedidoSQLite) findItensByPedidoID(pedidoID int64) ([]entity.PedidoItem, error) {
	rows, err := r.db.Query(
		"SELECT id, pedido_id, produto_id, quantidade, preco_unitario FROM pedido_itens WHERE pedido_id = ? ORDER BY id",
		pedidoID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var itens []entity.PedidoItem
	for rows.Next() {
		var item entity.PedidoItem
		if err := rows.Scan(&item.ID, &item.PedidoID, &item.ProdutoID, &item.Quantidade, &item.PrecoUnitario); err != nil {
			return nil, err
		}
		itens = append(itens, item)
	}
	return itens, rows.Err()
}
