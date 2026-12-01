package main

import (
	"context"
	"io"
	"log"
	"path/filepath"
	"time"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/service"
	"github.com/acikyer/firca/host/internal/store"
)

const sweepInterval = time.Hour

func serve(stdin io.Reader, stdout, stderr io.Writer, dataDir string) error {
	logger := log.New(stderr, "firca-host: ", log.LstdFlags)
	st, err := store.Open(filepath.Join(dataDir, "firca"), nil, logger)
	if err != nil {
		return err
	}
	if _, err := st.Sweep(); err != nil {
		logger.Printf("initial sweep failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.RunSweeper(ctx, sweepInterval, logger)
	return protocol.Serve(stdin, stdout, service.New(st, herdr.NewClient(herdr.NewExecRunner()), version).Handle)
}
