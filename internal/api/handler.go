package api

import (
	"encoding/json"
	"net/http"
	
	"thermostat/internal/device"
)

type API struct {
	Thermostat *device.Thermostat
}

func NewAPI(t *device.Thermostat) *API {
	return &API{Thermostat: t}
}

// RegisterRoutes registra los endpoints de la API
func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/state", api.HandleState)
	mux.HandleFunc("/api/set_target", api.HandleSetTarget)
	mux.HandleFunc("/api/set_mode", api.HandleSetMode)
}

// HandleState devuelve el estado actual del termostato
func (api *API) HandleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	state := api.Thermostat.GetState()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(state)
}

// HandleSetTarget actualiza la temperatura objetivo
func (api *API) HandleSetTarget(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var req struct {
		TargetTemp float64 `json:"target_temp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	api.Thermostat.SetTargetTemp(req.TargetTemp)
	
	// Devolvemos el estado actualizado
	api.HandleState(w, &http.Request{Method: http.MethodGet})
}

// HandleSetMode actualiza el modo de operación
func (api *API) HandleSetMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	mode := device.Mode(req.Mode)
	if mode != device.ModeOff && mode != device.ModeHeat && mode != device.ModeCool {
		http.Error(w, "Invalid mode", http.StatusBadRequest)
		return
	}
	
	api.Thermostat.SetMode(mode)
	
	// Devolvemos el estado actualizado
	api.HandleState(w, &http.Request{Method: http.MethodGet})
}
