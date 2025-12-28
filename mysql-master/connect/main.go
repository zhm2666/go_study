package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := `root:123456@tcp(127.0.0.1:3306)/practice`
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); err != nil {
		panic(err)
	}
	fmt.Println("connect mysql success")
	db.SetMaxOpenConns(5)

	rand.Seed(time.Now().UnixNano())
	//
	res, err := db.Exec("insert into gap (val) values (?)", rand.Intn(1000))
	if err != nil {
		panic(err)
	}
	idx, _ := res.LastInsertId()
	affects, _ := res.RowsAffected()
	fmt.Println("last index:", idx, "affected rows:", affects)

	// 获取一条连接
	row := db.QueryRow("select val from gap where id = ?", 10828)
	var v int
	// 释放一条连接
	row.Scan(&v)
	fmt.Println("v:", v)

	rows, err := db.Query("select * from gap")
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	for rows.Next() {
		var i, val int
		rows.Scan(&i, &val)
		fmt.Println("i=", i, " val=", val)
	}
}
