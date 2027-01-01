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
import "time"
import "github.com/google/uuid"
import "github.com/mp2277s/chirpy/internal/auth"

//Ch2-L2 Stateful Handlers
//Ch5-L3 added db 
type apiConfig struct {
	fileserverHits atomic.Int32
	db	*database.Queries
	platform	string
	jwtSecret	string
}

//Ch5-L6 Create User Struct
type User struct {
	ID	uuid.UUID	`json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email	string	`json:"email"`
	Token	string	`json:"token,omitempty"`
	RefreshToken	string `json:"refresh_token,omitempty"`
}

//Ch5-L7 Create Chirp Struct
type Chirp struct {
	ID	uuid.UUID	`json:"id"`
	CreatedAt	time.Time	`json:"created_at"`
	UpdatedAt	time.Time	`json:"updated_at"`
	Body	string	`json:"body"`
	UserID	uuid.UUID	`json:"user_id"`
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
//Ch5-L6 - Added platform check to ensure this is only done in DEV
func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "Reset is only allowed in dev environment")
		return
	}
	err := cfg.db.DeleteUsers(r.Context())
	if err != nil {
		log.Printf("Error deleting users: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Can't delete users")
		return
	}
	
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}

func main() {
	//Ch5-L3 Adding DB
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	jwtSecret := os.Getenv("JWT_SECRET")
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
	//Ch5-L7 -- Added Platform
	//Ch6-L5 -- Added jwtSecret alongside adding to main
	apiCfg := &apiConfig{
		db: dbQueries,
		platform: platform,
		jwtSecret:	jwtSecret,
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
	//Ch4-L2 - JSON POST Validate Chirp - Deleted in Ch5-L7
	//mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)
	//Ch5-L6 - Create User
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	//Ch5-L7 - Create Chirp
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerCreateChirp)
	//Ch5-L9 - GET all Chirps
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	//Ch5-L10 - GET single Chirp
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetChirp)
	//Ch6-L1 - POST LOGIN
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	//Ch6-L9 - POST REFRESH Token
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	//Ch6-L9 - POST REVOKE Token
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)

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

//Ch4-L2 JSON JSON validator - Removed in Ch5-L7
// func handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
// 	type parameters struct {
// 		Body string `json:"body"`
// 	}
// 	//updated in Ch4-L4 to return the cleaned text
// 	type returnVals struct {
// 		CleanedBody string `json:"cleaned_body"`
// 	}

// 	decoder := json.NewDecoder(r.Body)
// 	params := parameters{}
// 	err := decoder.Decode(&params)
// 	if err != nil {
// 		respondWithError(w, http.StatusBadRequest, "Something went wrong")
// 		return
// 	}
// 	if len(params.Body) > 140 {
// 		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
// 		return
// 	}
// 	//updated in Ch4-L4 to respond with profanity filter
// 	respondWithJSON(w, http.StatusOK, returnVals{
// 		CleanedBody: replaceProfaneWords(params.Body),
// 	})
// }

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

//Ch5-L6 Create User
func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
		//Ch6-L1 - Added password
		Password string `json:"password"`
	}
	
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters")
		return
	}
	//Ch6-L1 - Adding HashedPassword + REQUIRING Password
	if params.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Password is required")
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Can't hash password")
		return
	}
	//Ch6-L1 - Updated to include password, NOT using params.Password so no plain pw reaches db
	dbUser, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:			params.Email,
		HashedPassword:	hashedPassword,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create user")
		return
	}
	respondWithJSON(w, http.StatusCreated, User{
		ID:	dbUser.ID,
		CreatedAt:	dbUser.CreatedAt,
		UpdatedAt:	dbUser.UpdatedAt,
		Email:	dbUser.Email,
		//Ch6-L1 - Do NOT return the hashed password.
	})
}

//Ch5-L7 - Create Chirp
func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body	string	`json:"body"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Can't decode parameters")
		return
	}
	
	//Ch6-L5 - Valid JWT Check
	jwtCheck, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid Token")
		return
	}
	//Ch6-L5 - User Validated JWT
	userID, err := auth.ValidateJWT(jwtCheck, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "JWT Failing Validation")
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	dbChirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:	replaceProfaneWords(params.Body),
		UserID:	userID,
	})

	if err != nil {
		log.Printf("Error creating chirp: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't create chirp")
		return
	}

	respondWithJSON(w, http.StatusCreated, Chirp{
		ID:			dbChirp.ID,
		CreatedAt:	dbChirp.CreatedAt,
		UpdatedAt:	dbChirp.UpdatedAt,
		Body:		dbChirp.Body,
		UserID:		dbChirp.UserID,
	})
}

//Ch5-L9 GET Chirps
func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	dbChirps, err := cfg.db.GetChirps(r.Context())
	if err != nil {
		log.Printf("Error getting chirps: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Can't GET chirps")
		return
	}
	chirps := make([]Chirp, 0, len(dbChirps))
	for _, dbChirp := range dbChirps {
		chirps = append(chirps, Chirp{
			ID:			dbChirp.ID,
			CreatedAt:	dbChirp.CreatedAt,
			UpdatedAt:	dbChirp.UpdatedAt,
			Body:		dbChirp.Body,
			UserID:		dbChirp.UserID,
		})
	}
	respondWithJSON(w, http.StatusOK, chirps)
}

//Ch5-L10 GET Chirp
func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))

	dbChirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp Not Found")
		return
	}

	respondWithJSON(w, http.StatusOK, Chirp{
		ID:			dbChirp.ID,
		CreatedAt:	dbChirp.CreatedAt,
		UpdatedAt:	dbChirp.UpdatedAt,
		Body:		dbChirp.Body,
		UserID:		dbChirp.UserID,
	})
}

//Ch6-L1 - Login (Decodes email + pw, look up user by email, check pw against hash, respond w/ user)
func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Can't decode parameters")
		return
	}

	dbUser, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, dbUser.HashedPassword)
	if err != nil || !match {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	//Ch6-L5 JWT Expiration Check - Replaced after creating Refresh Token Ch6-L8
	//expirationTime := time.Hour
	//if params.ExpiresInSeconds > 0 && params.ExpiresInSeconds < 3600 {
	//expirationTime = time.Duration(params.ExpiresInSeconds) * time.Second
	//}

	expirationTime := time.Hour

	//Ch6-L5 JWT Token Creation
	jwtToken, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, expirationTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Can't create token")
		return
	}

	//Ch6-L8 Make Refresh Token
	refreshToken := auth.MakeRefreshToken()
	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:	refreshToken,
		UserID:	dbUser.ID,
		ExpiresAt:	time.Now().UTC().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Refresh token error")
		return
	}


	respondWithJSON(w, http.StatusOK, User{
		ID:	dbUser.ID,
		CreatedAt:	dbUser.CreatedAt,
		UpdatedAt:	dbUser.UpdatedAt,
		Email:	dbUser.Email,
		Token:	jwtToken,
		RefreshToken:	refreshToken,
	})
}

//Ch6-L9 - REFRESH (and Revoke)
func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing Refresh Token")
		return
	}

	dbUser, err := cfg.db.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to get user")
		return
	}

	accessToken, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot create token")
		return
	}

	type response struct {
		Token string `json:"token"`
	}
	respondWithJSON(w, http.StatusOK, response{
		Token: accessToken,
	})
}

//Ch6-L9 - (Refresh and) REVOKE
func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing Refresh Token")
		return
	}

	err = cfg.db.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Can't Revoke Refresh Token")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}