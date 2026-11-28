package i18n

import "testing"

func TestTranslate(t *testing.T) {
	translator := New(German)
	want := catalogs[German]["activity.add"]
	if got := translator.T("activity.add"); got != want {
		t.Fatalf("T(activity.add) = %q", got)
	}
}

func TestEnglishFallback(t *testing.T) {
	delete(catalogs[German], "activity.comment")
	t.Cleanup(func() { catalogs = mustLoadCatalogs() })

	if got := New(German).T("activity.comment"); got != "Comment" {
		t.Fatalf("expected English fallback, got %q", got)
	}
}

func TestDatabaseFallback(t *testing.T) {
	if got := New(German).DB("product", "new-product", "New Product"); got != "New Product" {
		t.Fatalf("expected database fallback, got %q", got)
	}
}

func TestMatch(t *testing.T) {
	if got := Match("de-CH,de;q=0.9,en;q=0.8"); got != German {
		t.Fatalf("expected German, got %q", got)
	}
	if got := Match("fr-FR,fr;q=0.9"); got != English {
		t.Fatalf("expected English fallback, got %q", got)
	}
}

func TestCatalogsHaveMatchingKeys(t *testing.T) {
	for key := range catalogs[English] {
		if _, ok := catalogs[German][key]; !ok {
			t.Errorf("German catalog is missing %q", key)
		}
	}
	for key := range catalogs[German] {
		if _, ok := catalogs[English][key]; !ok {
			t.Errorf("English catalog is missing %q", key)
		}
	}
}
