package nativeapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/server"
)

// addHiddenRoute registers PUT /song/{id}/hidden and PUT /album/{id}/hidden, taking {"hidden": bool}.
func (api *Router) addHiddenRoute(r chi.Router) {
	r.With(server.URLParamsMiddleware).Put("/song/{id}/hidden", func(w http.ResponseWriter, r *http.Request) {
		setHidden(w, r, func() any { return api.ds.MediaFile(r.Context()) })
	})
	r.With(server.URLParamsMiddleware).Put("/album/{id}/hidden", func(w http.ResponseWriter, r *http.Request) {
		setHidden(w, r, func() any { return api.ds.Album(r.Context()) })
	})
}

func setHidden(w http.ResponseWriter, r *http.Request, repo func() any) {
	var body struct {
		Hidden bool `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	setter, ok := repo().(model.HiddenSetter)
	if !ok {
		http.Error(w, "hidden flag not supported", http.StatusNotImplemented)
		return
	}
	id := chi.URLParam(r, "id")
	if err := setter.SetHidden(body.Hidden, id); err != nil {
		log.Error(r.Context(), "Error setting hidden flag", "id", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
