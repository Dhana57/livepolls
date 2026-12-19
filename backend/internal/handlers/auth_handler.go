package handlers

import (
	"context"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"

	"live-polling-tool/internal/config"
	"live-polling-tool/internal/middleware"
	"live-polling-tool/internal/models"
)

type AuthHandler struct{ App *config.App }

func dbCtx(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 8*time.Second)
}

func fail(c *gin.Context, code int, msg string) {
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&req) != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if len(req.Name) < 2 {
		fail(c, http.StatusBadRequest, "name must be at least 2 characters")
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		fail(c, http.StatusBadRequest, "enter a valid email address")
		return
	}
	if len(req.Password) < 6 {
		fail(c, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, http.StatusInternalServerError, "could not create account")
		return
	}
	user := models.User{ID: bson.NewObjectID(), Name: req.Name, Email: req.Email, PasswordHash: string(hash), CreatedAt: time.Now().UTC()}
	ctx, cancel := dbCtx(c)
	defer cancel()
	if _, err := h.App.Users().InsertOne(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			fail(c, http.StatusConflict, "an account with this email already exists")
			return
		}
		fail(c, http.StatusInternalServerError, "could not create account")
		return
	}
	h.respond(c, http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&req) != nil {
		fail(c, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	var user models.User
	err := h.App.Users().FindOne(ctx, bson.M{"email": strings.ToLower(strings.TrimSpace(req.Email))}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		fail(c, http.StatusUnauthorized, "incorrect email or password")
		return
	}
	h.respond(c, http.StatusOK, user)
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	oid, err := bson.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		fail(c, http.StatusUnauthorized, "invalid session")
		return
	}
	ctx, cancel := dbCtx(c)
	defer cancel()
	var user models.User
	if err := h.App.Users().FindOne(ctx, bson.M{"_id": oid}).Decode(&user); err != nil {
		fail(c, http.StatusUnauthorized, "account no longer exists")
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *AuthHandler) respond(c *gin.Context, status int, user models.User) {
	token, err := middleware.GenerateToken(h.App.Cfg.JWTSecret, user.ID.Hex())
	if err != nil {
		fail(c, http.StatusInternalServerError, "could not sign in")
		return
	}
	c.JSON(status, gin.H{"token": token, "user": user})
}
