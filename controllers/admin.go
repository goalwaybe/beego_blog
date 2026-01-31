package controllers

import (
	"beego_blog1/models"
	"beego_blog1/util"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type AdminController struct {
	BaseController
}

// Config 配置信息管理(展示和保存)
func (c *AdminController) Config() {
	// 定义一个 Config 配置模型切片，用于存储数据库中的所有配置信息
	var result []*models.Config

	// 查询 config 表中所有记录，保存到 result 中
	c.o.QueryTable(new(models.Config).TableName()).All(&result)

	// options 存储配置项的键值对(用于前端页面渲染)
	options := make(map[string]string)

	// mp 存储配置项的键到 Config 对象的映射(用于后续的更新操作)
	mp := make(map[string]*models.Config)

	// 遍历数据库中的配置数据，填充 options 和 mp 两个 map
	for _, v := range result {
		options[v.Name] = v.Value //用于页面展示
		mp[v.Name] = v            // 用于更新配置时查找已有记录
	}

	// 如果请求方法是 POST，说明是提交配置信息
	if c.Ctx.Request.Method == "POST" {
		// 定义需要处理的配置项 key 列表 (即允许修改或新增的配置项)
		keys := []string{"url", "title", "keywords", "description", "email", "start", "qq"}

		// 遍历这些 key, 从表中读取对应的值
		for _, key := range keys {
			val := c.GetString(key) // 从表单中获取值

			// 如果配置项在数据库中不存在，则新增
			if _, ok := mp[key]; !ok {
				options[key] = val                                // 立即反映到页面数据中
				c.o.Insert(&models.Config{Name: key, Value: val}) // 插入数据库
			} else {
				// 如果已存在，进行更新
				opt := mp[key]
				if _, err := c.o.Update(&models.Config{Id: opt.Id, Name: opt.Name, Value: val}); err != nil {
					continue // 更新失败则跳过
				}
			}
		}
		// 设置成功后记录后台操作历史(用于显示提示信息等)
		c.History("设置数据成功", "")
	}
	// 将配置信息传递给模板渲染(GET 或 POST 后展示)
	c.Data["config"] = options

	// 指定要渲染的模板路径(通常为 admin/config.hmtl)
	c.TplName = c.controllerName + "/config.html"
}

// Login 后台用户登录页面和登录逻辑处理
func (c *AdminController) Login() {
	// 如果是 POST 请求， 说明用户提交了登录表单
	if c.Ctx.Request.Method == "POST" {
		// 从请求中获取表单提交的用户名和密码
		username := c.GetString("username")
		password := c.GetString("password")

		// 创建一个用户对象，并用用户名作为查询条件从数据库中读取用户信息
		user := models.User{Username: username}
		c.o.Read(&user, "username") // 查询用户名对应的用户记录

		// 如果查询结果中用户密码为空，说明用户不存在
		if user.Password == "" {
			c.History("账号不存在", "") // 提示账号不存在
		}

		// 使用工具函数对用户提交的密码进行 MD5 加密，与数据库中存储的密码对比
		if util.Md5(password) != strings.Trim(user.Password, "") {
			c.History("密码错误", "") // 密码不匹配
		}

		// 更新用户最近登录 IP 地址和登录次数
		user.LastIp = c.getClientIp()         // 获取客户端 IP
		user.LoginCount = user.LoginCount + 1 // 登录次数加一

		// 尝试更新用户信息到数据库
		if _, err := c.o.Update(&user); err != nil {
			c.History("登录异常", "") // 更新失败提示异常
		} else {
			// 登录成功后保存用户信息到 session， 保持登录状态
			c.SetSession("user", user)

			c.History("登录成功", "/admin/main") // 登录成功后跳转到后台主页
		}

	}
	// 非 POST 请求首次访问时，渲染登录页面模板
	c.TplName = c.controllerName + "/login.html"
}

// Logout 实现管理员登出功能
func (c *AdminController) Logout() {
	c.DestroySession()                         // 销毁当前用户的会话，清除所有会话数据
	c.History("退出登录", "/admin/login.html") // 记录登出操作到历史日志，并重定向到登录页面
}

// About 单页
// 处理访问的 About 页面请求， 并返回简单文本响应 “About”
func (c *AdminController) About() {
	c.Ctx.WriteString("About")
}

// Index 后台首页
// 函数总结
// 查询文章数据并支持分页
// 支持按标题关键词搜索
// 支持按分类筛选
// 把查询结果和分页数据传递给模板进行展示
func (c *AdminController) Index() {
	// 获取所有分类，供筛选使用
	categorys := []*models.Category{}
	c.o.QueryTable(new(models.Category).TableName()).All(&categorys)
	c.Data["categorys"] = categorys // 把分类数据传给模板页面

	// 定义变量
	var (
		page     int                 // 当前页码
		pagesize int            = 20 // 每页显示数量
		offset   int                 // 数据偏移量
		list     []*models.Post      // 当前页的文章列表
		keyword  string              // 搜索关键词(文章标题)
		cateId   int                 // 分类 ID， 用于筛选
	)

	// 获取前端传递的搜索关键字和分类ID
	keyword = c.GetString("title")  // 通过文章标题关键词搜索
	cateId, _ = c.GetInt("cate_id") // 分类ID， 用于筛选

	// 获取当前页码，如果页码无效则默认设为第1页
	if page, _ = c.GetInt("page"); page < 1 {
		page = 1
	}
	offset = (page - 1) * pagesize // 计算偏移量(用于分页查询)

	// 查询文章表
	query := c.o.QueryTable(new(models.Post).TableName())

	// 如果设置了分类 ID，则加上分类过滤条件
	if cateId, _ = c.GetInt("cate_id"); cateId != 0 {
		query = query.Filter("category_id", cateId)
	}

	// 如果有搜索关键词，则添加模糊查询条件
	if keyword != "" {
		query = query.Filter("title__contains", keyword)
	}

	// 获取文章总数量(用于分页)
	count, _ := query.Count()

	// 如果有数据，进行分页查询，按置顶(is_top) 和创建时间排序
	if count > 0 {
		query.OrderBy("-is_top", "-created").Limit(pagesize, offset).All(&list)
	}

	// 把数据传递给模板
	c.Data["keyword"] = keyword // 搜索关键词(用于回显)
	c.Data["count"] = count     // 总数据条数
	c.Data["list"] = list       // 当前页文章列表
	c.Data["cate_id"] = cateId  // 当期选中的分类ID(用于回显)

	// 分页栏 HTML (使用工具方法生成)
	c.Data["pagebar"] = util.NewPager(
		page, int(count),
		pagesize,
		fmt.Sprintf("/admin/index.html?keyword=%s", keyword),
		true,
	).ToString()

	// 指定模板页面(比如： views/admin/list.html)
	c.TplName = c.controllerName + "/list.html"
}

// 主页
func (c *AdminController) Main() {
	// 调试用：取出 session 中的 user，并打印或使用（防止编译器报错）
	u := c.GetSession("user")
	fmt.Println("调试信息：Session user =", u)

	c.TplName = c.controllerName + "/main.tpl"
}

// Article 文章编辑页面(用于添加或编辑文章)
func (c *AdminController) Article() {
	// 1.获取所有分类，供页面选择分类用
	var categorys []*models.Category
	c.o.QueryTable(new(models.Category).TableName()).All(&categorys)

	//2. 获取 URL 中传递的文章ID参数(用于判断是否 “编辑”操作)
	id, _ := c.GetInt("id")
	if id != 0 {
		// 3. 如果ID不为0， 说明是编辑已有文章
		post := models.Post{Id: id} // 根据ID初始化 Post实体
		c.o.Read(&post)             // 从数据库读取该文章的内容
		c.Data["post"] = post       // 将文章数据传递给模板(页面渲染使用)
	}

	// 4.无论是新增还是编辑，都需要分类下拉选项
	c.Data["categorys"] = categorys

	//5. 设置要渲染的模板路径为 controllerName + "/_form.html"
	c.TplName = c.controllerName + "/_form.html"
}

// Upload 处理文件上传（例如图片）
func (c *AdminController) Upload() {
	// 获取上传的文件对象 f、文件头 h 和错误 err
	f, h, err := c.GetFile("upFilename")

	// 准备返回结果的 map，用于 JSON 响应
	result := make(map[string]interface{})

	// 用于保存最终生成的图片路径
	img := ""

	// 如果没有错误，继续处理文件
	if err == nil {
		// 拿到上传文件名的后缀名，例如：example.jpg -> jpg
		exStrArr := strings.Split(h.Filename, ".")
		exStr := strings.ToLower(exStrArr[len(exStrArr)-1])

		// 判断后缀是否是允许上传的图片格式
		if exStr != "jpg" && exStr != "png" && exStr != "gif" {
			result["code"] = 1
			result["message"] = "上传只能.jpg 或者 png 格式"
		} else {
			//确保上传目录的存在
			uploadDir := "static/upload"
			if err := os.MkdirAll(uploadDir, 0755); err != nil {
				result["code"] = 1
				result["message"] = "无法创建上传目录" + err.Error()
				c.Data["json"] = result
				c.ServeJSON()
				return
			}
		}
		// 构造文件保存路径，例如：static/upload/abc123.jpg
		img = "static/upload/" + util.UniqueId() + "." + exStr
		// 保存上传的文件到指定路径
		err = c.SaveToFile("upFilename", img)
		if err != nil {
			// 保存失败，返回错误信息
			result["code"] = 1
			result["message"] = "上传异常" + err.Error()
		} else {
			// 上传成功
			result["code"] = 0
			result["message"] = img // 返回保存后的文件路径
		}
	} else {
		// 获取文件失败，可能是没有上传文件
		result["code"] = 2
		result["message"] = "上传异常" + err.Error()
	}
	// 关闭文件资源（释放资源）
	defer f.Close()

	// 设置返回的 JSON 数据
	c.Data["json"] = result

	// 输出 JSON 响应到前端（如：AJAX 上传）
	c.ServeJSON()
}

// Save 处理新增或更新博文数据的逻辑
func (c *AdminController) Save() {
	// 创建一个 Post 模型实例
	post := models.Post{}

	// 设置默认的 UserId（这里写死为 1，可根据实际登录用户设定）
	post.UserId = 1

	// 从表单中获取数据，并赋值给 post 对应字段
	post.Title = c.GetString("title")        // 文章标题
	post.Content = c.GetString("content")    // 正文内容
	post.IsTop, _ = c.GetInt8("is_top")      // 是否置顶（1=是，0=否）
	post.Types, _ = c.GetInt8("types")       // 类型（可能是文章分类或标签）
	post.Tags = c.GetString("tags")          // 标签
	post.Url = c.GetString("url")            // 自定义 URL
	post.CategoryId, _ = c.GetInt("cate_id") // 分类 ID
	post.Info = c.GetString("info")          // 简要描述（摘要）
	post.Image = c.GetString("Image")        // 封面图片地址

	// 设置创建和更新时间为当前时间
	post.Created = time.Now()
	post.Updated = time.Now()

	// 获取 URL 或表单中提交的 ID 参数，判断是插入还是更新
	id, _ := c.GetInt("id")
	if id == 0 {
		// 如果没有 ID，表示是新增文章
		if _, err := c.o.Insert(&post); err != nil {
			c.History("博文插入数据错误"+err.Error(), "")
		} else {
			c.History("博文插入数据成功", "/admin/index.html")
		}
	} else {
		// 如果有 ID，表示是更新文章
		post.Id = id
		if _, err := c.o.Update(&post); err != nil {
			c.History("博文更新数据出错"+err.Error(), "")
		} else {
			c.History("博文更新成功", "/admin/index.html")
		}
	}
}

// Delete 处理后台删除文章的操作
func (c *AdminController) Delete() {

	//fmt.Println("34343")

	// 从请求中获取 id 参数（字符串），并转换成整数
	id, err := strconv.Atoi(c.GetString("id"))

	if err != nil {
		// 如果转换失败，说明参数格式错误，给出提示
		c.History("参数错误", "")
	} else {
		// 构造要删除的 Post 实例，通过 Id 指定删除对象
		if _, err := c.o.Delete(&models.Post{Id: id}); err != nil {
			// 删除失败，给出提示
			c.History("未能删除成功", "")
		} else {
			// 删除成功，跳转到后台列表页
			c.History("删除成功", "/admin/index.html")
		}
	}
}

// Category 类目管理页
func (c *AdminController) Category() {
	// 创建一个空的 Category 切片，用于接收查询结果
	categorys := []*models.Category{}
	// 使用 ORM 查询 category 表中所有记录，按 ID 倒序排序
	c.o.QueryTable(new(models.Category).TableName()).
		OrderBy("-id"). // 按 ID 倒序排列，最新的类目排在最前面
		All(&categorys) // 将结果赋值到 categorys 切片中

	// 将查询结果传递给模板使用
	c.Data["categorys"] = categorys

	// 设置模板文件路径，显示类目管理页面
	c.TplName = c.controllerName + "/category.tpl"
}

// Categoryadd 类目添加或编辑页面
func (c *AdminController) Categoryadd() {
	// 从请求中获取参数 id（表示要编辑的类目的 ID）
	id := c.GetString("id")
	// 如果 id 不为空，说明是编辑已有类目
	if id != "" {
		// 将 id 转换为整数
		intId, _ := strconv.Atoi(id)
		// 构造一个 Category 实例，并设置其 ID
		cate := models.Category{Id: intId}
		// 从数据库中读取该 ID 对应的类目信息，填充到 cate 中
		c.o.Read(&cate)
		// 将类目数据传递给模板，用于回显
		c.Data["cate"] = cate
	}
	// 设置渲染的模板文件路径
	c.TplName = c.controllerName + "/category_add.tpl"
}

// CategorySave 处理类目新增或更新保存操作
func (c *AdminController) CategorySave() {
	// 从请求中获取类目名称
	name := c.GetString("name")
	// 从请求中获取类目ID，用于判断是新增还是更新
	id := c.GetString("id")
	// 创建一个 Category 实例，准备赋值
	category := models.Category{}
	// 赋值类目名称
	category.Name = name
	// 设置更新时间为当前时间
	category.Updated = time.Now()

	if id == "" {
		// 如果 ID 为空，表示新增操作
		category.Created = time.Now() // 设置创建时间为当前时间
		// 使用 ORM 插入新数据
		if _, err := c.o.Insert(&category); err != nil {
			// 插入失败，提示错误
			c.History("插入分类数据错误", "")
		} else {
			// 插入成功，跳转到类目列表页面并提示成功
			c.History("插入分类数据成功", "/admin/category.html")
		}
	} else {
		// 如果 ID 不为空，表示更新操作
		intId, err := strconv.Atoi(id)
		if err != nil {
			// 转换失败，参数错误，提示并返回
			c.History("参数错误", "")
			return
		}
		// 赋值 ID，告诉 ORM 更新哪条记录
		category.Id = intId
		// 使用 ORM 更新数据, 只更新Name 和Updated 字段，避免覆盖Created 字段
		if _, err := c.o.Update(&category, "Name", "Updated"); err != nil {
			// 更新失败，提示错误
			c.History("更新分类数据出错", "")
		} else {
			// 更新成功，跳转到类目列表页面并提示成功
			c.History("更新分类成功", "/admin/category.html")
		}
	}
}

// CategoryDel 删除分类的处理函数
func (c *AdminController) CategoryDel() {
	// 从请求中获取字符串类型的 id，并尝试转换为整数
	id, err := strconv.Atoi(c.GetString("id"))

	if err != nil {
		// 如果转换失败，说明参数不合法，返回错误信息
		c.History("参数错误", "")
	} else {
		// 尝试根据 ID 删除对应的分类记录
		if _, err := c.o.Delete(&models.Category{Id: id}); err != nil {
			// 删除失败，可能是 ID 不存在或数据库错误
			c.History("未能删除成功", "")
		} else {
			// 删除成功，跳转到分类列表页面并提示成功
			c.History("删除成功", "/admin/category.html")
		}
	}
}

//func (c *AdminController) TestSession() {
//	// 写入固定值到 session
//	c.SetSession("test_key", "Hello Beego Session")
//
//	// 读取刚写入的值
//	val := c.GetSession("test_key")
//
//	// 输出读取到的值到页面
//	if val != nil {
//		c.Ctx.WriteString("Session 值是: " + val.(string))
//	} else {
//		c.Ctx.WriteString("Session 为空")
//	}
//}
