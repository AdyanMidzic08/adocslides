package server

import (
	"fmt"
	"net/http"
)

func Serve(dir string, port int) error {
	mux := http.NewServeMux()

	mux.Handle("/",http.FileServer(http.Dir(dir)))

	addr := fmt.Sprintf("localhost:%d",port)

	return http.ListenAndServe(addr,mux)
}