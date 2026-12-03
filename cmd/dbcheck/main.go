package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

	_ "github.com/lib/pq"
)

func main() {
	fmt.Println("参数数量:", len(os.Args))
	//1.检查命令行参数
	if len(os.Args) < 2 {
		log.Fatal("用法:go run ./cmd/dbcheck add 或者 go run ./cmd/dbcheck get 编号")
	}
	action := os.Args[1]
	var wantID int64
	if action == "get" {
		if len(os.Args) < 3 {
			log.Fatal("get后要写编号")
		}
		var err error
		wantID, err = strconv.ParseInt(os.Args[2], 10, 64)
		if err != nil {
			log.Fatal("编号必须是数字")
		}
	} else if action != "add" {
		log.Fatal("未知命令:只能是add或get")
	}
	//2.连接数据库
	dsn := fmt.Sprintf("postgres://notes_user:%s@127.0.0.1:5432/notes_practice?sslmode=disable",
		os.Getenv("NOTES_DB_PASSWORD"))

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	switch action {
	//3.add:在Go里面给notes新增行
	case "add":
		var id int64
		err = db.QueryRow("INSERT INTO notes(title,topic) VALUES($1,$2) RETURNING id", "按钮的'active'状态", "CSS").Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("已保存,编号:", id)
	//4.get:在Go里面查询行并且把结果读进Go变量
	case "get":
		var id int64
		var title string
		var topic string
		err = db.QueryRow("SELECT id,title,topic FROM notes WHERE id=$1", wantID).Scan(&id, &title, &topic)
		if err == sql.ErrNoRows {
			fmt.Println("没有这条记录")
			return
		} else if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d | %s | %s \n", id, title, topic)
	}
}
