package main

import (
	"context"
	"log"

	"url-shortener/handler"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func main() {
	dbUrl := "postgres://postgres:postgres@localhost:5432/urlshortener"
	conn, err := pgx.Connect(context.Background(), dbUrl)
	if err != nil {
		log.Fatal("Ошибка подключения к БД")
	}

	err = conn.Ping(context.Background())
	if err != nil {
		log.Fatal("ошибка подключения к БД:", err)
	}

	_, err = conn.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS urlshortener (
		id SERIAL PRIMARY KEY,
		long_link TEXT NOT NULL,
		short_link TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT NOW()
		);
	`)

	r := gin.Default()

	linkHandler := handler.NewHandler(conn)

	r.POST("/shorten", linkHandler.CreateLink)
	r.GET("/:path", linkHandler.Redirect)

	r.Run(":8085")
}
