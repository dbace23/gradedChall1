package api

import (
	"database/sql"

	controlleremployee "gc1/app/controller/employee"
	repoemployee "gc1/app/repository/employee"
	serviceemployee "gc1/app/service/employee"

	"github.com/julienschmidt/httprouter"
)

func NewRouter(db *sql.DB) *httprouter.Router {
	repo := repoemployee.NewRepository(db)
	svc := serviceemployee.NewService(repo)
	ctrl := controlleremployee.NewController(svc)

	r := httprouter.New()
	r.GET("/employees", ctrl.GetAll)
	r.GET("/employees/:id", ctrl.GetByID)
	r.POST("/employees", ctrl.Create)
	r.PUT("/employees/:id", ctrl.Update)
	r.DELETE("/employees/:id", ctrl.Delete)
	return r
}
