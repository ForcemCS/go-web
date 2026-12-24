package views

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

type Template struct {
	htmlTpl *template.Template
}

func Parse(filepath string) (Template, error) {
	htmlTpl, err := template.ParseFiles(filepath)

	if err != nil {
		return Template{htmlTpl: nil},
			// 创建一个带上下文的 error，然后返回给调用者
			fmt.Errorf("Parsing template : %w", err)
	}

	return Template{
		htmlTpl: htmlTpl,
	}, nil
}

func ParseFS(fsys fs.FS, pattern ...string) (Template, error) {
	htmlTpl, err := template.ParseFS(fsys, pattern...)

	if err != nil {
		return Template{}, fmt.Errorf("parsing template %q: %w.", pattern, err)
	}

	return Template{htmlTpl: htmlTpl}, nil
}

// 负责将 HTML 模板渲染到 HTTP 响应中
func (t Template) Execute(w http.ResponseWriter, data any) {
	var buf bytes.Buffer

	err := t.htmlTpl.Execute(&buf, data)
	if err != nil {
		// 自己处理错误
		log.Printf("executing template: %v", err)
		http.Error(w, "There was an error executing the template.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	_, err = w.Write(buf.Bytes())
	if err != nil {
		fmt.Printf("writing response: %v", err)
	}

}

func Must(t Template, err error) Template {
	if err != nil {
		panic(err)
	}

	return t
}
