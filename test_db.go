package main

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Try multiple connection string formats
	connections := []string{
		"host=localhost user=taskflow password=taskflow123 dbname=taskflow port=5433 sslmode=disable TimeZone=UTC",
		"host=127.0.0.1 user=taskflow password=taskflow123 dbname=taskflow port=5433 sslmode=disable",
		"postgres://taskflow:taskflow123@localhost:5433/taskflow?sslmode=disable",
		"postgres://taskflow:taskflow123@127.0.0.1:5433/taskflow?sslmode=disable",
	}

	for i, dsn := range connections {
		fmt.Printf("\nTrying connection #%d: %s\n", i+1, dsn)
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			fmt.Printf("❌ Failed: %v\n", err)
			continue
		}
		fmt.Println("✅ Connection successful!")
		sqlDB, _ := db.DB()
		sqlDB.Close()
		return
	}

	fmt.Println("\n❌ All connection attempts failed")
}
