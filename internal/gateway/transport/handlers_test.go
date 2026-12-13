package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"

	pb "finapp/gen/ledger/v1"
	"finapp/internal/shared/jwtx"
)

type fakeClient struct{}

func (f *fakeClient) CreateBudget(context.Context, *pb.CreateBudgetRequest, ...grpc.CallOption) (*pb.CreateBudgetResponse, error) {
	return &pb.CreateBudgetResponse{Budget: &pb.Budget{Id: "1"}}, nil
}
func (f *fakeClient) ListBudgets(context.Context, *pb.ListBudgetsRequest, ...grpc.CallOption) (*pb.ListBudgetsResponse, error) {
	return &pb.ListBudgetsResponse{}, nil
}
func (f *fakeClient) CreateTransaction(context.Context, *pb.CreateTransactionRequest, ...grpc.CallOption) (*pb.CreateTransactionResponse, error) {
	return &pb.CreateTransactionResponse{}, nil
}
func (f *fakeClient) ListTransactions(context.Context, *pb.ListTransactionsRequest, ...grpc.CallOption) (*pb.ListTransactionsResponse, error) {
	return &pb.ListTransactionsResponse{}, nil
}
func (f *fakeClient) ReportSummary(context.Context, *pb.ReportSummaryRequest, ...grpc.CallOption) (*pb.ReportSummaryResponse, error) {
	return &pb.ReportSummaryResponse{CacheHit: false}, nil
}
func (f *fakeClient) ImportCSV(context.Context, *pb.ImportCSVRequest, ...grpc.CallOption) (*pb.ImportCSVResponse, error) {
	return &pb.ImportCSVResponse{Imported: 0}, nil
}

const secret = "test-secret"

func TestCreateBudget_ValidationAndAuth(t *testing.T) {
	router := NewRouter(NewHandlers(&fakeClient{}), secret, "http://127.0.0.1:0")

	// Без токена
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/budgets", strings.NewReader(`{}`))
	router.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("want 401, got %d", w.Code)
	}

	// С токеном, но с битым JSON
	tok, _ := jwtx.Issue(secret, "user-1", 3600e9)
	r = httptest.NewRequest(http.MethodPost, "/api/budgets", strings.NewReader(`not-json`))
	r.Header.Set("Authorization", "Bearer "+tok)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("unified error format expected, got %s", w.Body.String())
	}

	// Валидный запрос
	r = httptest.NewRequest(http.MethodPost, "/api/budgets",
		strings.NewReader(`{"category":"food","limit":100,"period":"2024-06"}`))
	r.Header.Set("Authorization", "Bearer "+tok)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("want 201, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestPing(t *testing.T) {
	router := NewRouter(NewHandlers(&fakeClient{}), secret, "http://127.0.0.1:0")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if w.Code != 200 {
		t.Fatalf("want 200, got %d", w.Code)
	}
}
