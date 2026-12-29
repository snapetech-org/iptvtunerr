package uii18n

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerServesScriptAndEveryCatalog(t *testing.T) {
	entries, err := files.ReadDir("locales")
	if err != nil || len(entries) != 33 {
		t.Fatalf("locales: %d entries, err %v", len(entries), err)
	}
	paths := []string{"/assets/i18n.js"}
	for _, entry := range entries {
		paths = append(paths, "/assets/i18n/"+entry.Name())
		body, err := files.ReadFile("locales/" + entry.Name())
		var catalog map[string]string
		if err != nil || json.Unmarshal(body, &catalog) != nil || len(catalog) == 0 {
			t.Fatalf("%s is not a catalog", entry.Name())
		}
	}
	handler := Handler("/assets/")
	for _, p := range paths {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", p, rec.Code)
		}
	}
	for _, p := range []string{"/assets/i18n/xx.json", "/assets/i18n/../translate.js", "/assets/other"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", p, rec.Code)
		}
	}
}
