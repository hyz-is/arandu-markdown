package feature_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	fhttp "github.com/arandu-io/framework/http"

	markdown "github.com/hyz-is/arandu-markdown"
)

// previewOf mounts the module the way an application does and posts a text to
// its preview.
func previewOf(t *testing.T, cfg markdown.Config, method, text string) *httptest.ResponseRecorder {
	t.Helper()
	m, err := markdown.New(cfg)
	if err != nil {
		t.Fatalf("building the module: %v", err)
	}
	router := fhttp.NewRouter()
	m.Routes(router.ForModule(m.Name()))
	form := url.Values{markdown.PreviewField: {text}}
	r := httptest.NewRequest(method, "/previa", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

func TestThePreviewAnswersTheSanitizedHTML(t *testing.T) {
	t.Parallel()

	w := previewOf(t, markdown.Config{PreviewPath: "/previa"}, http.MethodPost,
		"**forte** <script>alert(1)</script> [x](javascript:alert(1))\n\n- um\n- dois")
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "<strong>forte</strong>") || !strings.Contains(body, "<li>um</li>") {
		t.Fatalf("%d %s", w.Code, body)
	}
	for _, refused := range []string{"<script", `href="javascript`} {
		if strings.Contains(body, refused) {
			t.Errorf("the preview wrote %q: %s", refused, body)
		}
	}
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
}

func TestThePreviewOfNothingIsASentence(t *testing.T) {
	t.Parallel()

	if body := previewOf(t, markdown.Config{PreviewPath: "/previa"}, http.MethodPost, " \n").Body.String(); !strings.Contains(body, "Nada para mostrar") {
		t.Fatalf("got %q", body)
	}
}

func TestThePreviewOnlyTakesAPost(t *testing.T) {
	t.Parallel()

	if w := previewOf(t, markdown.Config{PreviewPath: "/previa"}, http.MethodGet, "x"); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET answered %d, want 405", w.Code)
	}
}

func TestThePreviewRefusesATextOverTheLimit(t *testing.T) {
	t.Parallel()

	w := previewOf(t, markdown.Config{PreviewPath: "/previa", MaxPreviewBytes: 64}, http.MethodPost, strings.Repeat("a", 65))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("answered %d, want 413", w.Code)
	}
}

func TestThePreviewRunsBehindTheMiddleware(t *testing.T) {
	t.Parallel()

	refuse := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	}
	w := previewOf(t, markdown.Config{PreviewPath: "/previa", Middleware: []func(http.Handler) http.Handler{refuse}}, http.MethodPost, "x")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("answered %d, want the middleware's 401", w.Code)
	}
}

func TestAPreviewThatCannotBeServedIsRefusedAtBoot(t *testing.T) {
	t.Parallel()

	for name, cfg := range map[string]markdown.Config{
		"no leading slash": {PreviewPath: "previa"},
		"a parameter":      {PreviewPath: "/previa/{id}"},
		"a nil middleware": {PreviewPath: "/previa", Middleware: []func(http.Handler) http.Handler{nil}},
		"a negative limit": {MaxPreviewBytes: -1},
		"a huge limit":     {MaxPreviewBytes: markdown.MaxPreviewBytes + 1},
	} {
		if _, err := markdown.New(cfg); err == nil {
			t.Errorf("%s: New took it", name)
		}
	}
}
