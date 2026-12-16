package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	ctxlib "github.com/Nurlan270/task-tracker-go/gateway/internal/context"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/request"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/entity"
	errs "github.com/Nurlan270/task-tracker-go/gateway/internal/errors"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/service"
	grpcadapter "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/grpc/adapter"
	httplib "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http"
)

//fixme: currently if access token is expired or not set & there's refresh token,
// then if user try to login he will get new token pair, and the old one will not get revoked

type AuthMiddleware struct {
	userSvc *service.UserService
}

func NewAuthMiddleware(userSvc *service.UserService) *AuthMiddleware {
	return &AuthMiddleware{userSvc: userSvc}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		//	Fetch access token from cookie
		token, err := c.Cookie(httplib.AccessCookieName)
		if err != nil {
			//	Token does not exist, forbid access
			httplib.AbortWithErr(c, errs.NewUnauthenticated())
			return
		}

		//	Get user using access token
		resp, err := m.userSvc.GetUser(c.Request.Context(), &request.GetUser{
			AccessToken: token,
		})
		if err != nil {
			//	Access token is invalid, forbid access
			httplib.AbortWithErr(c, grpcadapter.FromGRPC(err))
			return
		}

		//	Set user into context
		c.Set(ctxlib.UserCtxKey, &entity.User{
			ID:    resp.User.ID,
			Name:  resp.User.Name,
			Email: resp.User.Email,
		})

		c.Next() //	Everything is ok, continue
	}
}

func (m *AuthMiddleware) RequireGuest() gin.HandlerFunc {
	return func(c *gin.Context) {
		//	Fetch access token from cookie
		token, err := c.Cookie(httplib.AccessCookieName)
		if err != nil || strings.TrimSpace(token) == "" {
			c.Next() // Token does not exist or empty, continue request
			return
		}

		//	Check whether the token is valid
		_, err = m.userSvc.GetUser(c.Request.Context(), &request.GetUser{
			AccessToken: token,
		})
		if err == nil {
			//	Token is valid, forbid access
			httplib.AbortWithErr(c, errs.NewPermissionDenied())
			return
		}

		//	Token is invalid, grant access
		c.Next()
	}
}
