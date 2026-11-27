package main

import (
	"html"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/justinas/nosurf"
)

func TestCSRFProtection(t *testing.T) {
	ensureCSRFTestProjectRoot(t)

	app := &application{
		errorLog:       log.New(io.Discard, "", 0),
		infoLog:        log.New(io.Discard, "", 0),
		sessionManager: scs.New(),
	}
	handler := app.routes()

	for _, path := range []string{"/create", "/user/signup", "/user/login", "/user/logout"} {
		t.Run("rejects tokenless POST "+path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}

	t.Run("form contains a usable token", func(t *testing.T) {
		getRequest := httptest.NewRequest(http.MethodGet, "/user/signup", nil)
		getResponse := httptest.NewRecorder()
		handler.ServeHTTP(getResponse, getRequest)

		if getResponse.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want %d; body: %s", getResponse.Code, http.StatusOK, getResponse.Body.String())
		}

		marker := `name="csrf_token" value="`
		start := strings.Index(getResponse.Body.String(), marker)
		if start < 0 {
			t.Fatal("signup form does not contain a CSRF token field")
		}
		start += len(marker)
		end := strings.Index(getResponse.Body.String()[start:], `"`)
		if end < 1 {
			t.Fatal("signup form contains an empty CSRF token")
		}
		token := html.UnescapeString(getResponse.Body.String()[start : start+end])
		var csrfCookie *http.Cookie
		for _, cookie := range getResponse.Result().Cookies() {
			if cookie.Name == nosurf.CookieName {
				csrfCookie = cookie
			}
		}
		if csrfCookie == nil || !nosurf.VerifyToken(csrfCookie.Value, token) {
			t.Fatal("rendered token does not match the CSRF cookie")
		}

		postForm := url.Values{"csrf_token": {token}}
		postRequest := httptest.NewRequest(http.MethodPost, "/user/signup", strings.NewReader(postForm.Encode()))
		postRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		postRequest.Header.Set("Referer", "https://example.com/user/signup")
		for _, cookie := range getResponse.Result().Cookies() {
			postRequest.AddCookie(cookie)
		}
		postResponse := httptest.NewRecorder()
		handler.ServeHTTP(postResponse, postRequest)

		if postResponse.Code != http.StatusUnprocessableEntity {
			t.Fatalf("POST status = %d, want %d; body: %s", postResponse.Code, http.StatusUnprocessableEntity, postResponse.Body.String())
		}
	})

	t.Run("static paths bypass CSRF checks", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/static/css/main.css", nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want %d", response.Code, http.StatusOK)
		}

		request = httptest.NewRequest(http.MethodPost, "/static/css/main.css", nil)
		response = httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code == http.StatusBadRequest {
			t.Fatal("static path was rejected by CSRF middleware")
		}
	})
}

func ensureCSRFTestProjectRoot(t *testing.T) {
	t.Helper()
	if _, err := os.Stat("ui/html/pages/signup.tmpl"); err == nil {
		return
	}

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(currentDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}
