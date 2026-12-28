package markdown

import (
	_ "embed"

	"github.com/arandu-io/hesape/view"
)

// ScriptAsset is the name the editor's script is served under, from this
// origin, by the application's asset handler. The component writes the tag that
// loads it.
const ScriptAsset = "markdown-editor.js"

// script is the client half of components.Editor: one behaviour, registered with
// arandu.ui.define. Nothing in it reads an attribute and evaluates it, and
// nothing is inline.
//
//go:embed assets/markdown-editor.js
var script []byte

// The asset is registered when the package is linked: a view that draws the
// editor names it, and it has to exist before the first page is drawn.
func init() {
	view.RegisterAsset(ScriptAsset, "application/javascript; charset=utf-8", script)
}
