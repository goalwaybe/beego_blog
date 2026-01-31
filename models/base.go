package models

import (
	"github.com/beego/beego/v2/client/orm" // Beego ORM库，用于数据库操作
	"github.com/beego/beego/v2/server/web" // Beego 配置模块，用于读取配置文件
)

// Init 初始化数据库连接和模型注册
func Init() {
	// 从配置文件中读取到数据库连接参数
	dbhost, _ := web.AppConfig.String("dbhost")         // 数据库主机地址
	dbport, _ := web.AppConfig.String("dbport")         // 数据库端口
	dbuser, _ := web.AppConfig.String("dbuser")         // 数据库用户名
	dbpassword, _ := web.AppConfig.String("dbpassword") // 数据库密码
	dbname, _ := web.AppConfig.String("dbname")         // 数据库名称

	// 如果未配置端口，默认使用 3306
	if dbport == "" {
		dbport = "3306"
	}

	// 构建 MySQL DSN 连接字符串
	dsn := dbuser + ":" + dbpassword + "@tcp(" + dbhost + ":" + dbport + ")/" + dbname + "?charset=utf8&loc=Asia%2FShanghai"

	// 注册默认数据库连接
	orm.RegisterDataBase("default", "mysql", dsn)

	// 注册模型，供 ORM 使用(注意: 需要提前定义这些模型结构体)
	orm.RegisterModel(new(User), new(Category), new(Post), new(Config), new(Comment))
}

// TableName 返回带有前缀的表名
func TableName(str string) string {
	prefix, _ := web.AppConfig.String("dbprefix") // 获取表前缀
	return prefix + str
}
