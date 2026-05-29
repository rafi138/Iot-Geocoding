package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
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

// stripKey removes the 'key' parameter from query string for Nominatim
func stripKey(q url.Values) url.Values {
	result := make(url.Values)
	for k, vs := range q {
		if k != "key" {
			for _, v := range vs {
				result.Add(k, v)
			}
		}
	}
	return result
}

func (h *Handlers) Reverse(w http.ResponseWriter, r *http.Request) {
	params := stripKey(r.URL.Query())
	if params.Get("lat") == "" || params.Get("lon") == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "lat and lon are required"})
		return
	}

	result, err := h.Nominatim.Reverse(params)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error: "Nominatim error", Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	params := stripKey(r.URL.Query())
	if params.Get("q") == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "q parameter is required"})
		return
	}

	result, err := h.Nominatim.Search(params)
	if err != nil {
		respondJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error: "Nominatim error", Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *Handlers) Lookup(w http.ResponseWriter, r *http.Request) {
	params := stripKey(r.URL.Query())
	if params.Get("osm_ids") == "" {
		respondJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "osm_ids parameter is required"})
		return
	}

	result, err := h.Nominatim.Lookup(params)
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
