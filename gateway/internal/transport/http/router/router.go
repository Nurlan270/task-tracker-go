package router

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/response"
	errs "github.com/Nurlan270/task-tracker-go/gateway/internal/errors"
	httplib "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http/handlers"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http/message"
	"github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http/middleware"
)

type Router struct {
	cfg httplib.Config

	*gin.Engine

	//	Middlewares
	authMW    *middleware.AuthMiddleware
	limiterMW *middleware.RateLimiterMiddleware

	//	Handlers
	userH *handlers.UserHandler
	authH *handlers.AuthHandler
	taskH *handlers.TaskHandler
}

func New(
	cfg httplib.Config,
	r *gin.Engine,
	authMW *middleware.AuthMiddleware,
	limiterMW *middleware.RateLimiterMiddleware,
	userH *handlers.UserHandler,
	authH *handlers.AuthHandler,
	taskH *handlers.TaskHandler,
) *Router {
	return &Router{
		cfg:       cfg,
		Engine:    r,
		authMW:    authMW,
		limiterMW: limiterMW,
		userH:     userH,
		authH:     authH,
		taskH:     taskH,
	}
}

func (r *Router) InitRouter() {
	//	Setup router
	r.setupProxy()
	r.setGlobalMiddlewares()

	//	Enable 405 handling
	r.HandleMethodNotAllowed = true

	//	Custom 404 handling
	r.NoRoute(func(c *gin.Context) {
		httplib.AbortWithErr(c, errs.NewNotFound())
	})

	//	Custom 405 handling
	r.NoMethod(func(c *gin.Context) {
		c.AbortWithStatusJSON(
			http.StatusMethodNotAllowed,
			response.New(message.ErrMethodNotAllowed),
		)
	})

	//	Register HTTP routes
	r.registerRoutes()
}

func (r *Router) setupProxy() {
	//	Proxy
	r.ForwardedByClientIP = true
	r.RemoteIPHeaders = []string{
		"X-Forwarded-For", "X-Real-IP",
	}

	err := r.SetTrustedProxies(r.cfg.TrustedProxies)
	if err != nil {
		panic(fmt.Sprintf("SetTrustedProxies error: %v", err))
	}
}

func (r *Router) setGlobalMiddlewares() {
	//	Global middlewares
	r.Use(
		middleware.Logger(),
		middleware.ErrorHandler(),
		middleware.SecurityHeaders(r.cfg.TrustedHosts),
		gin.CustomRecovery(middleware.Recover),
	)
}

func (r *Router) registerRoutes() {
	//	API v1 Routes
	apiV1 := r.Group("/api/v1")

	r.registerUserV1Routes(apiV1)
	r.registerAuthV1Routes(apiV1)
	r.registerTaskV1Routes(apiV1)
}

func (r *Router) registerAuthV1Routes(v1 *gin.RouterGroup) {
	//	Auth v1 Routes
	auth := v1.Group("/auth")

	//	Guested routes (unauthorized access)
	guested := auth.Group(
		"/",
		r.authMW.RequireGuest(),
		//	Rate limit: 20 reqs/min
		r.limiterMW.Limit(middleware.GroupKey("guest"), 20, 20, time.Minute),
	)
	guested.POST("register", r.authH.Register)
	guested.POST("login", r.authH.Login)

	//	Semi-authorized routes (need valid refresh token)
	semiAuth := auth.Group("/",
		//	Rate limit: 10 reqs/min
		r.limiterMW.Limit(middleware.GroupKey("semiAuth"), 10, 10, time.Minute),
	)
	semiAuth.POST("logout", r.authH.Logout)
	semiAuth.POST("refresh", r.authH.Refresh)
}

func (r *Router) registerUserV1Routes(v1 *gin.RouterGroup) {
	//	User v1 Routes (authorized access only)
	user := v1.Group("/user", r.authMW.RequireAuth())

	user.GET("/",
		//	Rate limit: 100 reqs every 3 minutes
		r.limiterMW.Limit(middleware.GroupKey("user"), 100, 100, 3*time.Minute),
		r.userH.User,
	)
}

func (r *Router) registerTaskV1Routes(v1 *gin.RouterGroup) {
	//	Task v1 Routes (authorized access only)
	task := v1.Group("/tasks",
		r.authMW.RequireAuth(),
		//	Rate limit: 100 reqs every 5 minutes
		r.limiterMW.Limit(middleware.GroupKey("tasks"), 100, 100, 5*time.Minute),
	)

	task.GET("/", r.taskH.List)
	task.POST("/", r.taskH.Create)
	task.PATCH("/:id", r.taskH.Update)
	task.DELETE("/:id", r.taskH.MoveToTrash)
	task.DELETE("/", r.taskH.DeletePermanently)
	task.PATCH("/:id/restore", r.taskH.RestoreFromTrash)
	task.PATCH("/:id/toggle-completion", r.taskH.ToggleCompletion)
}
