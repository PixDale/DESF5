package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/felip/desf5-api/internal/adapter/dto"
	"github.com/felip/desf5-api/internal/usecase"
)

type ProdutoController struct {
	uc *usecase.ProdutoUseCase
}

func NewProdutoController(uc *usecase.ProdutoUseCase) *ProdutoController {
	return &ProdutoController{uc: uc}
}

func (ctrl *ProdutoController) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", ctrl.Create)
	r.Get("/", ctrl.FindAll)
	r.Get("/count", ctrl.Count)
	r.Get("/search", ctrl.FindByNome)
	r.Get("/{id}", ctrl.FindByID)
	r.Put("/{id}", ctrl.Update)
	r.Delete("/{id}", ctrl.Delete)
	return r
}

func (ctrl *ProdutoController) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateProdutoRequest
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
	respondJSON(w, http.StatusCreated, dto.ProdutoFromEntity(created))
}

func (ctrl *ProdutoController) FindAll(w http.ResponseWriter, r *http.Request) {
	list, err := ctrl.uc.ListarTodos()
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.ProdutoListFromEntities(list))
}

func (ctrl *ProdutoController) FindByID(w http.ResponseWriter, r *http.Request) {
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
	respondJSON(w, http.StatusOK, dto.ProdutoFromEntity(e))
}

func (ctrl *ProdutoController) FindByNome(w http.ResponseWriter, r *http.Request) {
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
	respondJSON(w, http.StatusOK, dto.ProdutoListFromEntities(list))
}

func (ctrl *ProdutoController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	var req dto.UpdateProdutoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	e := req.ToEntity()
	e.ID = id
	updated, err := ctrl.uc.Atualizar(e)
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.ProdutoFromEntity(updated))
}

func (ctrl *ProdutoController) Delete(w http.ResponseWriter, r *http.Request) {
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

func (ctrl *ProdutoController) Count(w http.ResponseWriter, r *http.Request) {
	count, err := ctrl.uc.Contar()
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, envelope{"count": count})
}
