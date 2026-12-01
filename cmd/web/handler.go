package main

import (
	"errors"
	"fmt"
	"gojourney/internal/models"
	"gojourney/internal/validator"
	"html/template"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

type snippetCreateForm struct {
	Title   string
	Content string
	Expires string
	validator.Validator
}

type userSignupForm struct {
	Name     string
	Email    string
	Password string
	validator.Validator
}

type userLoginForm struct {
	Email    string
	Password string
	validator.Validator
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	app.renderCreateForm(w, r, &snippetCreateForm{Expires: "365"}, http.StatusOK)
}

func (app *application) renderCreateForm(w http.ResponseWriter, r *http.Request, form *snippetCreateForm, status int) {
	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/create.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)

	data := app.newTemplateData(r)
	data.Form = form
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.errorLog.Println(err.Error())
		app.serverError(w, err)
	}
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {

	snippets, err := app.snippets.Latest(r.Context())
	if err != nil {
		app.serverError(w, err)
		return
	}

	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/home.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplateData(r)
	data.Snippets = snippets
	data.Flash = app.sessionManager.PopString(r.Context(), "flash")

	w.Header().Set("Content-Type", "text/html")

	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.errorLog.Println(err.Error())
		app.serverError(w, err)
	}
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.Atoi(params.ByName("id"))
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}
	snippet, err := app.snippets.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}
	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/view.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplateData(r)
	data.Snippet = snippet
	data.Flash = app.sessionManager.PopString(r.Context(), "flash")

	w.Header().Set("Content-Type", "text/html")

	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.errorLog.Println(err.Error())
		app.serverError(w, err)
	}
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form := &snippetCreateForm{
		Title:   r.PostForm.Get("title"),
		Content: r.PostForm.Get("content"),
		Expires: r.PostForm.Get("expires"),
	}

	expires, err := strconv.Atoi(form.Expires)
	if err != nil {
		form.Check(false, "expires", "Choose a valid expiration period.")
	} else {
		form.Check(validator.PermittedInt(expires, 1, 7, 365), "expires", "Choose a valid expiration period.")
	}

	form.Check(validator.NotBlank(form.Title), "title", "This field is required.")
	form.Check(validator.MaxChars(strings.TrimSpace(form.Title), 50), "title", "Title must be 50 characters or fewer.")
	form.Check(validator.NotBlank(form.Content), "content", "This field is required.")

	if !form.Valid() {
		app.renderCreateForm(w, r, form, http.StatusUnprocessableEntity)
		return
	}

	title := strings.TrimSpace(form.Title)
	id, err := app.snippets.Insert(r.Context(), title, form.Content, expires)
	if err != nil {
		app.serverError(w, err)
		return
	}
	app.sessionManager.Put(r.Context(), "flash", "Your snippet was saved successfully.")

	http.Redirect(w, r, fmt.Sprintf("/snippet/%d", id), http.StatusSeeOther)
}

func (app *application) userSignup(w http.ResponseWriter, r *http.Request) {
	app.renderSignupForm(w, r, &userSignupForm{}, http.StatusOK)
}

func (app *application) renderSignupForm(w http.ResponseWriter, r *http.Request, form *userSignupForm, status int) {
	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/signup.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	data := app.newTemplateData(r)
	data.Form = form
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.errorLog.Println(err.Error())
		app.serverError(w, err)
	}

}

func (app *application) userSignupPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form := &userSignupForm{
		Name:     strings.TrimSpace(r.PostForm.Get("name")),
		Email:    strings.TrimSpace(r.PostForm.Get("email")),
		Password: r.PostForm.Get("password"),
	}

	form.Check(validator.NotBlank(form.Name), "name", "This field is required.")
	form.Check(validator.MaxChars(form.Name, 255), "name", "Name must be 255 characters or fewer.")
	form.Check(validator.NotBlank(form.Email), "email", "This field is required.")
	form.Check(validEmail(form.Email), "email", "Please enter a valid email address.")
	form.Check(validator.MaxChars(form.Email, 255), "email", "Email must be 255 characters or fewer.")
	form.Check(validator.NotBlank(form.Password), "password", "This field is required.")
	form.Check(validator.MinChars(form.Password, 8), "password", "Password must be at least 8 characters long.")
	form.Check(len(form.Password) <= 72, "password", "Password must be 72 bytes or fewer.")

	if !form.Valid() {
		app.renderSignupForm(w, r, form, http.StatusUnprocessableEntity)
		return
	}

	if err := app.users.Insert(r.Context(), form.Name, form.Email, form.Password); err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddError("email", "An account with this email address already exists.")
			app.renderSignupForm(w, r, form, http.StatusUnprocessableEntity)
		} else {
			app.serverError(w, err)
		}
		return
	}

	app.sessionManager.Put(r.Context(), "flash", "Your account has been created. Please log in.")
	http.Redirect(w, r, "/user/login", http.StatusSeeOther)

}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value

}

func (app *application) userLogin(w http.ResponseWriter, r *http.Request) {
	app.renderLoginForm(w, r, &userLoginForm{}, http.StatusOK)
}

func (app *application) renderLoginForm(w http.ResponseWriter, r *http.Request, form *userLoginForm, status int) {
	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/login.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	data := app.newTemplateData(r)
	data.Form = form
	if err := ts.ExecuteTemplate(w, "base", data); err != nil {
		app.errorLog.Println(err.Error())
		app.serverError(w, err)
	}

}

func (app *application) userLoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form := &userLoginForm{
		Email:    strings.TrimSpace(r.PostForm.Get("email")),
		Password: r.PostForm.Get("password"),
	}

	form.Check(validator.NotBlank(form.Email), "email", "This field is required.")
	form.Check(validEmail(form.Email), "email", "Please enter a valid email address.")
	form.Check(validator.MaxChars(form.Email, 255), "email", "Email must be 255 characters or fewer.")
	form.Check(validator.NotBlank(form.Password), "password", "This field is required.")
	form.Check(len(form.Password) <= 72, "password", "Password must be 72 bytes or fewer.")

	if !form.Valid() {
		app.renderLoginForm(w, r, form, http.StatusUnprocessableEntity)
		return
	}

	id, err := app.users.Authenticate(r.Context(), form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError("Email or password is incorrect.")
			app.renderLoginForm(w, r, form, http.StatusUnprocessableEntity)
		} else {
			app.serverError(w, err)
		}
		return
	}

	app.sessionManager.Put(r.Context(), "authenticatedUserID", id)
	http.Redirect(w, r, "/", http.StatusSeeOther)

}

func (app *application) userLogoutPost(w http.ResponseWriter, r *http.Request) {
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")
	app.sessionManager.Put(r.Context(), "flash", "You have been logged out successfully.")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
