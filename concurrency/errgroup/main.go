package main

import (
	"log/slog"
	"net/http"

	"golang.org/x/sync/errgroup"
)

var urls = []string{
	"http://www.golang.org/",
	"http://www.google.com/",
	"http://www.invalid.com/",
}

func main() {
	logger := slog.Default()
	var eg errgroup.Group
	for _, u := range urls {
		eg.Go(func() error {
			resp, err := http.Get(u)
			if err != nil {
				return err
			}
			logger.Info("fetch url worked for", "url", u, "status", resp.Status)
			return nil
		})
	}

	err := eg.Wait()
	if err != nil {
		logger.Error("error", err)
	}
}
