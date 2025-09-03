package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Client
var DatabaseName string

func InitDB() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Impossible de charger le fichier .env (peut être ignoré si les variables sont définies ailleurs)")
	}
	dbScheme := os.Getenv("DB_SCHEME")     // ex: mongodb+srv
	dbUser := os.Getenv("DB_USER")         // ex: khairiddineboukadida
	dbPassword := os.Getenv("DB_PASSWORD") // ex: eniso123
	dbHost := os.Getenv("DB_HOST")         // ex: cluster0.qytm9.mongodb.net
	dbName := os.Getenv("DB_NAME")         // ex: khairiddineboukadida
	// optional: "user"
	mongoURI := fmt.Sprintf("%s://%s:%s@%s/%s", dbScheme, dbUser, dbPassword, dbHost, dbName)
	DatabaseName = os.Getenv("DB_NAME")

	if mongoURI == "" || DatabaseName == "" {
		log.Fatal("❌ Erreur : MONGODB_URI ou DATABASE_NAME non défini dans .env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("❌ Erreur de connexion à MongoDB :", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("❌ Impossible de ping MongoDB :", err)
	}

	DB = client
	fmt.Println("✅ Connecté à MongoDB avec succès !")
}
