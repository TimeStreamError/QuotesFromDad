package main

import (
	"net/http"

	"github.com/timestreamerror/capstone/internal/auth"
)

func (apiCfg *APIConfig) performAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			token, err := auth.GetBearerToken(r.Header)
			if err != nil {
				respondWithError(w, http.StatusUnauthorized, err.Error())
				return
			}
			_, err = auth.ValidateJWT(token, apiCfg.tokenSecret)
			if err != nil {
				respondWithError(w, http.StatusUnauthorized, err.Error())
				return
			}
			next.ServeHTTP(w, r)
		})
}
