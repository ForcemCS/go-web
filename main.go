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

	var usersC controllers.Users

	// 启动时解析注册页面模板
	usersC.Templates.New = views.Must(views.ParseFS(
		templates.FS,
		"signup.gohtml",
		"tailwind.gohtml",
	))

	r.Get("/signup", usersC.New)

	r.Get("/faq", controllers.FQA(
		views.Must(views.ParseFS(templates.FS, "faq.gohtml", "tailwind.gohtml"))))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Page not found", http.StatusNotFound)
	})

	fmt.Println("Starting the server on :3000...")
	http.ListenAndServe(":3000", r)

}
