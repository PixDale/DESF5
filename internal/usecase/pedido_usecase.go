package usecase

import (
	"fmt"
	"time"

	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/domain/repository"
)

type PedidoUseCase struct {
	pedidoRepo  repository.PedidoRepository
	clienteRepo repository.ClienteRepository
	produtoRepo repository.ProdutoRepository
}

func NewPedidoUseCase(
	pedidoRepo repository.PedidoRepository,
	clienteRepo repository.ClienteRepository,
	produtoRepo repository.ProdutoRepository,
) *PedidoUseCase {
	if pedidoRepo == nil {
		panic("missing PedidoRepository")
	}
	if clienteRepo == nil {
		panic("missing ClienteRepository")
	}
	if produtoRepo == nil {
		panic("missing ProdutoRepository")
	}
	return &PedidoUseCase{
		pedidoRepo:  pedidoRepo,
		clienteRepo: clienteRepo,
		produtoRepo: produtoRepo,
	}
}

func (uc *PedidoUseCase) Criar(pedido *entity.Pedido) (*entity.Pedido, error) {
	if err := pedido.Validate(); err != nil {
		return nil, err
	}

	// Verify cliente exists
	if _, err := uc.clienteRepo.FindByID(pedido.ClienteID); err != nil {
		return nil, fmt.Errorf("cliente_id %d: %w", pedido.ClienteID, entity.ErrNotFound)
	}

	// Verify each produto exists and snapshot prices
	for i := range pedido.Itens {
		produto, err := uc.produtoRepo.FindByID(pedido.Itens[i].ProdutoID)
		if err != nil {
			return nil, fmt.Errorf("produto_id %d: %w", pedido.Itens[i].ProdutoID, entity.ErrNotFound)
		}
		pedido.Itens[i].PrecoUnitario = produto.Preco
	}

	pedido.Data = time.Now()
	pedido.Status = "pendente"
	pedido.CalcularTotal()

	return uc.pedidoRepo.Create(pedido)
}

func (uc *PedidoUseCase) ListarTodos() ([]entity.Pedido, error) {
	return uc.pedidoRepo.FindAll()
}

func (uc *PedidoUseCase) BuscarPorID(id int64) (*entity.Pedido, error) {
	return uc.pedidoRepo.FindByID(id)
}

func (uc *PedidoUseCase) BuscarPorNome(nome string) ([]entity.Pedido, error) {
	return uc.pedidoRepo.FindByNome(nome)
}

func (uc *PedidoUseCase) Atualizar(pedido *entity.Pedido) (*entity.Pedido, error) {
	existing, err := uc.pedidoRepo.FindByID(pedido.ID)
	if err != nil {
		return nil, err
	}

	// Only status can be updated on a pedido
	existing.Status = pedido.Status
	return uc.pedidoRepo.Update(existing)
}

func (uc *PedidoUseCase) Deletar(id int64) error {
	if _, err := uc.pedidoRepo.FindByID(id); err != nil {
		return err
	}
	return uc.pedidoRepo.Delete(id)
}

func (uc *PedidoUseCase) Contar() (int64, error) {
	return uc.pedidoRepo.Count()
}
