package main

import (
	"go-rest-api/database"
	"go-rest-api/handlers"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	postgresDB, err := database.InitPostgreSQL()
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}
	defer postgresDB.Close()

	mongoDB, err := database.InitMongoDB()
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer mongoDB.Close()

	err = database.CreateUserTable(postgresDB)
	if err != nil {
		log.Fatal("Failed to create user table:", err)
	}

	router := gin.Default()

	userHandler := handlers.NewUserHandler(postgresDB)
	router.POST("/users/create", userHandler.CreateUser)
	router.POST("/users/list", userHandler.GetAllUsers)
	router.POST("/users/detail", userHandler.GetUserByID)
	router.POST("/users/update", userHandler.UpdateUser)
	router.POST("/users/delete", userHandler.DeleteUser)

	productHandler := handlers.NewProductHandler(mongoDB)
	router.POST("/product/create", productHandler.CreateProduct)
	router.POST("/product/list", productHandler.GetAllProducts)
	router.POST("/product/detail", productHandler.GetProductByID)
	router.POST("/product/update", productHandler.UpdateProduct)
	router.POST("/product/delete", productHandler.DeleteProduct)

	log.Println("Server running on port 8080")
	router.Run(":8080")
}
