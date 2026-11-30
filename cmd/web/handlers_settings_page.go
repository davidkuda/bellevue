package main

import (
	"fmt"
	"net/http"
)

// GET /settings
func (app *application) getSettings(w http.ResponseWriter, r *http.Request) {
	t := app.newTemplateData(r)
	t.TitleKey = "meta.title.settings"

	app.render(w, r, http.StatusOK, "settings.tmpl.html", &t)
}

// GET /settings/products
func (app *application) getSettingsProducts(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.TitleKey = "meta.title.settings"
	app.render(w, r, http.StatusOK, "settings.tmpl.html", &data)
}

// POST /settings/invoice
func (app *application) postInvoicePreference(w http.ResponseWriter, r *http.Request) {
	// Require the HTMX header so cross-origin HTML forms can't change the preference.
	if r.Header.Get("HX-Request") != "true" {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	values := r.PostForm["autoCreateInvoice"]
	if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	user := app.contextGetUser(r)
	if err := app.models.Users.SetAutoCreateInvoice(r.Context(), user.ID, values[0] == "true"); err != nil {
		app.serverError(w, r, fmt.Errorf("could not save invoice preference for user %d: %w", user.ID, err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
