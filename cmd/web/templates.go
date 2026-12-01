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

func humanDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2 Jan 2006 at 15:04")
}
