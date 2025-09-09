package app

import (
	"net/http"
	"github.com/Yaroslavaaaa/pz2/internal/app/handlers"
	"github.com/Yaroslavaaaa/pz2/utils"
)



func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = utils.NewID16()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r)
	})
}


func Run() {
	mux := http.NewServeMux()
	handler := withRequestID(mux)

	// Корневой маршрут
	// mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	utils.LogRequest(r)
	// 	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// 	fmt.Fprintln(w, "Hello, Go project structure!")
	// })

	// Пример JSON-ручки: /ping
	mux.HandleFunc("/ping", handlers.Ping)

	mux.HandleFunc("/fail", handlers.Fail)

	mux.HandleFunc("/", handlers.Home)

	

	utils.LogInfo("Server is starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		utils.LogError("server error: " + err.Error())
	}

}
