package main

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/acikyer/firca/host/internal/herdr"
	"github.com/acikyer/firca/host/internal/protocol"
	"github.com/acikyer/firca/host/internal/service"
	"github.com/acikyer/firca/host/internal/store"
)

const (
	sweepInterval = time.Hour
	maxLogBytes   = 1 << 20
	logFileMode   = 0o600
	logDirMode    = 0o700
)

func openLogFile(root string) (*os.File, error) {
	if err := os.MkdirAll(root, logDirMode); err != nil { //nolint:gosec // root is inside the user's own config directory
		return nil, err
	}
	path := filepath.Join(root, "host.log")
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, err := os.Stat(path); err == nil && info.Size() >= maxLogBytes { //nolint:gosec // path is inside the user's own config directory
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	return os.OpenFile(path, flags, logFileMode) //nolint:gosec // path is inside the user's own config directory
}

func serve(stdin io.Reader, stdout, stderr io.Writer, dataDir string) error {
	root := filepath.Join(dataDir, "firca")
	logOut := stderr
	logFile, err := openLogFile(root)
	if err != nil {
		log.New(stderr, "firca-host: ", log.LstdFlags).Printf("open host.log failed: %v", err)
	} else {
		defer func() {
			if closeErr := logFile.Close(); closeErr != nil {
				log.New(stderr, "firca-host: ", log.LstdFlags).Printf("close host.log failed: %v", closeErr)
			}
		}()
		logOut = io.MultiWriter(stderr, logFile)
	}
	logger := log.New(logOut, "firca-host: ", log.LstdFlags)
	st, err := store.Open(root, nil, logger)
	if err != nil {
		return err
	}
	if _, err := st.Sweep(); err != nil {
		logger.Printf("initial sweep failed: %v", err)
	}
	runner := herdr.NewExecRunner()
	runner.Logger = logger
	logger.Printf("started version=%s herdr-app=%q hc=%q", version, runner.HerdrAppBin, runner.HCBin)
	ctx, cancel := context.WithCancel(context.Background())
	var background sync.WaitGroup
	// The background jobs write to host.log, so they must end before it is closed.
	defer func() {
		cancel()
		background.Wait()
	}()
	background.Go(func() { st.RunSweeper(ctx, sweepInterval, logger) })
	svc := service.New(st, herdr.NewClient(runner), version)
	background.Go(func() { svc.RunRemoteCleaner(ctx, sweepInterval, logger) })
	return protocol.Serve(stdin, stdout, svc.Handle)
}
