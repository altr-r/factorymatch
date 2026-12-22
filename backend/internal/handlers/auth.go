package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"

	"factorymatch/internal/auth"
	"factorymatch/internal/models"
)

// C.1 Registration and Login.
//
//	POST  /api/auth/register         register
//	POST  /api/auth/login            login
//	POST  /api/auth/logout           logout
//	GET   /api/auth/me               me
//	PATCH /api/auth/me               updateMe
//	GET   /api/auth/me/status        meStatus
//	POST  /api/auth/forgot-password  forgotPassword
//	POST  /api/auth/reset-password   resetPassword
//
// Rest of C.1: internal/auth (password hashing, JWT), middleware/auth.go
// (authentication and role checks), services/resend.go (reset email),
// db/bootstrap_admin.go (first admin). Routes: handlers.go.

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"` // buyer or manufacturer only
}

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// register creates a buyer or manufacturer account. Admin accounts are
// created by FactoryMatch, never self-registered.
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	var req registerRequest
	if !readJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	email, ok := normalizeEmail(req.Email)
	if req.Name == "" || !ok || !validPassword(req.Password) {
		writeError(w, http.StatusBadRequest, "name, a valid email and a password of at least 8 characters with a letter and a number are required")
		return
	}
	req.Email = email
	role := models.Role(req.Role)
	if role != models.RoleBuyer && role != models.RoleManufacturer {
		writeError(w, http.StatusBadRequest, "role must be buyer or manufacturer")
		return
	}
	var existing models.User
	if err := h.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		writeError(w, http.StatusConflict, "email already registered")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         role,
		Status:       models.StatusActive,
	}
	if err := h.DB.Create(&user).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	token, err := auth.Issue(user.ID, string(user.Role), user.TokenVersion, h.JWTSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusCreated, authResponse{Token: token, User: user})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// login signs a user in and returns a token.
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	var req loginRequest
	if !readJSON(w, r, &req) {
		return
	}
	email, ok := normalizeEmail(req.Email)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	var user models.User
	if err := h.DB.Where("email = ?", email).First(&user).Error; err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "account is not active")
		return
	}
	token, err := auth.Issue(user.ID, string(user.Role), user.TokenVersion, h.JWTSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, authResponse{Token: token, User: user})
}

// logout revokes every token issued to the signed-in user so far.
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	result := h.DB.Model(&models.User{}).
		Where("id = ?", user.ID).
		UpdateColumn("token_version", gorm.Expr("token_version + 1"))
	if result.Error != nil {
		writeError(w, http.StatusInternalServerError, "could not sign out")
		return
	}
	if result.RowsAffected == 0 {
		writeError(w, http.StatusUnauthorized, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "signed out"})
}

// me returns the signed-in user's account.
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// meStatus returns the account's registration details and current status.
func (h *Handler) meStatus(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":         user.ID,
		"name":       user.Name,
		"email":      user.Email,
		"role":       user.Role,
		"status":     user.Status,
		"created_at": user.CreatedAt,
	})
}

func validPassword(p string) bool {
	if len(p) < 8 {
		return false
	}
	hasLetter, hasDigit := false, false
	for _, c := range p {
		if unicode.IsLetter(c) {
			hasLetter = true
		}
		if unicode.IsDigit(c) {
			hasDigit = true
		}
	}
	return hasLetter && hasDigit
}

func normalizeEmail(value string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", false
	}
	return email, true
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}
type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}
type updateMeRequest struct {
	Name string `json:"name"`
}

func (h *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	var req forgotPasswordRequest
	if !readJSON(w, r, &req) {
		return
	}
	email, ok := normalizeEmail(req.Email)
	if ok {
		var user models.User
		if err := h.DB.Where("email = ? AND status = ?", email, models.StatusActive).First(&user).Error; err == nil {
			raw := make([]byte, 32)
			if _, err := rand.Read(raw); err == nil {
				token := hex.EncodeToString(raw)
				sum := sha256.Sum256([]byte(token))
				record := models.PasswordResetToken{UserID: user.ID, TokenHash: hex.EncodeToString(sum[:]), ExpiresAt: time.Now().Add(30 * time.Minute)}
				if err := h.DB.Create(&record).Error; err == nil && h.AwardMailer != nil {
					resetURL := strings.TrimRight(h.FrontendOrigin, "/") + "/reset-password?token=" + url.QueryEscape(token)
					_, _ = h.AwardMailer.SendPasswordReset(r.Context(), user.Email, resetURL)
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "If an active account exists for that email, a password reset link has been sent."})
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	var req resetPasswordRequest
	if !readJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Token) == "" || !validPassword(req.Password) {
		writeError(w, http.StatusBadRequest, "a valid reset token and a password of at least 8 characters with a letter and a number are required")
		return
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(req.Token)))
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var record models.PasswordResetToken
		if err := tx.Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", hex.EncodeToString(sum[:]), time.Now()).First(&record).Error; err != nil {
			return err
		}
		now := time.Now()
		if err := tx.Model(&record).Update("used_at", now).Error; err != nil {
			return err
		}
		return tx.Model(&models.User{}).Where("id = ? AND status = ?", record.UserID, models.StatusActive).Updates(map[string]any{"password_hash": hash, "token_version": gorm.Expr("token_version + 1")}).Error
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "reset link is invalid or expired")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "password reset"})
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req updateMeRequest
	if !readJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 120 {
		writeError(w, http.StatusBadRequest, "name is required and must be 120 characters or fewer")
		return
	}
	if err := h.DB.Model(&user).Update("name", req.Name).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update account")
		return
	}
	user.Name = req.Name
	writeJSON(w, http.StatusOK, user)
}
