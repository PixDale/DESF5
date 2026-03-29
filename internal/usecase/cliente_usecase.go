package usecase

import (
	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/domain/repository"
)

type ClienteUseCase struct {
	repo repository.ClienteRepository
}

func NewClienteUseCase(repo repository.ClienteRepository) *ClienteUseCase {
	if repo == nil {
		panic("missing ClienteRepository")
	}
	return &ClienteUseCase{repo: repo}
}

func (uc *ClienteUseCase) Criar(cliente *entity.Cliente) (*entity.Cliente, error) {
	if err := cliente.Validate(); err != nil {
		return nil, err
	}
	return uc.repo.Create(cliente)
}

func (uc *ClienteUseCase) ListarTodos() ([]entity.Cliente, error) {
	return uc.repo.FindAll()
}

func (uc *ClienteUseCase) BuscarPorID(id int64) (*entity.Cliente, error) {
	return uc.repo.FindByID(id)
}

func (uc *ClienteUseCase) BuscarPorNome(nome string) ([]entity.Cliente, error) {
	return uc.repo.FindByNome(nome)
}

func (uc *ClienteUseCase) Atualizar(cliente *entity.Cliente) (*entity.Cliente, error) {
	if err := cliente.Validate(); err != nil {
		return nil, err
	}
	if _, err := uc.repo.FindByID(cliente.ID); err != nil {
		return nil, err
	}
	return uc.repo.Update(cliente)
}

func (uc *ClienteUseCase) Deletar(id int64) error {
	if _, err := uc.repo.FindByID(id); err != nil {
		return err
	}
	return uc.repo.Delete(id)
}

func (uc *ClienteUseCase) Contar() (int64, error) {
	return uc.repo.Count()
}
