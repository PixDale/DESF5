package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/felip/desf5-api/internal/adapter/controller"
	adapterRepo "github.com/felip/desf5-api/internal/adapter/repository"
	"github.com/felip/desf5-api/internal/infra/db"
	"github.com/felip/desf5-api/internal/usecase"
)

func main() {
	// --- Infrastructure ---
	database, err := db.NewSQLiteDB("desf5.db")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer database.Close()

	// --- Repository (Adapter) ---
	clienteRepo := adapterRepo.NewClienteSQLite(database)
	produtoRepo := adapterRepo.NewProdutoSQLite(database)
	pedidoRepo := adapterRepo.NewPedidoSQLite(database)

	// --- Use Cases ---
	clienteUC := usecase.NewClienteUseCase(clienteRepo)
	produtoUC := usecase.NewProdutoUseCase(produtoRepo)
	pedidoUC := usecase.NewPedidoUseCase(pedidoRepo, clienteRepo, produtoRepo)

	// --- Controllers (Adapter) ---
	clienteCtrl := controller.NewClienteController(clienteUC)
	produtoCtrl := controller.NewProdutoController(produtoUC)
	pedidoCtrl := controller.NewPedidoController(pedidoUC)

	// --- Router ---
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	r.Route("/api/v1", func(r chi.Router) {
		r.Mount("/clientes", clienteCtrl.Routes())
		r.Mount("/produtos", produtoCtrl.Routes())
		r.Mount("/pedidos", pedidoCtrl.Routes())
	})

	// --- Start Server ---
	port := ":8080"
	fmt.Printf("Server running on http://localhost%s\n", port)
	fmt.Println("Endpoints:")
	fmt.Println("  /api/v1/clientes")
	fmt.Println("  /api/v1/produtos")
	fmt.Println("  /api/v1/pedidos")

	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
