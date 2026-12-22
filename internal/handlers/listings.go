package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type listing struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       string    `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ListHandler struct {
	db *sql.DB
}

func NewListingHandler(db *sql.DB) *ListHandler {
	return &ListHandler{
		db: db,
	}
}

func (lh ListHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := lh.db.QueryContext(ctx, `SELECT id, title , city , description, price, created_at
		 FROM listings 
		 ORDER BY created_at DESC
		LIMIT 100`)
	if err != nil {
		log.Printf("query:,%v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	listings := []listing{}
	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.ID, &l.Description, &l.City, &l.Title, &l.Price, &l.CreatedAt); err != nil {
			log.Printf("rows.Scan:%v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		listings = append(listings, l)
	}

	if err := rows.Err(); err != nil {
		log.Printf("rows.err:%v", err)
		http.Error(w, "internal server", http.StatusInternalServerError)
	}

	w.Header().Set("content-type", "applicattion/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(listings)
}

func (lh ListHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	_, err := lh.db.ExecContext(ctx, `DELETE from listings WHERE id = $1`, id)
	if err != nil {
		log.Printf("delete.err :%v", err)
		http.Error(w, "internal server", http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusNoContent)
}
