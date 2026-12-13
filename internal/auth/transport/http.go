package transport

import (
	"encoding/json"
	"net/http"

	"finapp/internal/auth/app"
	"finapp/internal/auth/domain"
	"finapp/internal/shared/httpx"
)

type AuthHTTP struct{ svc *app.Service }

func NewAuthHTTP(s *app.Service) *AuthHTTP { return &AuthHTTP{svc: s} }

type creds struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHTTP) Register(w http.ResponseWriter, r *http.Request) {
	var c creds
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		httpx.WriteError(w, 400, "validation_failed", "invalid JSON body")
		return
	}
	tok, err := h.svc.Register(r.Context(), c.Email, c.Password)
	if err != nil {
		switch err {
		case domain.ErrEmailTaken:
			httpx.WriteError(w, 409, "email_taken", err.Error())
		case domain.ErrValidation:
			httpx.WriteError(w, 400, "validation_failed", "invalid email or password (min 6)")
		default:
			httpx.WriteError(w, 500, "internal", "internal error")
		}
		return
	}
	httpx.WriteJSON(w, 201, map[string]string{"token": tok})
}

func (h *AuthHTTP) Login(w http.ResponseWriter, r *http.Request) {
	var c creds
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		httpx.WriteError(w, 400, "validation_failed", "invalid JSON body")
		return
	}
	tok, err := h.svc.Login(r.Context(), c.Email, c.Password)
	if err != nil {
		httpx.WriteError(w, 401, "unauthorized", "invalid credentials")
		return
	}
	httpx.WriteJSON(w, 200, map[string]string{"token": tok})
}
