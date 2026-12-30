package handlers

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/middleware"
	"github.com/doteneff/bijakbudget-api/internal/services"
	"github.com/doteneff/bijakbudget-api/internal/storage"
	"github.com/gin-gonic/gin"
)

const avatarPath = "/uploads/"

type AccountHandler struct {
	account *services.AccountService
	family  *services.FamilyService
	store   storage.Store
}

func NewAccountHandler(account *services.AccountService, family *services.FamilyService, store storage.Store) *AccountHandler {
	return &AccountHandler{account, family, store}
}

type accountBody struct {
	Code            string `json:"code"`
	Name            string `json:"name"`
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (h *AccountHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, middleware.CurrentUser(c))
}

func (h *AccountHandler) UpdateProfile(c *gin.Context) {
	var in services.ProfileInput
	if bind(c, &in) {
		user, err := h.account.UpdateProfile(middleware.CurrentUser(c), in)
		reply(c, http.StatusOK, user, err)
	}
}

func (h *AccountHandler) UploadAvatar(c *gin.Context) {
	key, ok := storeImage(c, h.store, "avatar", "avatars", 2)
	if !ok {
		return
	}
	url := avatarPath + key
	old := middleware.CurrentUser(c).AvatarURL
	user, err := h.account.SetAvatar(middleware.CurrentUser(c), &url)
	if err == nil {
		h.removeAvatar(c, old)
	}
	reply(c, http.StatusOK, user, err)
}

// ServeAvatar is public: avatar names are random and shown to the whole family.
func (h *AccountHandler) ServeAvatar(c *gin.Context) {
	serveImage(c, h.store, "avatars/"+filepath.Base(c.Param("name")), "public, max-age=86400")
}

func (h *AccountHandler) DeleteAvatar(c *gin.Context) {
	old := middleware.CurrentUser(c).AvatarURL
	user, err := h.account.SetAvatar(middleware.CurrentUser(c), nil)
	if err == nil {
		h.removeAvatar(c, old)
	}
	reply(c, http.StatusOK, user, err)
}

func (h *AccountHandler) removeAvatar(c *gin.Context, url *string) {
	if url != nil && strings.HasPrefix(*url, avatarPath+"avatars/") {
		removeImage(c, h.store, "avatars/"+filepath.Base(*url))
	}
}

func (h *AccountHandler) SetPassword(c *gin.Context) {
	var b accountBody
	if bind(c, &b) {
		res, err := h.account.SetPassword(middleware.CurrentUser(c), b.CurrentPassword, b.NewPassword)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AccountHandler) SetupTOTP(c *gin.Context) {
	res, err := h.account.SetupTOTP(middleware.CurrentUser(c))
	reply(c, http.StatusOK, res, err)
}

func (h *AccountHandler) EnableTOTP(c *gin.Context) {
	var b accountBody
	if bind(c, &b) {
		res, err := h.account.EnableTOTP(middleware.CurrentUser(c), b.Code)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AccountHandler) DisableTOTP(c *gin.Context) {
	var b accountBody
	if bind(c, &b) {
		res, err := h.account.DisableTOTP(middleware.CurrentUser(c), b.Code)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *AccountHandler) Family(c *gin.Context) {
	family, err := h.family.Get(middleware.CurrentUser(c))
	reply(c, http.StatusOK, gin.H{"family": family}, err)
}

func (h *AccountHandler) CreateFamily(c *gin.Context) {
	var b accountBody
	if bind(c, &b) {
		family, err := h.family.Create(middleware.CurrentUser(c), b.Name)
		reply(c, http.StatusCreated, gin.H{"family": family}, err)
	}
}

func (h *AccountHandler) JoinFamily(c *gin.Context) {
	var b accountBody
	if bind(c, &b) {
		family, err := h.family.Join(middleware.CurrentUser(c), b.Code)
		reply(c, http.StatusOK, gin.H{"family": family}, err)
	}
}

func (h *AccountHandler) LeaveFamily(c *gin.Context) {
	reply(c, http.StatusNoContent, nil, h.family.Leave(middleware.CurrentUser(c)))
}

func (h *AccountHandler) RemoveMember(c *gin.Context) {
	if id, ok := idParam(c); ok {
		family, err := h.family.RemoveMember(middleware.CurrentUser(c), id)
		reply(c, http.StatusOK, gin.H{"family": family}, err)
	}
}

func (h *AccountHandler) RotateInviteCode(c *gin.Context) {
	family, err := h.family.RotateCode(middleware.CurrentUser(c))
	reply(c, http.StatusOK, gin.H{"family": family}, err)
}
