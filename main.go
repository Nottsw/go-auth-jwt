package main

import (
	"auth/handler"
	"auth/repository"
	"auth/usecase"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	_ = godotenv.Load() // โหลดไฟล์ .env
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5433/postgres?sslmode=disable"
	}
	var db *sql.DB
	var err error

	// retry connect 10 ครั้ง รอครั้งละ 2 วินาที
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dbURL)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Waiting for DB to be ready... (%d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	db, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS info_user (
	 	id SERIAL PRIMARY KEY,
	 	username TEXT UNIQUE NOT NULL,
	 	password TEXT NOT NULL,
		activate BOOLEAN DEFAULT FALSE,
    	created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	 )`)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewUserRepository(db)
	uc := usecase.NewAuthUsecase(repo)
	h := handler.NewAuthHandler(uc)

	app := fiber.New()

	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("test ok")
	})

	app.Post("/register", h.Register())
	app.Post("/login", h.Login())
	app.Get("/protected", h.Protected())

	fmt.Println("✅ READY: test endpoint should be available at /test")
	log.Fatal(app.Listen(":8000"))
}
