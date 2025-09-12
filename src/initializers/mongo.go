package initializers

import (
	"log"
	"os"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/v2/mongo/otelmongo"
)

var MongoClient *mongo.Client

func ConnectToMongo() {
	var err error
	mongoURI := os.Getenv("MONGO_URL")
	if mongoURI == "" {
		log.Fatal("MONGO_URL not set")
	}

	clientOpts := options.
		Client().
		ApplyURI(mongoURI).
		SetMonitor(otelmongo.NewMonitor(),
	)

	MongoClient, err = mongo.Connect(clientOpts)
	if err != nil {
		log.Fatalf("failed to connect to mongo: %v", err)
	}

}
