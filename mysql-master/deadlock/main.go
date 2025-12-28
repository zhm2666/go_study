package main

import (
	"math/rand"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/practice"
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)

	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 4; i++ {
		go (func(idx int) {
			for {
				db.MustExec("insert into gap(val) values (?)", rand.Intn(1000))
				db.MustExec("delete A from gap as A,(select id from gap order by id desc limit 9,1) as temp where A.id < temp.id")
				// fixed: 注释上一行，取消注释下一行；注意：在子查询中的 for update
				// db.MustExec("delete A from gap as A,(select id from gap order by id desc limit 9,1 for update) as temp where A.id < temp.id")
			}
		})(i)
	}
	time.Sleep(time.Hour)
}
