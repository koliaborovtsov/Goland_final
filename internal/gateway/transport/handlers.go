package transport

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "finapp/gen/ledger/v1"
	"finapp/internal/gateway/middleware"
	"finapp/internal/shared/httpx"
)

type Handlers struct{ ledger pb.LedgerServiceClient }

func NewHandlers(l pb.LedgerServiceClient) *Handlers { return &Handlers{ledger: l} }

func mapGRPCErr(w http.ResponseWriter, err error) {
	st, _ := status.FromError(err)
	switch st.Code() {
	case codes.InvalidArgument:
		httpx.WriteError(w, 400, "validation_failed", st.Message())
	case codes.Aborted:
		httpx.WriteError(w, 409, "budget_exceeded", st.Message())
	case codes.NotFound:
		httpx.WriteError(w, 404, "not_found", st.Message())
	case codes.Unauthenticated:
		httpx.WriteError(w, 401, "unauthorized", st.Message())
	default:
		httpx.WriteError(w, 500, "internal", st.Message())
	}
}

// POST /api/budgets
func (h *Handlers) CreateBudget(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Category string  `json:"category"`
		Limit    float64 `json:"limit"`
		Period   string  `json:"period"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, 400, "validation_failed", "invalid JSON body")
		return
	}
	resp, err := h.ledger.CreateBudget(r.Context(), &pb.CreateBudgetRequest{
		UserId: middleware.UserID(r), Category: body.Category, Limit: body.Limit, Period: body.Period,
	})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}
	httpx.WriteJSON(w, 201, resp.Budget)
}

// GET /api/budgets
func (h *Handlers) ListBudgets(w http.ResponseWriter, r *http.Request) {
	resp, err := h.ledger.ListBudgets(r.Context(), &pb.ListBudgetsRequest{UserId: middleware.UserID(r)})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}
	httpx.WriteJSON(w, 200, resp.Budgets)
}

// POST /api/transactions
func (h *Handlers) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Amount      float64 `json:"amount"`
		Category    string  `json:"category"`
		Description string  `json:"description"`
		Date        string  `json:"date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, 400, "validation_failed", "invalid JSON body")
		return
	}
	resp, err := h.ledger.CreateTransaction(r.Context(), &pb.CreateTransactionRequest{
		UserId: middleware.UserID(r), Amount: body.Amount, Category: body.Category,
		Description: body.Description, Date: body.Date,
	})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}
	httpx.WriteJSON(w, 201, resp.Transaction)
}

// GET /api/transactions?from=&to=
func (h *Handlers) ListTransactions(w http.ResponseWriter, r *http.Request) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if from == "" || to == "" {
		httpx.WriteError(w, 400, "validation_failed", "from and to are required")
		return
	}
	resp, err := h.ledger.ListTransactions(r.Context(), &pb.ListTransactionsRequest{
		UserId: middleware.UserID(r), From: from, To: to,
	})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}
	httpx.WriteJSON(w, 200, resp.Transactions)
}

// GET /api/reports/summary?from=&to=
func (h *Handlers) ReportSummary(w http.ResponseWriter, r *http.Request) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if from == "" || to == "" {
		httpx.WriteError(w, 400, "validation_failed", "from and to are required")
		return
	}
	resp, err := h.ledger.ReportSummary(r.Context(), &pb.ReportSummaryRequest{
		UserId: middleware.UserID(r), From: from, To: to,
	})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}
	httpx.WriteJSON(w, 200, resp)
}

// GET /api/transactions/export.csv
func (h *Handlers) ExportCSV(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		httpx.WriteError(w, 400, "validation_failed", "from and to are required")
		return
	}
	resp, err := h.ledger.ListTransactions(r.Context(), &pb.ListTransactionsRequest{
		UserId: middleware.UserID(r), From: from, To: to,
	})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=transactions.csv")
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"id", "date", "category", "amount", "description"}); err != nil {
		return
	}
	for _, t := range resp.Transactions {
		if err := cw.Write([]string{t.Id, t.Date, t.Category,
			strconv.FormatFloat(t.Amount, 'f', 2, 64), t.Description}); err != nil {
			return
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return
	}
}

// POST /api/transactions/import  (Content-Type: text/csv)
func (h *Handlers) ImportCSV(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		httpx.WriteError(w, 400, "validation_failed", "cannot read body")
		return
	}
	resp, err := h.ledger.ImportCSV(r.Context(), &pb.ImportCSVRequest{
		UserId: middleware.UserID(r), CsvData: body,
	})
	if err != nil {
		mapGRPCErr(w, err)
		return
	}
	httpx.WriteJSON(w, 200, map[string]any{
		"imported": resp.Imported,
		"errors":   resp.Errors,
	})
}
