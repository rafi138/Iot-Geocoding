package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"geocoding-api/internal/middleware"
	"geocoding-api/internal/models"
	"geocoding-api/internal/nominatim"
)

type Handlers struct {
	Nominatim *nominatim.Client
	Auth      *middleware.AuthMiddleware
}

func New(nc *nominatim.Client, auth *middleware.AuthMiddleware) *Handlers {
	return &Handlers{Nominatim: nc, Auth: auth}
}

func (h *Handlers) Reverse(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")

	if latStr == "" || lonStr == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "lat and lon are required"})
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "Invalid lat"})
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "Invalid lon"})
		return
	}

	result, err := h.Nominatim.Reverse(lat, lon)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error: "Nominatim error", Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "q parameter is required"})
		return
	}

	result, err := h.Nominatim.Search(query)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error: "Nominatim error", Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *Handlers) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "Invalid body"})
		return
	}
	if req.Name == "" {
		req.Name = "API Key"
	}

	key, err := h.Auth.CreateAPIKey(req.Name)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to create key"})
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{"key": key, "name": req.Name})
}

func (h *Handlers) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := h.Auth.ListAPIKeys()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to list keys"})
		return
	}
	respondJSON(w, http.StatusOK, keys)
}

func (h *Handlers) ToggleAPIKey(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "id required"})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "Invalid id"})
		return
	}
	if err := h.Auth.ToggleAPIKey(id); err != nil {
		respondJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to toggle key"})
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "toggled"})
}

func (h *Handlers) DeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "id required"})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "Invalid id"})
		return
	}
	if err := h.Auth.DeleteAPIKey(id); err != nil {
		respondJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to delete key"})
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
