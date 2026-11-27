package main

import (
	"gojourney/internal/models"
	"net/http"
	"time"

	"github.com/justinas/nosurf"
)

type templateData struct {
	CurrentYear     int
	Snippets        []*models.Snippet
	Snippet         *models.Snippet
	Form            any
	Flash           string
	IsAuthenticated bool
	CSRFToken       string
}

func (app *application) newTemplateData(r *http.Request) *templateData {
	return &templateData{
		CurrentYear:     time.Now().Year(),
		IsAuthenticated: app.isAuthenticated(r),
		CSRFToken:       nosurf.Token(r),
	}
}
