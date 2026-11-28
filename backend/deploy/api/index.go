// Vercel Serverless entry for the GoCart API.
// Vercel invokes Handler for every request (rewrites route everything to
// /api/index). The gin engine is built once per lambda instance.
package main

import (
	"net/http"
	"sync"

	"github.com/dulizhan/gocart/internal/bootstrap"
	"github.com/gin-gonic/gin"
)

var (
	once    sync.Once
	engine  *gin.Engine
	initErr error
)

func getEngine() (*gin.Engine, error) {
	once.Do(func() {
		engine, _, initErr = bootstrap.Build(bootstrap.Options{
			ReleaseMode: true,
			RunSeed:     true,
			SkipUploads: true,
		})
	})
	return engine, initErr
}

// Handler is the Vercel serverless entrypoint.
func Handler(w http.ResponseWriter, r *http.Request) {
	e, err := getEngine()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("init error: " + err.Error()))
		return
	}
	e.ServeHTTP(w, r)
}
