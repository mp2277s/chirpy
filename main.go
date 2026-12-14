package main

import "fmt"
import "net/http"
import "sync/atomic"

//Ch2-L2 Stateful Handlers
type apiConfig struct {
	fileserverHits atomic.Int32
}

//Ch2-L2 Middleware
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w,r)
	})
}

//Ch2-L2 - Step 4, Create a new handler that writes the number of requests as plain text
//Ch3-L3 - Updated to return html instead of plaintext
func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	page := fmt.Sprintf(`<html>
	<body>
		<h1>Welcome, Chirpy Admin</h1>
		<p>Chirpy has been visited %d times!</p>
	</body>
</html>`, cfg.fileserverHits.Load())
	w.Write([]byte(page))
}

//Ch2-L2 - Step 6, Create a new handler method to reset fileserverHits to 0, return 200 OK
func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}

func main() {
	mux := http.NewServeMux()
	
	//Ch1-L5 - Use the http.NewServeMux's Handle() Method to add a handler for the root path
	//oldest
	//mux.Handle("/", http.FileServer(http.Dir(".")))
	//old
	//mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))

	//Ch2-L2
	apiCfg := &apiConfig{} //Create struct to use for all handlers
	fileServer := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileServer))

	//Ch3-L1 - Added /api/ namespace to routing endpoints
	//Ch1-L9 - Custom Handlers | Added [GET] during CH2 - L3
	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	//Ch2-L2 - Registering the handler with the serve mux on the /metrics path | added GET ^ / set to /admin/
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	//Ch2-L2 - Registering the handler for /reset | Added [POST] during Ch2 - L3 / set to /admin/
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)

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