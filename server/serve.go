package server

import (
	"fmt"
	"net/http"
)

func Serve(dir, port string) error {
	http.Handle("/", http.FileServer(http.Dir(dir)))
	fmt.Printf("serving on localhost:%s\n", port)
	return http.ListenAndServe(fmt.Sprintf("localhost:%s", port), nil)
}
