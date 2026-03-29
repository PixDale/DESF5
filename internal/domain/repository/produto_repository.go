package repository

import "github.com/felip/desf5-api/internal/domain/entity"

type ProdutoRepository interface {
	Create(produto *entity.Produto) (*entity.Produto, error)
	FindAll() ([]entity.Produto, error)
	FindByID(id int64) (*entity.Produto, error)
	FindByNome(nome string) ([]entity.Produto, error)
	Update(produto *entity.Produto) (*entity.Produto, error)
	Delete(id int64) error
	Count() (int64, error)
}
