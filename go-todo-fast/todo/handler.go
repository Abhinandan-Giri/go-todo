package todo

import (
	"context"
	"encoding/json"
	"go-todo-fast/db"
	"log"
	"time"

	routing "github.com/qiangxue/fasthttp-routing"
	"github.com/valyala/fasthttp"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func getCollection() *mongo.Collection {
	return db.Client.Database("gotodo").Collection("todos")
}

func createTodo(c *routing.Context) error {

	var t Todo
	if err := json.Unmarshal(c.PostBody(), &t); err != nil {
		c.SetStatusCode(fasthttp.StatusBadRequest)
		c.Write([]byte(err.Error()))
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	t.ID = primitive.NewObjectID()

	collection := getCollection()
	_, err := collection.InsertOne(ctx, t)
	if err != nil {
		c.SetStatusCode(fasthttp.StatusInternalServerError)
		c.Write([]byte("Failed to insert"))
		return nil
	}
	log.Println("Todo inserted with Id:", t.ID.Hex())

	return writeJSON(c, t)
}

func getTodos(c *routing.Context) error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := getCollection()
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		c.SetStatusCode(fasthttp.StatusInternalServerError)
		c.Write([]byte("Failed to fetch data"))
		return nil
	}
	defer cursor.Close(ctx)

	var todos []Todo
	for cursor.Next(ctx) {
		var t Todo
		cursor.Decode(&t)
		todos = append(todos, t)
	}

	return writeJSON(c, todos)
}

func getTodo(c *routing.Context) error {
	paramId := c.Param("id")
	objId, _ := primitive.ObjectIDFromHex(paramId)

	filter := bson.M{"_id": objId}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var todo Todo
	collection := getCollection()
	if err := collection.FindOne(ctx, filter).Decode(&todo); err != nil {
		c.SetStatusCode(fasthttp.StatusInternalServerError)
		c.Write([]byte("Failed to fetch todo"))
		return nil
	}
	return writeJSON(c, todo)
}

func updateTodo(c *routing.Context) error {

	paramId := c.Param("id")
	objId, _ := primitive.ObjectIDFromHex(paramId)

	var t Todo
	if err := json.Unmarshal(c.PostBody(), &t); err != nil {
		log.Print("Error Parsing body")
	}
	filter := bson.D{{Key: "_id", Value: objId}}
	update := bson.M{"$set": bson.M{"title": t.Title, "completed": t.Completed}}

	ctx, close := context.WithTimeout(context.Background(), 5*time.Second)
	defer close()

	collection := getCollection()
	_, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		c.SetStatusCode(fasthttp.StatusInternalServerError)
		c.Write([]byte("Failed to update"))
		return nil
	}
	t.ID = objId
	return writeJSON(c, t)
}

func deleteTodo(c *routing.Context) error {
	paramId := c.Param("id")
	objId, _ := primitive.ObjectIDFromHex(paramId)
	filter := bson.M{"_id": objId}

	ctx, close := context.WithTimeout(context.Background(), 5*time.Second)
	defer close()

	collection := getCollection()
	_, err := collection.DeleteOne(ctx, filter)

	if err != nil {
		c.SetStatusCode(fasthttp.StatusInternalServerError)
		c.Write([]byte("Failed to delete"))
	}
	return writeJSON(c, "Todo deleted successfully")
}

func writeJSON(c *routing.Context, data interface{}) error {
	c.SetContentType("application/json")
	return json.NewEncoder(c).Encode(data)
}
