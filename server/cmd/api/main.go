package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"conweb/internal/store"
)

func main() {
	r := gin.Default()
	r.SetTrustedProxies(nil)

	db, err := store.Open("conweb.db")
	if err != nil {
		log.Fatalf("Failed to initialize sqlite db: %v", err)
	}
	// we're running the api: ensure indexes are created for fastest GET. first requests may be a little slow still, let it warm up
	db.CreateIndexes(context.Background())

	// put everything on the /api route to more easily request/proxy/serve this from our client
	api := r.Group("/api")

	// consider setting up a createRoutes function or some other way of delegating routes so logic is more clean here running the api vs per-route logic
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	api.GET("/roots", func(c *gin.Context) {
		queryRoots(c, db)
	})

	r.Run(":5000")
}

// for now basic json response, but consider streaming as apache arrow format and loading directly into duckdb-wasm
func queryRoots(c *gin.Context, s *store.Store) {
	var opts store.RootQueryOptions

	// Automatically maps URL params like ?min_period=2&limit=25 into the opts struct
	if err := c.ShouldBindQuery(&opts); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters: " + err.Error()})
		return
	}

	roots, err := s.QueryRoots(c.Request.Context(), opts)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query roots"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": roots,
	})
}
