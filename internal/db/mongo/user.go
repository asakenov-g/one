package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// User модель для MongoDB
type User struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Name  string             `bson:"name"`
	Email string             `bson:"email"`
}

// CollectionUsers возвращает коллекцию users
func CollectionUsers(client *mongo.Client, dbName string) *mongo.Collection {
	return client.Database(dbName).Collection("users")
}

// CreateUser добавляет нового пользователя
func CreateUser(client *mongo.Client, dbName string, u User) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	collection := CollectionUsers(client, dbName)
	return collection.InsertOne(ctx, u)
}

// GetUser возвращает пользователя по ID
func GetUser(client *mongo.Client, dbName string, id string) (User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	collection := CollectionUsers(client, dbName)

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return User{}, err
	}

	var user User
	err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	return user, err
}

// UpdateUser обновляет данные пользователя по ID
func UpdateUser(client *mongo.Client, dbName string, id string, update bson.M) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	collection := CollectionUsers(client, dbName)

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	return collection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": update})
}

// DeleteUser удаляет пользователя по ID
func DeleteUser(client *mongo.Client, dbName string, id string) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	collection := CollectionUsers(client, dbName)

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	return collection.DeleteOne(ctx, bson.M{"_id": objID})
}
