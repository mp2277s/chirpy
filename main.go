package main

import "fmt"
import "net/http"
import "sync/atomic"
import "encoding/json"
import "log"
import "strings"
import "os"
import "github.com/joho/godotenv"
import _ "github.com/lib/pq"
import "database/sql"
import "github.com/mp2277s/chirpy/internal/database"

//Ch2-L2 Stateful Handlers
//Ch5-L3 added db 
type apiConfig struct {
	fileserverHits atomic.Int32
	db	*database.Queries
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
	//Ch5-L3 Adding DB
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}
	dbQueries := database.New(db)

	mux := http.NewServeMux()
	
	//Ch1-L5 - Use the http.NewServeMux's Handle() Method to add a handler for the root path
	//oldest
	//mux.Handle("/", http.FileServer(http.Dir(".")))
	//old
	//mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))

	//Ch2-L2 -- Ch5-L3 updated so it stores DB queries
	apiCfg := &apiConfig{
		db: dbQueries,
	} //Create struct to use for all handlers
	fileServer := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileServer))

	//Ch3-L1 - Added /api/ namespace to routing endpoints
	//Ch1-L9 - Custom Handlers | Added [GET] during CH2 - L3
	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	//Ch2-L2 - Registering the handler with the serve mux on the /metrics path | added GET ^ / set to /admin/
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	//Ch2-L2 - Registering the handler for /reset | Added [POST] during Ch2 - L3 / set to /admin/
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	//Ch4-L2 - JSON POST Validate Chirp
	mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)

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

//Ch4-L2 JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

//Ch4-L2 JSON error helper
func respondWithError(w http.ResponseWriter, code int, msg string) {
	type errorResponse struct {
		Error string `json:"error"`
	}
	respondWithJSON(w, code, errorResponse{
		Error: msg,
	})
}

//Ch4-L2 JSON JSON validator
func handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	//updated in Ch4-L4 to return the cleaned text
	type returnVals struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong")
		return
	}
	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	//updated in Ch4-L4 to respond with profanity filter
	respondWithJSON(w, http.StatusOK, returnVals{
		CleanedBody: replaceProfaneWords(params.Body),
	})
}

//Ch4-L4 Profanity Filter
func replaceProfaneWords(body string) string {
	badWords := map[string]bool{
		"kerfuffle": true,
		"sharbert":  true,
		"fornax":	 true,
	}
	words := strings.Split(body, " ")
	for i, word := range words {
		if badWords[strings.ToLower(word)] {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}