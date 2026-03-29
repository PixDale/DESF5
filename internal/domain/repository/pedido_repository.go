package repository

import "github.com/felip/desf5-api/internal/domain/entity"

type PedidoRepository interface {
	Create(pedido *entity.Pedido) (*entity.Pedido, error)
	FindAll() ([]entity.Pedido, error)
	FindByID(id int64) (*entity.Pedido, error)
	FindByNome(nome string) ([]entity.Pedido, error)
	Update(pedido *entity.Pedido) (*entity.Pedido, error)
	Delete(id int64) error
	Count() (int64, error)
}
