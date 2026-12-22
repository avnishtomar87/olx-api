package handlers

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/avnishtomar87/olx-api/internal/httpx"
	"github.com/avnishtomar87/olx-api/internal/middleware"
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
	db     *sql.DB
	logger *slog.Logger
}

func NewListingHandler(db *sql.DB, logger *slog.Logger) *ListHandler {
	return &ListHandler{
		db:     db,
		logger: logger,
	}
}

func (lh ListHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)
	rows, err := lh.db.QueryContext(ctx, `SELECT id, title , city , description, price, created_at
		 FROM listings
		 ORDER BY created_at DESC
		LIMIT 100`)
	if err != nil {
		lh.logger.Error("query:", "err", "requestId", requestId, err)
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError))
		return
	}
	defer rows.Close()
	listings := []listing{}
	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.ID, &l.Description, &l.City, &l.Title, &l.Price, &l.CreatedAt); err != nil {
			lh.logger.Error("rows.Scan:", "requestId", requestId, "err", err)
			httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError))
			return
		}

		listings = append(listings, l)
	}

	if err := rows.Err(); err != nil {
		lh.logger.Error("rows.err", "requestId", requestId, "err", err)
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError))
	}

	lh.logger.Info("listing fetches success", "total", "requestId", requestId, len(listings))

	w.Header().Set("content-type", "applicattion/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(listings)
}

func (lh ListHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)
	id := r.PathValue("id")
	_, err := lh.db.ExecContext(ctx, `DELETE from listings WHERE id = $1`, id)
	if err != nil {
		lh.logger.Error("delete failed", "listing id", id, "requestId", requestId, "err", err)
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError))
	}

	w.WriteHeader(http.StatusNoContent)
}
