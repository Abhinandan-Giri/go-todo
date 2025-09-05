package todo

import (
	routing "github.com/qiangxue/fasthttp-routing"
)

func Routes(router *routing.Router) {
	r := router.Group("/todos")

	r.Post("", createTodo)
	r.Get("", getTodos)
	r.Get("/<id>", getTodo)
	r.Put("/<id>", updateTodo)
	r.Delete("/<id>", deleteTodo)
}
