package main

import (
	"log"
	"time"

	"github.com/cexdex/backend/internal/config"
	"github.com/cexdex/backend/internal/db"
	"github.com/cexdex/backend/internal/models"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	log.Println("Database connected successfully!")

	pairs := []models.Pair{
		{
			ID:          "bsc_0x1b54cd932b6b751803c996cbef36280b53795f81",
			Network:     "bsc",
			BaseToken:   `{"address": "0xbb4cdb9cbd36b01bd1cbaebf2de08d9173bc095c", "symbol": "WBNB", "name": "Wrapped BNB", "decimals": 18}`,
			QuoteToken:  `{"address": "0xe9e7cea3dedca5984780bafc599bd69add087d56", "symbol": "BUSD", "name": "BUSD Token", "decimals": 18}`,
			BaseSymbol:  "WBNB",
			QuoteSymbol: "BUSD",
			DEX:         "PancakeSwap",
			PoolAddress: "0x1b54cd932b6b751803c996cbef36280b53795f81",
			CreatedAt:   time.Now(),
		},
		{
			ID:          "bsc_0xf0750c373ebbb3baeef7e03d8300caad1983d67c",
			Network:     "bsc",
			BaseToken:   `{"address": "0x0e09fabb73bd3ade0a17ecc321fd13a19e81ce82", "symbol": "CAKE", "name": "PancakeSwap Token", "decimals": 18}`,
			QuoteToken:  `{"address": "0xe9e7cea3dedca5984780bafc599bd69add087d56", "symbol": "BUSD", "name": "BUSD Token", "decimals": 18}`,
			BaseSymbol:  "CAKE",
			QuoteSymbol: "BUSD",
			DEX:         "PancakeSwap",
			PoolAddress: "0xf0750c373ebbb3baeef7e03d8300caad1983d67c",
			CreatedAt:   time.Now(),
		},
	}

	tokens := []models.Token{
		{
			ID:      "bsc_0xbb4cdb9cbd36b01bd1cbaebf2de08d9173bc095c",
			Network: "bsc",
			Address: "0xbb4cdb9cbd36b01bd1cbaebf2de08d9173bc095c",
			Symbol:  "WBNB",
			Name:    "Wrapped BNB",
		},
		{
			ID:      "bsc_0xe9e7cea3dedca5984780bafc599bd69add087d56",
			Network: "bsc",
			Address: "0xe9e7cea3dedca5984780bafc599bd69add087d56",
			Symbol:  "BUSD",
			Name:    "BUSD Token",
		},
	}

	for _, token := range tokens {
		if err := database.Create(&token).Error; err != nil {
			log.Printf("Failed to insert token %s: %v", token.ID, err)
		} else {
			log.Printf("Inserted token %s", token.ID)
		}
	}

	for _, pair := range pairs {
		if err := database.Create(&pair).Error; err != nil {
			log.Printf("Failed to insert pair %s: %v", pair.ID, err)
		} else {
			log.Printf("Inserted pair %s", pair.ID)
		}
	}

	log.Println("Seeding completed!")
}
