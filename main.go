package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type Note struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Topic string `json:"topic"`
}

type Input struct {
	Title string `json:"title"`
	Topic string `json:"topic"`
}

func main() {
	//1.连接服务器
	dsn := fmt.Sprintf("postgres://notes_user:%s@127.0.0.1:5432/notes_practice?sslmode=disable", os.Getenv("NOTES_DB_PASSWORD"))
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	//2.启动路由器
	router := newRouter(db)
	router.Run("127.0.0.1:8081")
}

func newRouter(db *sql.DB) *gin.Engine {
	router := gin.Default()
	router.Static("/web", "./frontend")

	router.GET("/api/notes", func(c *gin.Context) {
		getNotes(c, db)
	})

	router.POST("/api/notes", func(c *gin.Context) {
		postNote(c, db)
	})

	return router
}

// 3.GET,POST以及清理函数
func getNotes(c *gin.Context, db *sql.DB) {
	Notes, err := listNotes(db)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, Notes)
}

func postNote(c *gin.Context, db *sql.DB) {
	var input Input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cleanedtitle, errtitle := cleanTitle(input.Title)
	if errtitle != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": errtitle.Error()})
		return
	}
	cleanedtopic, errtopic := cleanTopic(input.Topic)
	if errtopic != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": errtopic.Error()})
		return
	}
	newNote, err := addNote(db, cleanedtitle, cleanedtopic)
	if err != nil {
		log.Println("写入数据库失败：", err)
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "写入失败"})
		return
	}
	c.IndentedJSON(http.StatusCreated, newNote)
}

func cleanTitle(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return cleaned, errors.New("标题不能为空")
	}
	return cleaned, nil
}

func cleanTopic(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return cleaned, errors.New("主题不能为空")
	}
	return cleaned, nil
}
