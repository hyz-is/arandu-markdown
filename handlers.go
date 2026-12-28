package markdown

import (
	"errors"
	"html"
	"io"
	"net/http"

	fhttp "github.com/arandu-io/framework/http"
)

// PreviewField is the field the preview route reads the text from.
const PreviewField = "text"

// preview answers the text it was sent as the HTML Render writes for it: the
// same allowlist a stored body goes through, so the preview shows what the page
// will show and nothing the page would refuse.
//
// It stores nothing, and the answer is never cached: it is what one person is
// in the middle of writing.
func (m *Module) preview(ctx *fhttp.Context) error {
	if err := ctx.Request.ParseForm(); err != nil {
		status := http.StatusBadRequest
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			status = http.StatusRequestEntityTooLarge
		}
		return ctx.Status(status)
	}
	text := ctx.Request.PostForm.Get(PreviewField)
	// The form may have been read before the limit of this route was put on it,
	// by a CSRF check that runs on every request.
	if int64(len(text)) > m.cfg.MaxPreviewBytes {
		return ctx.Status(http.StatusRequestEntityTooLarge)
	}
	body := string(m.Render(text).HTML())
	if body == "" {
		body = "<p>" + html.EscapeString(m.Labels().T("editor.empty")) + "</p>"
	}
	header := ctx.Response.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	ctx.Response.WriteHeader(http.StatusOK)
	_, err := io.WriteString(ctx.Response, body)
	return err
}
