package main

import (
	"encoding/csv"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/timestreamerror/capstone/internal/database"
)

func (apiCfg *APIConfig) handleImportCSV(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("csv")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer file.Close()
	log.Println(header.Filename)

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = 2
	records, err := reader.ReadAll()
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	for _, record := range records {
		dbParams := database.PutQuoteParams{}
		dbParams.ID, err = uuid.NewUUID()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		dbParams.CreatedAt = time.Now()
		dbParams.UpdatedAt = time.Now()
		dbParams.Quote = record[0]
		if record[1] != "" {
			dbParams.Author.String = record[1]
			dbParams.Author.Valid = true
		} else {
			dbParams.Author.Valid = false
		}
		_, err = apiCfg.dbQueries.PutQuote(r.Context(), dbParams)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	respondWithJSON(w, http.StatusOK, nil)

}
