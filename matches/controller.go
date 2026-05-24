package matches

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"go-backsanta/api"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST "+MatchRoute, c.generateLinks)
	mux.HandleFunc("GET "+MatchFindRoute, c.findMatch)
	mux.HandleFunc("DELETE "+MatchRoute, c.clearMatches)
}

func (c *Controller) generateLinks(w http.ResponseWriter, r *http.Request) {
	var wrapper NamesWrapper
	if err := json.NewDecoder(r.Body).Decode(&wrapper); err != nil {
		writeError(w, http.StatusBadRequest, &api.ClientError{Message: "Invalid request body"})
		return
	}

	log.Printf("Request received to generate links with: %+v", wrapper)

	pairs, err := c.service.GenerateMatches(wrapper.Names)
	if errorFound(w, err) {
		return
	}

	writeJSON(w, http.StatusOK, pairs)
}

func (c *Controller) findMatch(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.PathValue("token"))
	log.Printf("Received request to find match for token %s", token)

	target, err := c.service.FindTarget(token)
	if errorFound(w, err) {
		return
	}

	writeJSON(w, http.StatusOK, TargetWrapper{Target: target})
}

func (c *Controller) clearMatches(w http.ResponseWriter, _ *http.Request) {
	log.Printf("Received request to clear matches")
	c.service.ClearGeneratedMatches()
	w.WriteHeader(http.StatusNoContent)
}

func errorFound(w http.ResponseWriter, err error) bool {
	if err != nil {
		if _, ok := errors.AsType[*api.ClientError](err); ok {
			writeError(w, http.StatusBadRequest, err)
		}
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	typeName := "*api.ClientError"
	var serverError *api.ServerError
	switch {
	case errors.As(err, &serverError):
		typeName = "*api.ServerError"
	}

	writeJSON(w, status, api.ApplicationError{
		HttpStatus: status,
		Type:       typeName,
		Detail:     err.Error(),
	})
}
