package http

import (
	"log/slog"
	"net/http"
)

type Deps struct {
	Categories categoryService
	Products   productService
	Reviews    reviewService
	Reports    reportService
	Log        *slog.Logger
}

func Routes(deps Deps) http.Handler {
	respond := responder{log: deps.Log}
	categories := &categoryHandler{service: deps.Categories, respond: respond}
	products := &productHandler{service: deps.Products, respond: respond}
	reviews := &reviewHandler{service: deps.Reviews, respond: respond}
	reports := &reportHandler{service: deps.Reports, respond: respond}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /categories", categories.create)
	mux.HandleFunc("GET /categories", categories.list)
	mux.HandleFunc("GET /categories/{id}", categories.byID)
	mux.HandleFunc("PUT /categories/{id}", categories.rename)
	mux.HandleFunc("DELETE /categories/{id}", categories.delete)

	mux.HandleFunc("POST /products", products.create)
	mux.HandleFunc("GET /products", products.list)
	mux.HandleFunc("GET /products/{id}", products.byID)
	mux.HandleFunc("PUT /products/{id}", products.update)
	mux.HandleFunc("DELETE /products/{id}", products.delete)
	mux.HandleFunc("PATCH /products/{id}/stock", products.updateStock)
	mux.HandleFunc("POST /stock-changes", products.updateStockBatch)

	mux.HandleFunc("POST /products/{id}/reviews", reviews.add)
	mux.HandleFunc("GET /products/{id}/reviews", reviews.byProduct)
	mux.HandleFunc("DELETE /reviews/{id}", reviews.delete)

	mux.HandleFunc("GET /reports/stock", reports.stock)

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", healthz)
	root.Handle("/", withRequestID(logRequests(deps.Log, recoverPanics(respond, withTimeout(requestTimeout, mux)))))

	return root
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
