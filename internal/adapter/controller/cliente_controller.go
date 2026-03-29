package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/felip/desf5-api/internal/adapter/dto"
	"github.com/felip/desf5-api/internal/usecase"
)

type ClienteController struct {
	uc *usecase.ClienteUseCase
}

func NewClienteController(uc *usecase.ClienteUseCase) *ClienteController {
	return &ClienteController{uc: uc}
}

func (ctrl *ClienteController) Routes() chi.Router {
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

func (ctrl *ClienteController) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClienteRequest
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
	respondJSON(w, http.StatusCreated, dto.ClienteFromEntity(created))
}

func (ctrl *ClienteController) FindAll(w http.ResponseWriter, r *http.Request) {
	list, err := ctrl.uc.ListarTodos()
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, dto.ClienteListFromEntities(list))
}

func (ctrl *ClienteController) FindByID(w http.ResponseWriter, r *http.Request) {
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
	respondJSON(w, http.StatusOK, dto.ClienteFromEntity(e))
}

func (ctrl *ClienteController) FindByNome(w http.ResponseWriter, r *http.Request) {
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
	respondJSON(w, http.StatusOK, dto.ClienteListFromEntities(list))
}

func (ctrl *ClienteController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "id inválido")
		return
	}
	var req dto.UpdateClienteRequest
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
	respondJSON(w, http.StatusOK, dto.ClienteFromEntity(updated))
}

func (ctrl *ClienteController) Delete(w http.ResponseWriter, r *http.Request) {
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

func (ctrl *ClienteController) Count(w http.ResponseWriter, r *http.Request) {
	count, err := ctrl.uc.Contar()
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, envelope{"count": count})
}
