package dto

import (
	"github.com/felip/desf5-api/internal/domain/entity"
)

type CreatePedidoItemRequest struct {
	ProdutoID  int64 `json:"produto_id"`
	Quantidade int   `json:"quantidade"`
}

type CreatePedidoRequest struct {
	ClienteID int64                     `json:"cliente_id"`
	Itens     []CreatePedidoItemRequest `json:"itens"`
}

type PedidoItemResponse struct {
	ID            int64   `json:"id"`
	ProdutoID     int64   `json:"produto_id"`
	Quantidade    int     `json:"quantidade"`
	PrecoUnitario float64 `json:"preco_unitario"`
}

type PedidoResponse struct {
	ID        int64                `json:"id"`
	ClienteID int64                `json:"cliente_id"`
	Data      string               `json:"data"`
	Status    string               `json:"status"`
	Total     float64              `json:"total"`
	Itens     []PedidoItemResponse `json:"itens"`
}

type UpdatePedidoStatusRequest struct {
	Status string `json:"status"`
}

func (r *CreatePedidoRequest) ToEntity() *entity.Pedido {
	itens := make([]entity.PedidoItem, len(r.Itens))
	for i, item := range r.Itens {
		itens[i] = entity.PedidoItem{
			ProdutoID:  item.ProdutoID,
			Quantidade: item.Quantidade,
		}
	}
	return &entity.Pedido{
		ClienteID: r.ClienteID,
		Itens:     itens,
	}
}

func PedidoFromEntity(p *entity.Pedido) PedidoResponse {
	itens := make([]PedidoItemResponse, len(p.Itens))
	for i, item := range p.Itens {
		itens[i] = PedidoItemResponse{
			ID:            item.ID,
			ProdutoID:     item.ProdutoID,
			Quantidade:    item.Quantidade,
			PrecoUnitario: item.PrecoUnitario,
		}
	}
	return PedidoResponse{
		ID:        p.ID,
		ClienteID: p.ClienteID,
		Data:      p.Data.Format("2006-01-02T15:04:05Z07:00"),
		Status:    p.Status,
		Total:     p.Total,
		Itens:     itens,
	}
}

func PedidoListFromEntities(pedidos []entity.Pedido) []PedidoResponse {
	result := make([]PedidoResponse, len(pedidos))
	for i := range pedidos {
		result[i] = PedidoFromEntity(&pedidos[i])
	}
	return result
}
