package dto

import "github.com/felip/desf5-api/internal/domain/entity"

type CreateProdutoRequest struct {
	Nome      string  `json:"nome"`
	Descricao string  `json:"descricao"`
	Preco     float64 `json:"preco"`
}

type UpdateProdutoRequest struct {
	Nome      string  `json:"nome"`
	Descricao string  `json:"descricao"`
	Preco     float64 `json:"preco"`
}

type ProdutoResponse struct {
	ID        int64   `json:"id"`
	Nome      string  `json:"nome"`
	Descricao string  `json:"descricao"`
	Preco     float64 `json:"preco"`
}

func (r *CreateProdutoRequest) ToEntity() *entity.Produto {
	return &entity.Produto{
		Nome:      r.Nome,
		Descricao: r.Descricao,
		Preco:     r.Preco,
	}
}

func (r *UpdateProdutoRequest) ToEntity() *entity.Produto {
	return &entity.Produto{
		Nome:      r.Nome,
		Descricao: r.Descricao,
		Preco:     r.Preco,
	}
}

func ProdutoFromEntity(p *entity.Produto) ProdutoResponse {
	return ProdutoResponse{
		ID:        p.ID,
		Nome:      p.Nome,
		Descricao: p.Descricao,
		Preco:     p.Preco,
	}
}

func ProdutoListFromEntities(produtos []entity.Produto) []ProdutoResponse {
	result := make([]ProdutoResponse, len(produtos))
	for i := range produtos {
		result[i] = ProdutoFromEntity(&produtos[i])
	}
	return result
}
