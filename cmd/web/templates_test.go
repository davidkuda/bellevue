package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/davidkuda/bellevue/internal/i18n"
	"github.com/davidkuda/bellevue/internal/viewmodels"
)

func TestNewTemplateCache(t *testing.T) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(workingDirectory) })

	cache, err := newTemplateCache()
	if err != nil {
		t.Fatal(err)
	}
	if len(cache) == 0 {
		t.Fatal("template cache is empty")
	}

	invoice := &viewmodels.Invoice{
		ID:      1,
		Sent:    true,
		Status:  "sent",
		Date:    time.Now(),
		MinDate: time.Now(),
		MaxDate: time.Now(),
		Activities: []viewmodels.Activity{{
			ID:   1,
			Date: time.Now(),
			Consumptions: []viewmodels.Consumption{{
				ProductCode:   "breakfast",
				ProductName:   "Breakfast",
				PriceCategory: "regular",
				Quantity:      1,
				UnitPrice:     900,
				TotalPrice:    900,
			}},
			TotalPrice: 900,
		}},
		TotalPrice: 900,
		Categories: []viewmodels.Category{{
			Code:       "3000",
			Name:       "Food",
			TotalPrice: 900,
		}},
	}

	data := templateData{
		TitleKey: "meta.title.default",
		Language: i18n.German,
		Form:     productForm{FieldErrors: map[string]string{}},
	}
	data.ViewModels.SentInvoices = []*viewmodels.Invoice{invoice}
	app := application{templateCache: cache}

	pages := []string{
		"activities.tmpl.html",
		"activities.new.tmpl.html",
		"error.tmpl.html",
		"login.tmpl.html",
		"login.email.tmpl.html",
		"login.signup.tmpl.html",
		"settings.tmpl.html",
		"simplePage.tmpl.html",
	}
	for _, page := range pages {
		_, ok := cache[page]
		if !ok {
			t.Fatalf("template cache is missing %s", page)
		}
		t.Run(page, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			response := httptest.NewRecorder()
			app.render(response, request, http.StatusOK, page, &data)
			if response.Code != http.StatusOK {
				t.Fatalf("render status = %d; body = %s", response.Code, response.Body.String())
			}
			if count := strings.Count(response.Body.String(), "<main "); count != 1 {
				t.Errorf("rendered page contains %d main landmarks, want 1", count)
			}
		})
	}

	t.Run("embedded login form", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/login/email", nil)
		request.Header.Set("HX-Request", "true")
		response := httptest.NewRecorder()
		app.render(response, request, http.StatusOK, "login.email.tmpl.html", &data)

		body := response.Body.String()
		if response.Code != http.StatusOK || !strings.Contains(body, `id="login-form"`) || strings.Contains(body, "<main") {
			t.Fatalf("expected a login form fragment, got status %d and body %s", response.Code, body)
		}
	})

	request := httptest.NewRequest(http.MethodGet, "/activities", nil)
	response := httptest.NewRecorder()
	app.render(response, request, http.StatusOK, "activities.tmpl.html", &data)
	for _, want := range []string{
		i18n.New(i18n.German).DB("product", "breakfast", "Breakfast"),
		i18n.New(i18n.German).DB("financial_account", 3000, "Food"),
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("rendered activities page does not contain %q", want)
		}
	}
}
