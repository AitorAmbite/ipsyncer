package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/config"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"github.com/AitorAmbite/ipsyncer/internal/syncer"
	"github.com/AitorAmbite/ipsyncer/internal/web"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Getenv, net.Listen); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, listen func(string, string) (net.Listener, error)) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	db, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("abrir la base de datos: %w", err)
	}
	defer db.Close()
	if err := store.EnsureAdmin(ctx, db, cfg.AdminPassword); err != nil {
		return fmt.Errorf("inicializar la cuenta admin: %w", err)
	}
	listener, err := listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("escuchar HTTP: %w", err)
	}
	defer listener.Close()

	client := cloudflare.New()
	sync := syncer.New(db, client, cfg.CloudflareKey)
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		sync.Run(workerCtx)
	}()
	defer func() {
		stopWorker()
		<-workerDone
	}()

	server := &http.Server{
		Handler: web.New(cfg, db, client, sync), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 16 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		<-done
	}
	return nil
}
