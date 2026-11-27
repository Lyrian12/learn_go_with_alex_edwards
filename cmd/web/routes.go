package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()
	dynamic := &dynamicMiddleware{sessionManager: app.sessionManager}

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.notFound(w)
	})

	fileserver := http.FileServer(http.Dir("./ui/static"))
	router.Handler(http.MethodGet, "/static/*filepath", http.StripPrefix("/static", fileserver))
	router.HandlerFunc(http.MethodGet, "/", dynamic.ThenFunc(app.home))
	router.HandlerFunc(http.MethodGet, "/snippet/:id", dynamic.ThenFunc(app.snippetView))

	router.Handler(http.MethodGet, "/create", dynamic.Then(app.requireAuthentication(http.HandlerFunc(app.snippetCreate))))
	router.Handler(http.MethodPost, "/create", dynamic.Then(app.requireAuthentication(http.HandlerFunc(app.snippetCreatePost))))
	router.HandlerFunc(http.MethodGet, "/user/signup", dynamic.ThenFunc(app.userSignup))
	router.HandlerFunc(http.MethodPost, "/user/signup", dynamic.ThenFunc(app.userSignupPost))
	router.HandlerFunc(http.MethodGet, "/user/login", dynamic.ThenFunc(app.userLogin))
	router.HandlerFunc(http.MethodPost, "/user/login", dynamic.ThenFunc(app.userLoginPost))
	router.Handler(http.MethodPost, "/user/logout", dynamic.Then(app.requireAuthentication(http.HandlerFunc(app.userLogoutPost))))

	return app.recoverPanic(app.logRequest(secureHeaders(csrfProtection(router))))

}
