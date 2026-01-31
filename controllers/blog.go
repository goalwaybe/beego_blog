package controllers

import (
	"beego_blog1/models"
	"beego_blog1/util"
	"time"
)

type BlogController struct {
	BaseController
}

// list 博客文章列表页处理函数（用于展示文章列表，可用于首页、资源页等）
func (c *BlogController) list() {
	var (
		page     int                // 当前页码
		pagesize int            = 6 // 每页显示文章数量
		offset   int                // 查询偏移量（用于分页）
		list     []*models.Post     // 当前页的文章列表
		hots     []*models.Post     // 热门文章列表（按浏览量排序）
		cateId   int                // 分类ID（用于筛选分类）
		keyword  string             // 关键词（用于搜索标题）
	)

	// 获取所有分类，并传给模板用于显示分类筛选
	var categorys []*models.Category
	c.o.QueryTable(new(models.Category).TableName()).All(&categorys)
	c.Data["cates"] = categorys

	// 获取当前页码，如果小于 1 默认设置为第 1 页
	if page, _ = c.GetInt("page"); page < 1 {
		page = 1
	}
	offset = (page - 1) * pagesize // 计算分页偏移

	// 创建文章表的查询对象
	query := c.o.QueryTable(new(models.Post).TableName())

	// 根据控制器的 actionName（如 resource 或 home）来筛选文章类型
	if c.actionName == "resource" {
		query = query.Filter("types", 0) // 资源文章
	} else {
		query = query.Filter("types", 1) // 普通博文
	}

	// 如果设置了分类 ID，则加上分类过滤条件
	if cateId, _ = c.GetInt("cate_id"); cateId != 0 {
		query = query.Filter("category_id", cateId)
	}

	// 如果设置了关键词，则加上模糊搜索条件（按标题包含关键字）
	keyword = c.GetString("keyword")
	if keyword != "" {
		query = query.Filter("title__contains", keyword)
	}

	// 回填搜索条件（前端搜索保持用）
	c.Data["cate_id"] = cateId
	c.Data["title"] = keyword

	// 获取热门文章（按浏览量倒序，限制前 10 条）
	query.OrderBy("-views").Limit(10, 0).All(&hots)

	// 如果是首页请求，优先显示置顶文章
	if c.actionName == "home" {
		query = query.Filter("is_top", 1)
	}

	// 获取符合条件的文章总数，用于分页计算
	count, _ := query.Count()
	c.Data["count"] = count

	// 按创建时间倒序，分页查询文章列表
	query.OrderBy("-created").Limit(pagesize, offset).All(&list)

	// 传递数据给模板
	c.Data["list"] = list // 当前文章列表
	c.Data["pagebar"] = util.NewPager(
		page,
		int(count),
		pagesize,
		"/"+c.actionName,
		true,
	).ToString()

	c.Data["hots"] = hots // 热门文章列表
}

// Home 博客首页控制器方法，用于处理首页请求
func (c *BlogController) Home() {
	// 从配置表中读取名为 "start" 的配置项（用于判断系统是否开启）
	config := models.Config{Name: "start"}
	c.o.Read(&config, "Name") // 根据字段 "Name" 读取记录（等价于 WHERE name = 'start'）

	// 获取分类 ID 为 2 的文章（比如“公告”类文章）作为通知信息
	var notices []*models.Post
	c.o.QueryTable(new(models.Post).
		TableName()).
		Filter("category_id", 2). // 过滤分类为 2 的文章
		All(&notices)             // 取出全部结果存入 notices 切片

	// 把通知内容传递给模板渲染
	c.Data["notices"] = notices

	// 判断配置值是否为 "1"，如果不是，则系统处于维护状态
	if config.Value != "1" {
		c.Ctx.WriteString("系统维护....")
		return
	}
	// 调用 list 方法处理列表展示逻辑（分页、热门文章等）
	c.list()

	// 设置模板路径，最终渲染模板文件：views/blog/home.html
	c.TplName = c.controllerName + "/home.html"
}

