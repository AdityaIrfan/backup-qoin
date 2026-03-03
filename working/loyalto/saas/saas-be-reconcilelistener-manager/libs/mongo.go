package libs

import (
	"context"
	"fmt"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// var ModelsDb *gorm.DB
var ModelsDb *mongo.Database

// var sqlDb *sql.DB
// var connString string

func init() {

}

func Connect() (*mongo.Database, error) {

	/*Connection MongoDB */

	clientOptions := options.Client()
	clientOptions.SetMaxPoolSize(50)
	clientOptions.ApplyURI("mongodb://" + os.Getenv("MONGO_USER") + ":" + os.Getenv("MONGO_PASSWORD") + "@" + os.Getenv("MONGO_HOST") + ":27017/" + os.Getenv("MONGO_AUTH"))
	client, err := mongo.NewClient(clientOptions)
	if err != nil {
		return nil, err
	}

	err = client.Connect(context.Background())
	if err != nil {
		return nil, err
	}
	fmt.Println("Connection Success")
	return client.Database(os.Getenv("MONGO_DB")), nil
}
