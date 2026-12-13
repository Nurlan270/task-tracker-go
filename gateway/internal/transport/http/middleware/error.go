package middleware

import (
	"net/http"

	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	httpadapter "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http/adapter"
)

func ErrorHandler() gin.HandlerFunc {
	log := logger.Get().SetOp("http.middleware.error.ErrorHandler")

	return func(c *gin.Context) {
		c.Next() //	Process the request first

		ctx := c.Request.Context()
		if ctx != nil && ctx.Err() != nil {
			//	If request context has an error - don't write anything into response
			log.Warn(
				"Request context has an error. Nothing will be written to response",
				zap.Error(ctx.Err()),
			)

			return
		}

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		//	Check whether the response was already written
		if c.Writer.Written() {
			log.Warn(
				"Cannot write error to response: response already written",
				zap.NamedError("error to be written", err),
			)

			return
		}

		resp := httpadapter.ToHTTP(err)

		if resp.StatusCode >= http.StatusInternalServerError {
			log.Error("Request failed with 5xx error code", zap.Error(err))
		}

		c.AbortWithStatusJSON(resp.StatusCode, resp)
	}
}
