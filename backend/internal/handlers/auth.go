package handlers

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode"

	"gorm.io/gorm"

	"factorymatch/internal/auth"
	"factorymatch/internal/models"
)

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
