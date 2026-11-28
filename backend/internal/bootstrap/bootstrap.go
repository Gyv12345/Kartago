// Package bootstrap assembles the whole application (config → db →
// seed → routes) so both the long-running server and the Vercel
// serverless entry reuse the same wiring.
package bootstrap

import (
	"github.com/dulizhan/gocart/internal/api"
	"github.com/dulizhan/gocart/internal/config"
	"github.com/dulizhan/gocart/internal/database"
	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/gin-gonic/gin"
)

// Options controls bootstrap behaviour per environment.
type Options struct {
	ReleaseMode bool // gin release mode
	RunSeed     bool // run first-time seed check (cheap)
	SkipUploads bool // skip registering local /uploads (Supabase mode)
	SkipMigrate bool // skip AutoMigrate (serverless cold starts)
}

// Build wires everything and returns the ready engine.
func Build(opts Options) (*gin.Engine, config.Config, error) {
	cfg := config.Load()
	if opts.ReleaseMode || cfg.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	open := database.Connect
	if opts.SkipMigrate {
		open = database.Open
	}
	db, err := open(cfg)
	if err != nil {
		return nil, cfg, err
	}
	if opts.RunSeed {
		if err := database.Seed(db); err != nil {
			return nil, cfg, err
		}
	}

	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORSMiddleware())

	if !opts.SkipUploads {
		r.Static("/uploads", cfg.UploadDir)
	}

	api.Register(r, db, cfg)
	return r, cfg, nil
}
