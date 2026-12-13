package transport

import (
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"finapp/internal/gateway/middleware"
	"finapp/internal/shared/httpx"
)

func NewRouter(h *Handlers, secret, authURL string) http.Handler {
	r := chi.NewRouter()

	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// Проксируем auth-эндпоинты в отдельный сервис
	r.Post("/api/auth/register", authProxy(authURL+"/register"))
	r.Post("/api/auth/login", authProxy(authURL+"/login"))

	r.Route("/api", func(api chi.Router) {
		api.Use(middleware.JWT(secret))

		api.Post("/budgets", h.CreateBudget)
		api.Get("/budgets", h.ListBudgets)
		api.Post("/transactions", h.CreateTransaction)
		api.Get("/transactions", h.ListTransactions)
		api.Get("/transactions/export.csv", h.ExportCSV)
		api.Post("/transactions/import", h.ImportCSV)
		api.Get("/reports/summary", h.ReportSummary)
	})

	return r
}

func authProxy(target string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			httpx.WriteError(w, 400, "validation_failed", "cannot read body")
			return
		}
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, target, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			httpx.WriteError(w, 502, "upstream_error", err.Error())
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode >= http.StatusBadGateway {
			httpx.WriteError(w, http.StatusBadGateway, "upstream_error", "auth service failed")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}
}
