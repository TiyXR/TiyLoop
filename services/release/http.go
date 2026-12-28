package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type storage interface {
	read(context.Context, key) (write, error)
	apply(context.Context, change) (write, bool, error)
}

const resource = "/internal/release/v1/products/:productId/lines/:line/writes/:operationId"

// Mounted only behind the Task-specific mutual TLS listener.
func handler(s storage) http.Handler {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
	})
	handle := func(c *gin.Context) {
		k := key{c.Param("productId"), c.Param("line"), c.Param("operationId")}
		if !k.valid() {
			c.JSON(400, problem{Code: "invalid_request"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		var row write
		var created bool
		var err error
		if c.Request.Method == http.MethodGet {
			row, err = s.read(ctx, k)
		} else {
			cmd := change{key: k}
			if c.Request.Method == http.MethodPut {
				if !decode(c, &cmd.claim) || !cmd.claim.valid() {
					c.JSON(400, problem{Code: "invalid_request"})
					return
				}
			} else {
				cmd.finish = &receipt{}
				if !decode(c, cmd.finish) || !id(cmd.finish.TaskID) || !id(cmd.finish.OperationID) {
					c.JSON(400, problem{Code: "invalid_request"})
					return
				}
				if !cmd.finish.confirmed() {
					c.JSON(409, problem{Code: "stop_unconfirmed"})
					return
				}
			}
			row, created, err = s.apply(ctx, cmd)
		}
		if err != nil {
			var p problem
			switch {
			case !errors.As(err, &p):
				c.JSON(503, problem{Code: "release_unavailable"})
			case p.Code == "line_not_found" || p.Code == "operation_not_found":
				c.JSON(404, p)
			default:
				c.JSON(409, p)
			}
			return
		}
		status := "held"
		if row.Finish != nil {
			status = "finished"
		} else if row.Active == nil || !*row.Active {
			c.JSON(503, problem{Code: "release_unavailable"})
			return
		}
		code := http.StatusOK
		if created {
			code = http.StatusCreated
		}
		c.JSON(code, struct {
			write
			Status string `json:"status"`
		}{row, status})
	}
	router.GET(resource, handle)
	router.PUT(resource, handle)
	router.POST(resource+"/finish", handle)
	return router
}

func decode(c *gin.Context, target any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 8192))
	dec.DisallowUnknownFields()
	return dec.Decode(target) == nil && dec.Decode(new(any)) == io.EOF
}
