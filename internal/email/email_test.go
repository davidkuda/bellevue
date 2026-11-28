package email

import (
	"strings"
	"testing"
	"time"

	"github.com/davidkuda/bellevue/internal/i18n"
	"github.com/davidkuda/bellevue/internal/models"
	"github.com/davidkuda/bellevue/internal/viewmodels"
)

func TestRenderUsesRequestedLanguageForDatabaseLabels(t *testing.T) {
	user := &models.User{FirstName: "Test", LastName: "User", Email: "test@example.com"}
	invoice := &models.InvoiceV2{ID: 1}
	viewInvoice := &viewmodels.Invoice{
		TotalPrice: 900,
		Categories: []viewmodels.Category{{Code: "3000", Name: "Food", TotalPrice: 900}},
		Activities: []viewmodels.Activity{{
			Date:       time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC),
			TotalPrice: 900,
			Consumptions: []viewmodels.Consumption{{
				ProductCode:   "breakfast",
				ProductName:   "Breakfast",
				PriceCategory: "regular",
				Quantity:      1,
				UnitPrice:     900,
			}},
		}},
	}
	cfg := EmailConfig{Domain: "example.com"}

	body, subject, err := render(cfg, user, invoice, viewInvoice, i18n.German)
	if err != nil {
		t.Fatal(err)
	}
	translator := i18n.New(i18n.German)
	for _, want := range []string{
		translator.T("email.subject"),
		translator.DB("product", "breakfast", "Breakfast"),
		translator.DB("financial_account", 3000, "Food"),
	} {
		if !strings.Contains(string(body), want) && subject != want {
			t.Errorf("rendered email does not contain %q", want)
		}
	}
}
