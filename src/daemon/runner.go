package daemon

import (
	"time"

	"github.com/golang/glog"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

// Run runs the crawler in a loop.
func Run() {
	RunUntilStopped(nil)
}

// RunUntilStopped runs the crawler until stop is closed, finishing any ongoing crawl.
func RunUntilStopped(stop <-chan struct{}) {
	glog.Infof("Start work with %s interval.", *flags.Interval)

	for {
		select {
		case <-stop:
			return
		default:
		}

		err := DoWork()
		if err != nil {
			glog.Errorf("Error during work: %v", err)
		}

		timer := time.NewTimer(*flags.Interval)
		select {
		case <-stop:
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
