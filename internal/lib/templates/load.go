package templates

import "html/template"

type TemplateInfo struct {
	Name string
	Path string
}

func Load(info []TemplateInfo, t *template.Template) *template.Template {
	if t == nil {
		t = template.New("")
	}

	for _, i := range info {
		_, err := t.New(i.Name).ParseFiles(i.Path)

		if err != nil {
			panic(err)
		}
	}

	return t
}
