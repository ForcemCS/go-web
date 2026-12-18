package main

import (
	"html/template"
	"os"
)

type Profile struct {
	City string
}

type User struct {
	Name     string
	Age      int
	Balance  float64
	Roles    []string
	Profile  Profile
	Settings map[string]string
	IsVIP    bool
}

func main1() {
	user := User{
		Name:    "Bob",
		Age:     25,
		Balance: 100.3,
		Roles:   []string{"玩家", "工会管理员"},
		Profile: Profile{City: "曼谷"},
		Settings: map[string]string{
			"preferred-language": "tha",
		},
		IsVIP: true,
	}

	tpl, err := template.ParseFiles("cmd/exp/hello.gohtml")

	if err != nil {
		panic(err)
	}

	if err := tpl.Execute(os.Stdout, user); err != nil {
		panic(err)
	}
}
