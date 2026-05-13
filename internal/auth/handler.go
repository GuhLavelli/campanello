package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/GuhLavelli/campanello/internal/httpx"
)

var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_payload", "JSON malformado")
		return
	}

	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_payload", "email e password são obrigatórios")
		return
	}
	if !emailRegex.MatchString(email) {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_payload", "formato de email inválido")
		return
	}

	token, err := h.svc.Login(r.Context(), email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "email ou senha inválidos")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "falha ao processar login")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, loginResponse{Token: token})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "contexto sem usuário autenticado")
		return
	}

	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_payload", "JSON malformado")
		return
	}
	if req.CurrentPassword == "" || req.NewPassword == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_payload", "current_password e new_password são obrigatórios")
		return
	}

	err := h.svc.ChangePassword(r.Context(), user.ID, req.CurrentPassword, req.NewPassword)
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusNoContent, nil)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "senha atual incorreta")
	case errors.Is(err, ErrWeakPassword):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "weak_password", "nova senha deve ter entre 8 e 72 caracteres")
	case errors.Is(err, ErrSamePassword):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "weak_password", "nova senha não pode ser igual à atual")
	case errors.Is(err, ErrUserNotFound):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "usuário não existe mais")
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "falha ao trocar senha")
	}
}
