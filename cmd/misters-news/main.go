package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mistowest/misters-news/internal/app"
	"github.com/mistowest/misters-news/internal/config"
)

func main() {
	cfg,err:=config.Load(); if err!=nil { log.Fatal(err) }
	application,err:=app.New(cfg); if err!=nil { log.Fatal(err) }; defer application.Close()
	ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM); defer stop()
	if err:=application.Run(ctx); err!=nil && !errors.Is(err,context.Canceled) { log.Fatal(err) }
}
