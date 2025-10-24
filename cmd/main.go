package main

import "github.com/innovatechsoft/taller-task/internal/router"

func main() {

	e := router.NewRouter()
	e.Logger.Fatal(e.Start(":8077"))
}
