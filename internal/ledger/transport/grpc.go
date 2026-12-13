package transport

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "finapp/gen/ledger/v1"
	"finapp/internal/ledger/app"
	"finapp/internal/ledger/domain"
)

type LedgerServer struct {
	pb.UnimplementedLedgerServiceServer
	txSvc     *app.TransactionService
	budgetSvc *app.BudgetService
	reportSvc *app.ReportService
}

func NewLedgerServer(t *app.TransactionService, b *app.BudgetService, r *app.ReportService) *LedgerServer {
	return &LedgerServer{txSvc: t, budgetSvc: b, reportSvc: r}
}

// --- mapping ошибок ---
func mapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrBudgetExceeded):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func (s *LedgerServer) CreateBudget(ctx context.Context, r *pb.CreateBudgetRequest) (*pb.CreateBudgetResponse, error) {
	b, err := s.budgetSvc.Upsert(ctx, domain.Budget{
		UserID: r.UserId, Category: r.Category, Limit: r.Limit, Period: r.Period,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.CreateBudgetResponse{Budget: &pb.Budget{
		Id: b.ID, Category: b.Category, Limit: b.Limit, Period: b.Period,
	}}, nil
}

func (s *LedgerServer) ListBudgets(ctx context.Context, r *pb.ListBudgetsRequest) (*pb.ListBudgetsResponse, error) {
	bs, err := s.budgetSvc.List(ctx, r.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*pb.Budget, 0, len(bs))
	for _, b := range bs {
		out = append(out, &pb.Budget{Id: b.ID, Category: b.Category, Limit: b.Limit, Period: b.Period})
	}
	return &pb.ListBudgetsResponse{Budgets: out}, nil
}

func (s *LedgerServer) CreateTransaction(ctx context.Context, r *pb.CreateTransactionRequest) (*pb.CreateTransactionResponse, error) {
	d, err := time.Parse("2006-01-02", r.Date)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "bad date")
	}
	tx, err := s.txSvc.Create(ctx, domain.Transaction{
		UserID: r.UserId, Amount: r.Amount, Category: r.Category, Description: r.Description, Date: d,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.CreateTransactionResponse{Transaction: toPB(tx)}, nil
}

func (s *LedgerServer) ListTransactions(ctx context.Context, r *pb.ListTransactionsRequest) (*pb.ListTransactionsResponse, error) {
	from, err := time.Parse("2006-01-02", r.From)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "bad from")
	}
	to, err := time.Parse("2006-01-02", r.To)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "bad to")
	}
	ts, err := s.txSvc.List(ctx, r.UserId, from, to)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*pb.Transaction, 0, len(ts))
	for _, t := range ts {
		out = append(out, toPB(t))
	}
	return &pb.ListTransactionsResponse{Transactions: out}, nil
}

func (s *LedgerServer) ReportSummary(ctx context.Context, r *pb.ReportSummaryRequest) (*pb.ReportSummaryResponse, error) {
	rs, err := s.reportSvc.Summary(ctx, r.UserId, r.From, r.To)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*pb.CategoryTotal, 0, len(rs.Categories))
	for _, c := range rs.Categories {
		out = append(out, &pb.CategoryTotal{
			Category: c.Category, Total: c.Total,
			BudgetLimit: c.BudgetLimit, BudgetPercent: c.BudgetPercent,
		})
	}
	return &pb.ReportSummaryResponse{
		Categories: out, Total: rs.Total, From: rs.From, To: rs.To, CacheHit: rs.CacheHit,
	}, nil
}

func (s *LedgerServer) ImportCSV(ctx context.Context, r *pb.ImportCSVRequest) (*pb.ImportCSVResponse, error) {
	reader := csv.NewReader(bytes.NewReader(r.CsvData))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "cannot read header")
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.TrimSpace(h)] = i
	}
	for _, req := range []string{"amount", "category", "date"} {
		if _, ok := idx[req]; !ok {
			return nil, status.Errorf(codes.InvalidArgument, "missing column %s", req)
		}
	}

	var imported int32
	var errs []*pb.ImportCSVError
	row := 1
	for {
		rec, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		row++
		if err != nil {
			errs = append(errs, &pb.ImportCSVError{Row: int32(row), Message: err.Error()})
			continue
		}
		if len(rec) != len(header) {
			errs = append(errs, &pb.ImportCSVError{Row: int32(row), Message: "wrong number of columns"})
			continue
		}
		amount, err := strconv.ParseFloat(rec[idx["amount"]], 64)
		if err != nil {
			errs = append(errs, &pb.ImportCSVError{Row: int32(row), Message: "bad amount"})
			continue
		}
		desc := ""
		if i, ok := idx["description"]; ok {
			desc = rec[i]
		}
		d, err := time.Parse("2006-01-02", rec[idx["date"]])
		if err != nil {
			errs = append(errs, &pb.ImportCSVError{Row: int32(row), Message: "bad date (YYYY-MM-DD)"})
			continue
		}
		_, err = s.txSvc.Create(ctx, domain.Transaction{
			UserID: r.UserId, Amount: amount,
			Category: rec[idx["category"]], Description: desc, Date: d,
		})
		if err != nil {
			errs = append(errs, &pb.ImportCSVError{Row: int32(row), Message: err.Error()})
			continue
		}
		imported++
	}
	return &pb.ImportCSVResponse{Imported: imported, Errors: errs}, nil
}

func toPB(t domain.Transaction) *pb.Transaction {
	return &pb.Transaction{
		Id: t.ID, Amount: t.Amount, Category: t.Category,
		Description: t.Description, Date: t.Date.Format("2006-01-02"),
	}
}
