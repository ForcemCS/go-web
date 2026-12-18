package controllers

import (
	"html/template"
	"net/http"

	"github.com/ForcemCS/go-web/views"
)

func StaticHandler(tpl views.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tpl.Execute(w, nil)
	}
}

func FQA(tpl views.Template) http.HandlerFunc {
	questions := []struct {
		Question string
		Answer   template.HTML
	}{
		{
			Question: "Is there a free version?",
			Answer:   "Yes! We offer a free trial for 30 days on any paid plans.",
		},
		{
			Question: "What are your support hours?",
			Answer:   "We have support staff answering emails 24/7, though response times may be a bit slower on weekends.",
		},
		{
			Question: "How do I contact support?",
			Answer:   `Email us - <a href="mailto:support@lenslocked.com">support@lenslocked.com</a>`,
		},
	}
	// questions 定义在外层函数中，但是内层匿名函数依然可以访问它。这种机制叫作闭包（Closure）。
	// 返回的匿名函数在每次 HTTP 请求到达时执行。
	// 多次请求会共享这份 questions 数据。
	// 当前数据只读，因此可以供多个请求并发读取
	return func(w http.ResponseWriter, r *http.Request) {
		tpl.Execute(w, questions)
	}
}
