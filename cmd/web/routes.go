package main

import (
	"github.com/justinas/alice"
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", app.home)

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)

	// Wrap the existing chain with the logRequest middleware.
	return standard.Then(mux)

}
