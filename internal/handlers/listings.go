package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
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
	Price       int64     `json:"price"`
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
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError), "")
		return
	}
	defer rows.Close()
	listings := []listing{}
	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.ID, &l.Description, &l.City, &l.Title, &l.Price, &l.CreatedAt); err != nil {
			lh.logger.Error("rows.Scan:", "requestId", requestId, "err", err)
			httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError), "")
			return
		}

		listings = append(listings, l)
	}

	if err := rows.Err(); err != nil {
		lh.logger.Error("rows.err", "requestId", requestId, "err", err)
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError), "")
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
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError), "")
	}

	w.WriteHeader(http.StatusNoContent)
}

func (lh ListHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)

	var req CreateListingDto
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		lh.logger.Error("body parsing failed", "requestId", requestId, "err", err)
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError), "")
		return
	}

	if err := req.Validate(); err != nil {
		var verr *ValidationError
		errors.As(err, &verr)
		httpx.Error(w, err.Error(), http.StatusBadRequest, httpx.CodeValidationFailed, verr.Field)
		return
	}

	row := lh.db.QueryRowContext(ctx, `INSERT INTO listings (title,description,price,city) values($1,$2,$3,$4) RETURNING id,title,created_at
	`, req.Title, req.Description, req.Price, req.City)
	var out CreateListingDtoReponse
	if err := row.Scan(&out.ID, &out.Title, &out.CreatedAt); err != nil {
		lh.logger.Error("failed to scan", "requestId", requestId, "err", err)
		httpx.Error(w, "something went wrong", http.StatusInternalServerError, httpx.Code(httpx.InternalServerError), "")
		return
	}
	lh.logger.Info("record insert success", "requestId", requestId, "listing id", out.ID)

	w.Header().Set("content-type", "applicattion/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(out)

}
