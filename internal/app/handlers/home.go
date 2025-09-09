package handlers

import (
	"net/http"
	"fmt"
	"github.com/Yaroslavaaaa/pz2/utils"
)


func Home(w http.ResponseWriter, r *http.Request) {
	utils.LogRequest(r)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Hello, Go project structure!")
}
