package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/glebmark/healthchecker/internal"
)

const configPath = "./config.yaml"

func main() {

	config, err := internal.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("config not loaded %s: %v", configPath, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// sem := make(chan struct{}, 3) // allow 3 concurrent tasks

	for _, c := range config.Customers {
		for _, i := range c.Installations {
			for _, a := range i.Apps {

				wg.Add(1)

				// timeout := config.Defaults.Timeout.Duration
				// if a.Timeout != nil {
				// 	timeout = a.Timeout.Duration
				// }
				interval := config.Defaults.Interval.Duration
				if a.Interval != nil {
					interval = a.Interval.Duration
				}

				// sem <- struct{}{} // block if 3 tasks are active

				go func() {
					// defer func() { <-sem }() // free slot when done
					defer wg.Done()
					ticker := time.NewTicker(interval)
					defer ticker.Stop()

					for {
						select {
						case <-ctx.Done():
							return
						case t := <-ticker.C:
							fmt.Println(a.URL, "Tick at", t)
						}
					}

					// start ticker, all of them at once (but what if ticker dies?)
					// add semaphone and make no more than 25 concurrent requests
				}()
			}
		}
	}

	<-ctx.Done()
	stop()

	wg.Wait()
	fmt.Println("All workers stopped cleanly.")
}
