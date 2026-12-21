package sitemap

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_isValidURL(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/page/", func(http.ResponseWriter, *http.Request) {})
	mux.Handle("/moved/", http.RedirectHandler("/page/", http.StatusMovedPermanently))

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	testCases := []struct {
		path     string
		expected bool
	}{
		{path: "/page/", expected: true},
		{path: "/moved/", expected: false},
		{path: "/missing/", expected: false},
	}

	for _, test := range testCases {
		t.Run(test.path, func(t *testing.T) {
			assert.Equal(t, test.expected, isValidURL(server.URL+test.path))
		})
	}
}
