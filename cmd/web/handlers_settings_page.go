package main

import (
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
