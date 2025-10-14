package rest

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

const rwTimeout = 15 * time.Second

func Start(port string) *http.Server {
	mux := http.NewServeMux()

	addRoutes(mux)

	server := &http.Server{
		Handler:           mux,
		Addr:              net.JoinHostPort("localhost", port),
		ReadHeaderTimeout: rwTimeout,
		ReadTimeout:       rwTimeout,
		WriteTimeout:      rwTimeout,
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		if err := server.ListenAndServe(); err != nil {
			os.Stderr.WriteString(err.Error())
			wg.Done()
		}
	}()
	fmt.Println("Server listening on", port)
	wg.Wait()

	return server
}
