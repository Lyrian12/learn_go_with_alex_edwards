package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()
	dynamic := func(next http.Handler) http.Handler {
		return app.sessionManager.LoadAndSave(app.authenticate(next))
	}
	protected := func(next http.Handler) http.Handler {
		return dynamic(app.requireAuthentication(next))
	}

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.notFound(w)
	})

	fileserver := http.FileServer(http.Dir("./ui/static"))
	router.Handler(http.MethodGet, "/static/*filepath", http.StripPrefix("/static", fileserver))

	router.HandlerFunc(http.MethodGet, "/ping", ping)

	router.Handler(http.MethodGet, "/", dynamic(http.HandlerFunc(app.home)))
	router.Handler(http.MethodGet, "/snippet/:id", dynamic(http.HandlerFunc(app.snippetView)))

	router.Handler(http.MethodGet, "/create", protected(http.HandlerFunc(app.snippetCreate)))
	router.Handler(http.MethodPost, "/create", protected(http.HandlerFunc(app.snippetCreatePost)))
	router.Handler(http.MethodGet, "/user/signup", dynamic(http.HandlerFunc(app.userSignup)))
	router.Handler(http.MethodPost, "/user/signup", dynamic(http.HandlerFunc(app.userSignupPost)))
	router.Handler(http.MethodGet, "/user/login", dynamic(http.HandlerFunc(app.userLogin)))
	router.Handler(http.MethodPost, "/user/login", dynamic(http.HandlerFunc(app.userLoginPost)))
	router.Handler(http.MethodPost, "/user/logout", protected(http.HandlerFunc(app.userLogoutPost)))
	return app.recoverPanic(app.logRequest(secureHeaders(csrfProtection(router))))

}
