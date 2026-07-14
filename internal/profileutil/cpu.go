package profileutil

import (
	"os"
	"runtime/pprof"
	"sync"
	"time"
)

func StartCPU(path string, delay time.Duration) (func(), error) {
	if path == "" {
		return func() {}, nil
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	if delay <= 0 {
		if err := pprof.StartCPUProfile(file); err != nil {
			file.Close()
			return nil, err
		}
		return func() {
			pprof.StopCPUProfile()
			file.Close()
		}, nil
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	go func() {
		defer close(done)
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-timer.C:
			if err := pprof.StartCPUProfile(file); err != nil {
				file.Close()
				return
			}
		case <-stop:
			file.Close()
			return
		}
		<-stop
		pprof.StopCPUProfile()
		file.Close()
	}()
	return func() {
		once.Do(func() { close(stop) })
		<-done
	}, nil
}
