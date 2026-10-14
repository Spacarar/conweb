package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"conweb/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := gin.Default()
	r.SetTrustedProxies(nil)

	db, err := store.Open("conweb.db")
	if err != nil {
		log.Fatalf("Failed to initialize sqlite db: %v", err)
	}
	defer db.Close()
	// we're running the api: ensure indexes are created for fastest GET. first requests may be a little slow still, let it warm up
	fmt.Println("Creating indexes. this takes a long time once the database gets big. maybe reconsider this logic")
	err = db.CreateIndexes(context.Background())
	if err != nil {
		log.Fatalf("Failed to create indexes in sqlite db: %v", err)
	}

	// put everything on the /api route to more easily request/proxy/serve this from our client
	api := r.Group("/api")

	// consider setting up a createRoutes function or some other way of delegating routes so logic is more clean here running the api vs per-route logic
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	api.GET("/roots", func(c *gin.Context) {
		queryRoots(c, db)
	})

	srv := &http.Server{
		Addr:    ":5000",
		Handler: r,
	}

	// Start the server in a separate goroutine
	go func() {
		log.Println("Listening on :5000")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server listen error: %v", err)
		}
	}()

	// Block until an interrupt signal is received
	<-ctx.Done()
	log.Println("Shutdown signal received, shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server forced to shutdown: %v", err)
	}

	log.Println("HTTP server stopped.")
}

// for now basic json response, but consider streaming as apache arrow format and loading directly into duckdb-wasm
func queryRoots(c *gin.Context, s *store.Store) {
	var opts store.RootQueryOptions

	// Automatically maps URL params like ?min_period=2&limit=25 into the opts struct
	if err := c.ShouldBindQuery(&opts); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters: " + err.Error()})
		return
	}

	resp, err := s.QueryRoots(c.Request.Context(), opts)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to query roots"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func queryRoot(c *gin.Context, s *store.Store) {
	resp, err := s.QueryRoot(c.Request.Context(), c.Param("hash"))
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to query root"})
		return
	}
	c.JSON(http.StatusOK, resp)
}
