package handler

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

const hostURL = "127.0.0.1:8080/"

type CreateLinkRequest struct {
	Link string `json:"link"`
}

type Handler struct {
	db *pgx.Conn
}

func NewHandler(db *pgx.Conn) Handler {
	return Handler{
		db: db,
	}
}

func (h *Handler) CreateLink(c *gin.Context) {
	var req CreateLinkRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, "Неправильный запрос!")
		return
	}

	b := make([]byte, 6)
	rand.Read(b)
	shortLink := base64.URLEncoding.EncodeToString(b)[:6]

	_, err = h.db.Exec(c, "INSERT INTO urlshortener (long_link, short_link) VALUES ($1,$2)", req.Link, shortLink)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Произошла ошибка, попробуйте позже")
		return
	}

	c.JSON(http.StatusOK, gin.H{ // даем ответ клиенту
		"short": hostURL + shortLink,
		"long":  req.Link,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	shortLink := c.Param("path")
	//shortLink = strings.TrimPrefix(shortLink, "/")
	var longLink string

	row := h.db.QueryRow(c, "SELECT long_link FROM urlshortener WHERE short_link = $1", shortLink)
	//log.Println("короткая ссылка - ", shortLink)
	err := row.Scan(&longLink)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, "Ссылка не найдена")
			return
		}
		c.JSON(http.StatusInternalServerError, "Произошла ошибка, попробуйте позже")
		return
	}

}
