package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/felip/desf5-api/internal/adapter/dto"
	"github.com/felip/desf5-api/internal/domain/entity"
	"github.com/felip/desf5-api/internal/usecase"
)

type PedidoController struct {
	uc *usecase.PedidoUseCase
}

func NewPedidoController(uc *usecase.PedidoUseCase) *PedidoController {
	return &PedidoController{uc: uc}
}

func (ctrl *PedidoController) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", ctrl.Create)
	r.Get("/", ctrl.FindAll)
	r.Get("/count", ctrl.Count)
	r.Get("/search", ctrl.FindByNome)
	r.Get("/{id}", ctrl.FindByID)
	r.Patch("/{id}/status", ctrl.UpdateStatus)
	r.Delete("/{id}", ctrl.Delete)
	return r
}

func (ctrl *PedidoController) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePedidoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	e := req.ToEntity()
	created, err := ctrl.uc.Criar(e)
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, dto.PedidoFromEntity(created))
}

func (ctrl *PedidoController) FindAll(w http.ResponseWriter, r *http.Request) {
	list, err := ctrl.uc.ListarTodos()
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.PedidoListFromEntities(list))
}

func (ctrl *PedidoController) FindByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	e, err := ctrl.uc.BuscarPorID(id)
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.PedidoFromEntity(e))
}

func (ctrl *PedidoController) FindByNome(w http.ResponseWriter, r *http.Request) {
	nome := r.URL.Query().Get("nome")
	if nome == "" {
		respondError(w, http.StatusBadRequest, "parâmetro 'nome' é obrigatório")
		return
	}
	list, err := ctrl.uc.BuscarPorNome(nome)
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.PedidoListFromEntities(list))
}

func (ctrl *PedidoController) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	var req dto.UpdatePedidoStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	updated, err := ctrl.uc.Atualizar(&entity.Pedido{ID: id, Status: req.Status})
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.PedidoFromEntity(updated))
}

func (ctrl *PedidoController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := ctrl.uc.Deletar(id); err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (ctrl *PedidoController) Count(w http.ResponseWriter, r *http.Request) {
	count, err := ctrl.uc.Contar()
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, envelope{"count": count})
}
