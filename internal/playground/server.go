package playground

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed static/*
var staticFiles embed.FS

func Serve(port int) error {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/namma.wasm" {
			w.Header().Set("Content-Type", "application/wasm")
		}
		fileServer.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	fmt.Printf("Namma Kannada Playground | ನಮ್ಮ ಕನ್ನಡ\n")
	fmt.Printf("Open in browser: http://%s\n", addr)
	fmt.Println("Press Ctrl+C to stop.")
	return http.ListenAndServe(addr, mux)
}
