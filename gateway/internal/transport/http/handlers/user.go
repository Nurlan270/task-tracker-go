package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	ctxlib "github.com/Nurlan270/task-tracker-go/gateway/internal/context"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/entity"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) User(c *gin.Context) {
	user := c.MustGet(ctxlib.UserCtxKey).(*entity.User)

	c.JSON(http.StatusOK, user)
}
