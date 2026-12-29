package main

import (
	"fmt"
	"net/http"

	"github.com/ForcemCS/go-web/controllers"
	"github.com/ForcemCS/go-web/templates"
	"github.com/ForcemCS/go-web/views"
	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	homeTpl := views.Must(views.ParseFS(
		templates.FS,
		"home.gohtml",
		"tailwind.gohtml",
	))
	r.Get("/", controllers.StaticHandler(homeTpl))

	var usersC controllers.Users // 但是此时userC.Templates.New 是一个接口类型的字段，值为nil
	// 启动时解析注册页面模板
	// usersC.Templates.New = views.Must(views.ParseFS(
	// 	templates.FS,
	// 	"signup.gohtml",
	// 	"tailwind.gohtml",
	// ))
	signupTpl := views.Must( //  此时signupTpl的数据类型是  views.Template
		views.ParseFS(
			templates.FS,
			"signup.gohtml",
			"tailwind.gohtml",
		),
	)

	usersC.Templates.New = signupTpl // 左边的类型是controllers.Template，右边的类型是views.templte,但是 views.Template 实现了 controllers.Template 接口，因此允许赋值

	r.Get("/signup", usersC.New)
	r.Post("/signup", usersC.Create)

	r.Get("/faq", controllers.FQA(
		views.Must(views.ParseFS(templates.FS, "faq.gohtml", "tailwind.gohtml"))))

	r.Get("/contact", controllers.StaticHandler(views.Must(views.ParseFS(templates.FS, "contact.gohtml", "tailwind.gohtml"))))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Page not found", http.StatusNotFound)
	})

	fmt.Println("Starting the server on :3000...")
	http.ListenAndServe(":3000", r)

}
