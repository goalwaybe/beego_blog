package controllers

import "github.com/beego/beego/v2/server/web"

type TestSessionController struct {
	web.Controller
}

func (c *TestSessionController) Get() {
	c.SetSession("test_key", "test_value")
	v := c.GetSession("test_key")
	if v != nil {
		c.Ctx.WriteString("session value: " + v.(string))
	} else {
		c.Ctx.WriteString("session is empty")
	}
}
