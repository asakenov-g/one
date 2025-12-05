package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SeedUsers вставляет тестовых пользователей в коллекцию "users"
func SeedUsers(client *mongo.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Выбираем базу данных
	db := client.Database("one")
	users := db.Collection("users")

	// Проверяем, есть ли уже документы
	count, err := users.CountDocuments(ctx, map[string]interface{}{})
	if err != nil {
		return err
	}
	if count > 0 {
		fmt.Println("Users already seeded, skipping...")
		return nil
	}

	// Вставляем тестовых пользователей
	_, err = users.InsertMany(ctx, []interface{}{
		map[string]interface{}{"_id": 1, "name": "Alice", "email": "alice@example.com"},
		map[string]interface{}{"_id": 2, "name": "Bob", "email": "bob@example.com"},
	})
	if err != nil {
		return err
	}

	fmt.Println("Users seeded successfully!")
	return nil
}

func main() {
	// Подключение к MongoDB
	uri := "mongodb://root:example@mongo:27017/admin"
	client, err := mongo.NewClient(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = client.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	// Запуск seed
	if err := SeedUsers(client); err != nil {
		log.Fatal(err)
	}
}
