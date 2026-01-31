package routers

import (
	"beego_blog1/controllers"
	"github.com/beego/beego/v2/server/web"
)

// init 函数在程序启动时自动执行，用于初始化路由配置
func init() {
	// 设置根路径（"/"）和 "/home" 路径，映射到 BlogController 的 Home 方法
	web.Router("/", &controllers.BlogController{}, "*:Home")
	web.Router("/home", &controllers.BlogController{}, "*:Home")

	// 映射 "/article" 到 BlogController 的 Article 方法（文章列表页）
	web.Router("/article", &controllers.BlogController{}, "*:Article")

	// 将 "/detail" 错误映射到了 About 方法（应该是 Detail 方法，建议修改）
	web.Router("/detail", &controllers.BlogController{}, "*:Detail")

	// 映射 "/about" 到 BlogController 的 About 方法（关于页面）
	web.Router("/about", &controllers.BlogController{}, "*:About")

	// 映射 "/timeline" 到 BlogController 的 Timeline 方法（时间轴页面）
	web.Router("/timeline", &controllers.BlogController{}, "*:Timeline")

	// 映射 "/resource" 到 BlogController 的 Resource 方法（资源页面）
	web.Router("/resource", &controllers.BlogController{}, "*:Resource")

	// 映射 "/comment" 到 BlogController 的 Comment 方法，仅允许 POST 请求（发布评论）
	web.Router("/comment", &controllers.BlogController{}, "post:Comment")

	web.Router("/testsession", &controllers.TestSessionController{})

	web.Router("/admin/delete", &controllers.AdminController{}, "get:Delete")

	// 启用 AdminController 的自动路由（如 /admin/article 会调用 Article 方法）
	web.AutoRouter(&controllers.AdminController{})
}
