package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/davidkuda/bellevue/internal/i18n"
)

func TestSelectLanguage(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		acceptLanguage string
		cookie         *http.Cookie
		want           string
		wantCookie     bool
	}{
		{name: "query", url: "/?lang=de", want: i18n.German, wantCookie: true},
		{name: "cookie", url: "/", cookie: &http.Cookie{Name: languageCookieName, Value: i18n.German}, want: i18n.German},
		{name: "browser", url: "/", acceptLanguage: "de-CH,de;q=0.9,en;q=0.8", want: i18n.German},
		{name: "fallback", url: "/", acceptLanguage: "fr", want: i18n.English},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.url, nil)
			request.Header.Set("Accept-Language", test.acceptLanguage)
			if test.cookie != nil {
				request.AddCookie(test.cookie)
			}
			recorder := httptest.NewRecorder()

			handler := selectLanguage(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
				if got := requestLanguage(request); got != test.want {
					t.Errorf("requestLanguage() = %q, want %q", got, test.want)
				}
			}))
			handler.ServeHTTP(recorder, request)

			if got := len(recorder.Result().Cookies()) > 0; got != test.wantCookie {
				t.Errorf("response has language cookie = %v, want %v", got, test.wantCookie)
			}
		})
	}
}
