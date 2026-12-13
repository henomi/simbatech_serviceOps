package handler

import (
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
	"github.com/henomi/simbatech-serviceOps.git/internal/middleware"
	"github.com/henomi/simbatech-serviceOps.git/internal/service"
)

const refreshCookieName = "refresh_token"

type AuthHandler struct {
	authSvc         *service.AuthService
	logger          *slog.Logger
	refreshTokenTTL time.Duration
	cookieSecure    bool
}

func NewAuthHandler(authSvc *service.AuthService, logger *slog.Logger, refreshTokenTTL time.Duration, cookieSecure bool) *AuthHandler {
	return &AuthHandler{
		authSvc:         authSvc,
		logger:          logger,
		refreshTokenTTL: refreshTokenTTL,
		cookieSecure:    cookieSecure,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	res, err := h.authSvc.Register(r.Context(), req)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusAccepted, res)
}

func (h *AuthHandler) VerifyRegistration(w http.ResponseWriter, r *http.Request) {
	var req domain.VerifyRegistrationRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}
	res, err := h.authSvc.VerifyRegistration(r.Context(), req, extractSessionMeta(r))
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	h.setRefreshCookie(w, res.Tokens.RefreshToken)
	writeJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	res, err := h.authSvc.Login(r.Context(), req, extractSessionMeta(r))
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	h.setRefreshCookie(w, res.Tokens.RefreshToken)
	writeJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req domain.LogoutRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	refreshToken := h.resolveRefreshToken(r, req.RefreshToken)
	if err := h.authSvc.Logout(r.Context(), refreshToken); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	h.clearRefreshCookie(w)
	writeJSON(w, http.StatusOK, domain.MessageResponse{Message: "logged out successfully"})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	refreshToken := h.resolveRefreshToken(r, req.RefreshToken)
	res, err := h.authSvc.Refresh(r.Context(), refreshToken, extractSessionMeta(r))
	if err != nil {
		h.clearRefreshCookie(w)
		writeServiceError(w, h.logger, err)
		return
	}

	h.setRefreshCookie(w, res.Tokens.RefreshToken)
	writeJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}

	res, err := h.authSvc.Me(r.Context(), claims.UserID)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req domain.ForgotPasswordRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	if err := h.authSvc.ForgotPassword(r.Context(), req); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, domain.MessageResponse{
		Message: "if an account with that email exists, a password reset instruction has been sent",
	})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req domain.ResetPasswordRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	if err := h.authSvc.ResetPassword(r.Context(), req); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	h.clearRefreshCookie(w)
	writeJSON(w, http.StatusOK, domain.MessageResponse{Message: "password has been reset successfully"})
}

func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}

	var req domain.ChangePasswordRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON request body", nil)
		return
	}

	if err := h.authSvc.ChangePassword(r.Context(), claims.UserID, req); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}

	h.clearRefreshCookie(w)
	writeJSON(w, http.StatusOK, domain.MessageResponse{Message: "password changed successfully"})
}

func (h *AuthHandler) resolveRefreshToken(r *http.Request, bodyToken string) string {
	if strings.TrimSpace(bodyToken) != "" {
		return bodyToken
	}
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		return cookie.Value
	}
	return ""
}

func (h *AuthHandler) setRefreshCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.refreshTokenTTL.Seconds()),
	})
}

func (h *AuthHandler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func extractSessionMeta(r *http.Request) service.SessionMetadata {
	ip := r.Header.Get("X-Forwarded-For")
	if ip != "" {
		ip = strings.TrimSpace(strings.Split(ip, ",")[0])
	} else {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			ip = host
		} else {
			ip = r.RemoteAddr
		}
	}
	return service.SessionMetadata{
		UserAgent: r.UserAgent(),
		IPAddress: ip,
	}
}
