package controlleremployee

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"

	"gc1/app/model"
	serviceemployee "gc1/app/service/employee"
)

type Controller struct{ svc serviceemployee.Service }

func NewController(s serviceemployee.Service) *Controller { return &Controller{s} }

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

func (c *Controller) GetAll(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) {
	data, err := c.svc.GetAll()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	// list view: only id, name, email
	type item struct {
		ID    uint64 `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	out := make([]item, 0, len(data))
	for _, d := range data {
		out = append(out, item{ID: d.ID, Name: d.Name, Email: d.Email})
	}
	writeJSON(w, http.StatusOK, out)
}

func (c *Controller) GetByID(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
	id, _ := strconv.Atoi(ps.ByName("id"))
	e, err := c.svc.GetByID(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if e == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "employee not found"})
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var in model.Employee
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if err := c.svc.Create(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"message": "created successfully", "data": in})
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, _ := strconv.Atoi(ps.ByName("id"))
	var in model.Employee
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	out, err := c.svc.Update(id, &in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if out == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "employee not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "updated successfully", "data": out})
}

func (c *Controller) Delete(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
	id, _ := strconv.Atoi(ps.ByName("id"))
	ok, err := c.svc.Delete(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "employee not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted successfully"})
}
