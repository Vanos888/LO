package router

import (
	"log"
	"net/http"
)

type Router struct {
	Mux *http.ServeMux
	log *log.Logger
}

func New(log *log.Logger) *Router {
	return &Router{
		Mux: http.NewServeMux(),
		log: log,
	}
}

type Registrable interface {
	Register(r *Router)
}

func (r *Router) Add(handlers ...Registrable) {
	for _, handler := range handlers {
		handler.Register(r)
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.Mux.ServeHTTP(w, req)
}
