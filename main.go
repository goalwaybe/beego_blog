package main

import (
	"beego_blog1/models"
	_ "beego_blog1/routers"
	"github.com/beego/beego/v2/server/web"
	_ "github.com/go-sql-driver/mysql"
)

func init() {
	models.Init()
}

func main() {

	web.Run()
}
