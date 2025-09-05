package main

import (
	"go-todo-fast/db"
	"go-todo-fast/todo"
	"log"

	"github.com/joho/godotenv"
	routing "github.com/qiangxue/fasthttp-routing"
	"github.com/valyala/fasthttp"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env vars")
	}
	db.Connect()
	r := routing.New()

	r.Get("/health", func(c *routing.Context) error {
		c.Write([]byte("Ok report"))
		return nil
	})

	todo.Routes(r)

	log.Println("Starting server on http://localhost:3333 ...")
	if err := fasthttp.ListenAndServe(":3333", r.HandleRequest); err != nil {
		log.Fatal(err)
	}

}