// Article 博客文章列表页面控制器方法
func (c *BlogController) Article() {
	// 调用通用的文章列表处理函数，处理分页、分类筛选、关键词搜索等逻辑
	c.list()
	// 设置当前页面要渲染的模板为 article.html
	//最终路径为 views/blog/article.html（假设 controllerName 为 "blog"）
	c.TplName = c.controllerName + "/article.html"
}

// Detail 显示文章详情页
func (c *BlogController) Detail() {
	// 从请求中获取文章 ID 参数（例如：/detail?id=3）
	if id, _ := c.GetInt("id"); id != 0 {
		// 根据 ID 构建 Post 对象，读取数据库中的对应文章数据
		post := models.Post{Id: id}
		c.o.Read(&post)       // 读取 post 记录（主键查询）
		c.Data["post"] = post // 将文章数据传递给模板使用（模板中可用 {{.post}}）

		// 查询该文章对应的评论数据
		comments := []*models.Comment{}
		query := c.o.QueryTable(new(models.Comment).TableName()).Filter("post_id", id)
		query.All(&comments)          // 获取所有评论
		c.Data["comments"] = comments // 传递评论数据到模板

		// 查询所有分类（用于页面显示分类导航等）
		categorys := []*models.Category{}
		c.o.QueryTable(new(models.Category).TableName()).All(&categorys)
		c.Data["cates"] = categorys

		// 查询点击量最高的 10 篇文章，作为热门推荐
		var hots []*models.Post
		querys := c.o.QueryTable(new(models.Post).TableName()).Filter("types", 1)
		querys.OrderBy("-views").Limit(10, 0).All(&hots)
		c.Data["hots"] = hots // 传递热门文章到模板
	}

	// 设置模板路径为 detail.html，例如：views/blog/detail.html
	c.TplName = c.controllerName + "/detail.html"
}

// About 显示“关于我们”页面
func (c *BlogController) About() {
	// 创建一个 Post 实例，并指定 ID 为 1，假设 ID=1 是“关于我们”的文章内容
	post := models.Post{Id: 1}

	// 从数据库中读取 ID=1 的文章内容，填充到 post 结构体中
	// 这里是通过主键（Id）查询，也就是说必须 post.Id 事先赋值
	c.o.Read(&post)

	// 将查询到的 post 内容传递给模板，模板中可以使用 {{.post.Title}} 等访问
	c.Data["post"] = post

	// 设置模板文件路径，渲染视图页面 about.html
	// 实际路径为：views/blog/about.html（假设 controllerName 是 "blog"）
	c.TplName = c.controllerName + "/about.html"
}

// Timeline 用于展示时间线页（资源页），如技术文章或资料类内容。
func (c *BlogController) Timeline() {
	// 调用公共的 list() 方法，加载文章列表、分页数据、热门文章等
	c.list()
	// 设置模板名称为 resource.html（位于 controllerName 文件夹下）
	// 通常这个模板展示资源或时间线形式的文章内容
	c.TplName = c.controllerName + "/resource.html"
}

// Resource 资源
func (c *BlogController) Resource() {
	c.list()
	c.TplName = c.controllerName + "/resource.html"
}

// Comment 用于处理用户提交的评论
func (c *BlogController) Comment() {
	// 创建一个 Comment 结构体，用于保存用户提交的评论数据
	Comment := models.Comment{}
	// 从请求中获取评论者的用户名，例如表单字段 name="username"
	Comment.Username = c.GetString("username")
	// 获取评论内容
	Comment.Content = c.GetString("content")
	// 获取用户的 IP 地址，便于记录来源
	Comment.Ip = c.getClientIp()
	// 获取评论所属的文章 ID（post_id），并转换为 int 类型
	Comment.PostId, _ = c.GetInt("post_id")

	// 设置评论的创建时间为当前时间
	Comment.Created = time.Now()

	// 将 Comment 对象插入数据库
	if _, err := c.o.Insert(&Comment); err != nil {
		// 如果插入失败，记录错误信息，并跳转回历史页面
		c.History("发布评价失败"+err.Error(), "")
	} else {
		// 插入成功，返回提示
		c.History("发布评价成功", "")
	}
}
