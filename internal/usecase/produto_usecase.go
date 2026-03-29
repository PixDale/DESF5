package usecase

import (
	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/domain/repository"
)

type ProdutoUseCase struct {
	repo repository.ProdutoRepository
}

func NewProdutoUseCase(repo repository.ProdutoRepository) *ProdutoUseCase {
	if repo == nil {
		panic("missing ProdutoRepository")
	}
	return &ProdutoUseCase{repo: repo}
}

func (uc *ProdutoUseCase) Criar(produto *entity.Produto) (*entity.Produto, error) {
	if err := produto.Validate(); err != nil {
		return nil, err
	}
	return uc.repo.Create(produto)
}

func (uc *ProdutoUseCase) ListarTodos() ([]entity.Produto, error) {
	return uc.repo.FindAll()
}

func (uc *ProdutoUseCase) BuscarPorID(id int64) (*entity.Produto, error) {
	return uc.repo.FindByID(id)
}

func (uc *ProdutoUseCase) BuscarPorNome(nome string) ([]entity.Produto, error) {
	return uc.repo.FindByNome(nome)
}

func (uc *ProdutoUseCase) Atualizar(produto *entity.Produto) (*entity.Produto, error) {
	if err := produto.Validate(); err != nil {
		return nil, err
	}
	if _, err := uc.repo.FindByID(produto.ID); err != nil {
		return nil, err
	}
	return uc.repo.Update(produto)
}

func (uc *ProdutoUseCase) Deletar(id int64) error {
	if _, err := uc.repo.FindByID(id); err != nil {
		return err
	}
	return uc.repo.Delete(id)
}

func (uc *ProdutoUseCase) Contar() (int64, error) {
	return uc.repo.Count()
}
