package util

import (
	"bytes"
	"fmt"
	"math"
	"strings"
)

type Pager struct {
	Page     int
	Totalnum int
	Pagesize int
	urlpath  string
	urlquery string
	nopath   bool
}

// 创建一个新的分页器对象
// 参数说明：
// - page:当前页码
// - totalnum ：总记录数
// - pagesize：每页显示的记录数
// - url: 当前页面的 URL(用于拼接分页链接)
// -nopath(可选)：是否使用 query 参数方式分页
func NewPager(page, totalnum, pagesize int, url string, nopath ...bool) *Pager {
	p := new(Pager)       // 创建一个新的 Paper 结构实例
	p.Page = page         // 当前页码
	p.Totalnum = totalnum //总记录数
	p.Pagesize = pagesize // 每页记录数

	// 分离 URL 的路径和查询参数部分(例如从 /list?page=2 中拆出 /list 和 ?page=2)
	arr := strings.Split(url, "?")
	p.urlpath = arr[0] // 基础路径部分
	if len(arr) > 1 {
		p.urlquery = "?" + arr[1] //如果有 query 参数，保留
	} else {
		p.urlquery = "" // 否则为空
	}

	// 是否不使用路径分页(默认 false),即控制分页链接样式
	// true 表示生成分页链接使用 ?page=2 形式
	// false 表示生成的分页链接使用 /page/2 形式
	if len(nopath) > 0 {
		p.nopath = nopath[0]
	} else {
		p.nopath = false
	}
	return p // 返回构造好的分页器对象
}

// 参数 page 表示目标页码
func (this *Pager) url(page int) string {
	if this.nopath {
		if this.urlquery != "" {
			return fmt.Sprintf("%s%s&page=%d", this.urlpath, this.urlquery, page)
		} else {
			return fmt.Sprintf("%s?page=%d", this.urlpath, page)
		}
	} else {
		return fmt.Sprintf("%s/page/%d%s", this.urlpath, page, this.urlquery)
	}
}

// ToString 返回分页 HTML 字符串 (适用 Layui 等分页组件)
// 用于在模板中插入分页链接，如上一页，1,2,3, 下一页等
func (this *Pager) ToString() string {
	//如果总条数不足以分页(即一页就能装下所有数据),则不返回分页 HTML
	if this.Totalnum <= this.Pagesize {
		return ""
	}

	var buf bytes.Buffer // 用于构造分页 HTML 字符串
	var from, to int     // 显示的页码区间 [from, to]
	var linknum = 10     // 最多显示多少个页码按钮
	var offset = 5       // 当前页在中间的偏移量
	var totalpage int    //总页数

	// 计算总页数 = 向上取整(总条数 + 每页条数)
	totalpage = int(math.Ceil(float64(this.Totalnum) / float64(this.Pagesize)))

	// 计算要显示的页码范围
	if totalpage < linknum {
		// 如果总页数不足 linknum 则全部显示
		from = 1
		to = totalpage
	} else {
		// 让当前页尽量出现在中间
		from = this.Page - offset
		to = from + linknum

		if from < 1 {
			// 起始页太小，修正为 1 起始
			from = 1
			to = from + linknum - 1
		} else if to > totalpage {
			// 结束页太大，修正为最后一页结尾
			to = totalpage
			from = totalpage - linknum + 1
		}
	}

	// ==== 上一页安按钮 ====
	if this.Page > 1 {
		// 如果不是第一页，显示 "上一页" 链接
		buf.WriteString(fmt.Sprintf("<a class=\"layui-laypage - prev \" href=\"%s \" > 上一页 </a></li>", this.url(this.Page-1)))
	} else {
		// 如果是第一页，不可点击
		buf.WriteString("<span>上一页</span>")
	}

	// ==== 首页(1...)按钮 ====
	if this.Page > linknum {
		// 当前页超出第一页显示范围，添加跳转首页链接
		buf.WriteString(fmt.Sprintf("<a href=\"%s\" class=\"laypage_first\">1...</a>", this.url(1)))
	}

	// ==== 中间的页码按钮 ====
	for i := from; i <= to; i++ {
		if i == this.Page {
			// 当前页高亮显示，不可点击
			buf.WriteString(fmt.Sprintf("<span class=\"layui-laypage-curr\"><em class=\"layui-laypage-em\"></em><em>%d</em></span>", i))
		} else {
			// 其他页可点击
			buf.WriteString(fmt.Sprintf("<a href=\"%s\">%d</a>", this.url(i), i))
		}
	}

	// ==== 末页(...N) 按钮 ====
	if totalpage > to {
		buf.WriteString(fmt.Sprintf("<a class=\"layui-last\"  href=\"%s\">末页</a>", this.url(totalpage)))
	}

	// ==== 下一页按钮 ====
	if this.Page < totalpage {
		buf.WriteString(fmt.Sprintf("<a class=\"layui-laypage-next\" href=\"%s\">下一页</a></li>", this.url(this.Page+1)))
	} else {
		buf.WriteString(fmt.Sprintf("<span>下一页</span>"))
	}

	// 返回构建好的分页 HTML 字符串
	return buf.String()
}
