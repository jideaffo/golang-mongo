package main

import (
	"net/http"
	"context"

	"github.com/jideaffo/golang-mongo/controllers"
	"github.com/julienschmidt/httprouter"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	//import controllers
)

func main(){
	r:=httprouter.New() // New router instance
	uc:=controllers.NewUserController(getService)
	r.GET("/user/:id", uc.GetUser)
	r.POST("/user", uc.CreateUser)
	r.DELETE("/user/:id", uc.DeleteUser)
	
	http.ListenAndServe("localhost:8080", r)
}

func getSession() *mongo.Client {
	client, _:=mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
	defer func(){
		if err:= client.Disconnect(ctx); err!=nil{
			panic(err)
		}
	}()

	return client
}