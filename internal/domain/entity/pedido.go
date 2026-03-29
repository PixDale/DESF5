package entity

import "time"

type Pedido struct {
	ID        int64        `json:"id"`
	ClienteID int64        `json:"cliente_id"`
	Data      time.Time    `json:"data"`
	Status    string       `json:"status"`
	Total     float64      `json:"total"`
	Itens     []PedidoItem `json:"itens,omitempty"`
}

type PedidoItem struct {
	ID            int64   `json:"id"`
	PedidoID      int64   `json:"pedido_id"`
	ProdutoID     int64   `json:"produto_id"`
	Quantidade    int     `json:"quantidade"`
	PrecoUnitario float64 `json:"preco_unitario"`
}

func (p *Pedido) Validate() error {
	if p.ClienteID <= 0 {
		return NewValidationError("cliente_id", "cliente_id is required")
	}
	if len(p.Itens) == 0 {
		return NewValidationError("itens", "pedido must have at least one item")
	}
	for i := range p.Itens {
		if p.Itens[i].ProdutoID <= 0 {
			return NewValidationError("produto_id", "produto_id is required for all items")
		}
		if p.Itens[i].Quantidade <= 0 {
			return NewValidationError("quantidade", "quantidade must be greater than zero")
		}
	}
	return nil
}

func (p *Pedido) CalcularTotal() {
	var total float64
	for _, item := range p.Itens {
		total += item.PrecoUnitario * float64(item.Quantidade)
	}
	p.Total = total
}
