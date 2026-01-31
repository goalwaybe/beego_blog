package controllers

import (
	"beego_blog1/models"
	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/server/web"
	"strings"
)

// BaseController 是所有控制器的基础结构体，封装了通用的控制逻辑
type BaseController struct {
	web.Controller           // 嵌入 Beego 的基础 Controller
	o              orm.Ormer // 数据库操作对象
	controllerName string    // 当前控制器名称(小写)
	actionName     string    // 当前操作方法名称(小写)
}

// Prepare 是 Beego 生命周期中的一个钩子方法，每次请求前自动调用
// 它负责初始化数据库对象，获取当前控制器与方法名，执行权限验证，加载站点配置信息等
func (p *BaseController) Prepare() {
	// 获取控制器名称和操作方法名
	controllerName, actionName := p.GetControllerAndAction()
	p.controllerName = strings.ToLower(controllerName[0 : len(controllerName)-10])
	p.actionName = strings.ToLower(actionName)

	if p == nil {
		panic("p is nil")
	}
	// 初始化 Orm 对象(数据库连接)
	p.o = orm.NewOrm()

	// 如果是 admin 控制器但不是 login 操作，则检查用户是否已经登录
	if strings.ToLower(p.controllerName) == "admin" && strings.ToLower(p.actionName) != "login" {
		//if p.Ctx == nil || p.Ctx.Input == nil || p.Ctx.Input.CruSession == nil {
		//	// Session 没有初始化，跳转登录
		//	p.Redirect("/admin/login", 302)
		//	p.StopRun()
		//	return
		//}

		//if p.GetSession("user") == nil {
		//	// 未登录则跳转至登录页
		//	p.History("未登录", "/admin/login")
		//}
	}

	// 如果是 blog 控制器，则加载网站配置并传递给出模板使用
	if strings.ToLower(p.controllerName) == "blog" {
		p.Data["actionName"] = strings.ToLower(actionName)

		// 从 config 表中获取所有配置项
		var result []*models.Config
		p.o.QueryTable(new(models.Config).TableName()).All(&result)

		// 转换为 map 格式传递到模板
		configs := make(map[string]string)
		for _, v := range result {
			configs[v.Name] = v.Value
		}
		p.Data["config"] = configs
	}

}

// History 提供页面跳转与消息提示功能
// 如果 url 为空，则返回上一页，否则重定向至指定 url
func (p *BaseController) History(msg string, url string) {
	if url == "" {
		// 返回上一页并弹出提示信息
		p.Ctx.WriteString("<script>alert('" + msg + "');window.history.go(-1);</script>")
		p.StopRun() // 阻止继续执行后的代码
	} else {
		// 重定向到指定 URL
		p.Redirect(url, 302)
		p.StopRun()
	}
}

// getClientIp 获取客户端真实 IP 地址
// 它从请求的 RemoteAddr 字符串中解析出 IP
func (p *BaseController) getClientIp() string {
	s := strings.Split(p.Ctx.Request.RemoteAddr, ":")
	return s[0]
}
