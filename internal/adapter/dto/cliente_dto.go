package dto

import "github.com/felip/desf5-api/internal/domain/entity"

type CreateClienteRequest struct {
	Nome     string `json:"nome"`
	Email    string `json:"email"`
	Telefone string `json:"telefone"`
}

type UpdateClienteRequest struct {
	Nome     string `json:"nome"`
	Email    string `json:"email"`
	Telefone string `json:"telefone"`
}

type ClienteResponse struct {
	ID       int64  `json:"id"`
	Nome     string `json:"nome"`
	Email    string `json:"email"`
	Telefone string `json:"telefone"`
}

func (r *CreateClienteRequest) ToEntity() *entity.Cliente {
	return &entity.Cliente{
		Nome:     r.Nome,
		Email:    r.Email,
		Telefone: r.Telefone,
	}
}

func (r *UpdateClienteRequest) ToEntity() *entity.Cliente {
	return &entity.Cliente{
		Nome:     r.Nome,
		Email:    r.Email,
		Telefone: r.Telefone,
	}
}

func ClienteFromEntity(c *entity.Cliente) ClienteResponse {
	return ClienteResponse{
		ID:       c.ID,
		Nome:     c.Nome,
		Email:    c.Email,
		Telefone: c.Telefone,
	}
}

func ClienteListFromEntities(clientes []entity.Cliente) []ClienteResponse {
	result := make([]ClienteResponse, len(clientes))
	for i := range clientes {
		result[i] = ClienteFromEntity(&clientes[i])
	}
	return result
}
