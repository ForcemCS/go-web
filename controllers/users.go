package controllers

import (
	"fmt"
	"net/http"
)

type Users struct {
	Templates struct {
		New Template
	}
}

// 展示注册页面
func (u Users) New(w http.ResponseWriter, r *http.Request) {

	var data struct {
		Email string
	}

	data.Email = r.FormValue("email")

	u.Templates.New.Execute(w, data)
}

func (u Users) Create(w http.ResponseWriter, r *http.Request) {

	// 1.解析表单
	err := r.ParseForm()
	if err != nil {
		http.Error(
			w,
			"Unable to parse from submission",
			http.StatusBadRequest,
		)

		return
	}

	// 2.获取表单数据
	email := r.PostForm.Get("email")
	password := r.PostForm.Get("password")

	// 3.简单检查表单数据

	if email == "" || password == "" {
		http.Error(
			w, "Email and password are required.", http.StatusBadRequest,
		)

		return
	}

	// 4.返回测试结果
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	fmt.Fprintf(w, "Email: %s\n", email)
	fmt.Fprintln(w, "Password received successfully.")

}
