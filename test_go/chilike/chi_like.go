package chi

import (
	"context"
	"net/http"
	"sync"
)

type Mux struct {
	pool    *sync.Pool
	handler http.Handler
}

func (mx *Mux) Get(pattern string) {}
func (mx *Mux) Put(pattern string) {}
func WithValue(k string)           {}

func (mx *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := mx.pool.Get()
	mx.pool.Put(rctx)
	ctx := context.WithValue(r.Context(), "k", rctx)
	mx.handler.ServeHTTP(w, r)
	mx.helper()
	setup()
	_ = ctx
}

func (mx *Mux) helper() {}
func setup()            {}