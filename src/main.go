package main

import (
	"errors"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/golang/glog"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/alerting"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/cache"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/daemon"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/http"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/next"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/sourcemap"
)

var applicationName string
var buildMode string
var commitSha string

// Pre-setup, runs before main.
func init() {
	flags.SetupFlags(applicationName, buildMode, commitSha)
}

// Main entrypoint.
func main() {
	if *flags.HelpFlag {
		flag.Usage()

		return
	}

	http.Setup()
	cache.Setup()
	sourcemap.SetupOutput()
	alerting.Setup()

	if *flags.Pulse {
		err := daemon.DoWork()
		cache.Close()
		if err != nil {
			if errors.Is(err, next.CachedBuildIdIsSameError) {
				os.Exit(2) // Exit with code 2 to indicate that the build ID is the same and no work was done.
			} else {
				glog.Fatalf("Error during work: %v", err)
			}
		}

		return
	}

	// Wait for a signal to quit
	daemon.CloseSignal = make(chan os.Signal, 1)

	// We want to catch ALL signals to quit
	signal.Notify(daemon.CloseSignal, syscall.SIGABRT, syscall.SIGINT, syscall.SIGTERM)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		daemon.RunUntilStopped(stop)
	}()
	defer func() {
		sig := <-daemon.CloseSignal

		close(stop)
		<-done
		cache.Close()
		glog.Flush()

		close(daemon.CloseSignal)

		glog.Warningf("Received signal %s, exiting\n", sig)

		os.Exit(0)
	}()
}
