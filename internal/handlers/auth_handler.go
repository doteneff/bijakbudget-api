package handlers

import (
	"net/http"

	"github.com/doteneff/bijakbudget-api/internal/services"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct{ service *services.AuthService }

func NewAuthHandler(service *services.AuthService) *AuthHandler { return &AuthHandler{service} }

type authBody struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	IDToken  string `json:"idToken"`
	MFAToken string `json:"mfaToken"`
	Code     string `json:"code"`
}

func (h *AuthHandler) RequestRegisterCode(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		reply(c, http.StatusNoContent, nil, h.service.RequestRegisterCode(b.Email))
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		res, err := h.service.Register(b.Name, b.Email, b.Password, b.Code)
		reply(c, http.StatusCreated, res, err)
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		res, err := h.service.Login(b.Email, b.Password)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AuthHandler) Google(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		res, err := h.service.LoginGoogle(c.Request.Context(), b.IDToken)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AuthHandler) Firebase(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		res, err := h.service.LoginFirebase(c.Request.Context(), b.IDToken)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AuthHandler) RequestCode(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		reply(c, http.StatusNoContent, nil, h.service.RequestEmailCode(b.Email))
	}
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		res, err := h.service.ResetPassword(b.Email, b.Code, b.Password)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AuthHandler) VerifyMFA(c *gin.Context) {
	var b authBody
	if bind(c, &b) {
		res, err := h.service.VerifyMFA(b.MFAToken, b.Code)
		reply(c, http.StatusOK, res, err)
	}
}
