package repository

import "github.com/felip/desf5-api/internal/domain/entity"

type ClienteRepository interface {
	Create(cliente *entity.Cliente) (*entity.Cliente, error)
	FindAll() ([]entity.Cliente, error)
	FindByID(id int64) (*entity.Cliente, error)
	FindByNome(nome string) ([]entity.Cliente, error)
	Update(cliente *entity.Cliente) (*entity.Cliente, error)
	Delete(id int64) error
	Count() (int64, error)
}
