package april_test

import (
	"html/template"
	"io/fs"
	"strings"
	"testing"

	april "github.com/yungifez/april-ui-go"
)

func TestEveryViewParses(t *testing.T) {
	stubs := template.FuncMap{"dict": func(...any) any { return nil }, "list": func(...any) any { return nil }, "render": func(string, any) template.HTML { return "" }}
	files, _ := fs.Glob(april.Views, "*.html")
	for _, file := range files {
		source, _ := fs.ReadFile(april.Views, file)
		if _, err := template.New(strings.TrimSuffix(file, ".html")).Funcs(stubs).Funcs(april.Funcs()).Parse(string(source)); err != nil {
			t.Error(err)
		}
	}
}
