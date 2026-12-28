//go:build kyse

package components

@go
// EditorPreviewProps is the half of the Editor that shows the text rendered: a
// region that posts the text and draws the answer in itself. The Editor draws
// it; a page draws the Editor.
type EditorPreviewProps struct {
	// EditorProps are the props of the Editor it belongs to.
	EditorProps
}
@endgo

<div
	data-part="content"
	class="{{ .PartClass("content", "text-sm break-words") }}"
	role="region"
	aria-live="polite"
	aria-label="{{ .Labels.T("editor.preview") }}"
	ypy-post="{{ .Preview }}"
	ypy-trigger="preview"
	ypy-target="this"
	ypy-swap="innerHTML"
	ypy-error-swap="none"
	ypy-encoding="application/x-www-form-urlencoded"
	@attributes(.PartAttrs("content"))
></div>
