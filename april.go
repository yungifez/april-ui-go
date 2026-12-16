// Package april provides April UI components for Laravel Go applications.
//
// Register the package, then render its views from any html/template view:
//
//	{{template "april::button" (dict "Slot" "Save" "Variant" "outline")}}
package april

import (
	"context"
	"embed"
	"html/template"
	"io/fs"

	laravel "go.laravel.com"
)

// Namespace is the view and vendor asset namespace that the package registers.
const Namespace = "april"

//go:embed all:resources/views
var views embed.FS

//go:embed dist
var dist embed.FS

// Views holds the package's component views, named without the namespace.
var Views, _ = fs.Sub(views, "resources/views")

// Assets holds the package's built stylesheet and scripts.
var Assets, _ = fs.Sub(dist, "dist")

// UI registers April UI's views, view functions and assets.
type UI struct{}

// New returns the April UI package for [laravel.Options.Packages].
func New() *UI {
	return &UI{}
}

// Register adds the april view namespace, the april* view functions and the
// assets served under /vendor/april/.
func (*UI) Register(app *laravel.Registrar) error {
	app.Views(Namespace, Views)
	app.Assets(Namespace, Assets)
	app.ViewFuncs(func(context.Context) template.FuncMap { return Funcs() })

	return nil
}
