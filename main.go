package main

import "net/http"

func main() {
	mux := http.NewServeMux()
	
	//Ch1-L5 - Use the http.NewServeMux's Handle() Method to add a handler for the root path
	//old
	//mux.Handle("/", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))


	//Ch1-L9 - Custom Handlers
	mux.HandleFunc("/healthz", handlerReadiness)

	server := &http.Server{
		Handler: mux,
		Addr:	":8080",
	}

	server.ListenAndServe()
}

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}