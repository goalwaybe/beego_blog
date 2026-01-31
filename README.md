

# 博客系统

基于 Go 语言和 Beego 框架开发的现代化博客系统。

## 项目概述

这是一个功能完整的博客系统，提供了前后台管理功能。系统采用 MVC 架构设计，包含用户管理、文章发布、分类管理、评论系统等核心功能。

## 技术栈

### 后端
- **语言**: Go 1.x+
- **框架**: Beego
- **数据库**: (通过 models 层支持多种数据库)
- **模板引擎**: Beego 内置模板引擎

### 前端
- **UI 框架**: LayUI
- **富文本编辑器**: UEditor
- **图标库**: Font Awesome
- **JavaScript**: jQuery
- **CSS 框架**: 自定义 CSS + 动画库

## 项目结构

```
├── conf/                    # 配置文件目录
│   └── app.conf            # 应用配置文件
├── controllers/            # 控制器层
│   ├── admin.go           # 后台管理控制器
│   ├── base.go            # 基础控制器
│   └── blog.go            # 博客控制器
├── models/                 # 数据模型层
│   ├── user.go            # 用户模型
│   ├── post.go            # 文章模型
│   ├── category.go        # 分类模型
│   ├── comment.go         # 评论模型
│   └── config.go          # 配置模型
├── routers/               # 路由配置
│   └── router.go          # 路由文件
├── static/                # 静态资源
│   ├── css/              # 样式文件
│   ├── js/               # JavaScript文件
│   ├── images/           # 图片资源
│   ├── plug/             # 第三方插件
│   │   ├── font-awesome/ # 图标库
│   │   ├── layui/        # LayUI框架
│   │   └── ueditor/      # 富文本编辑器
│   └── upload/           # 上传文件目录
├── views/                 # 视图模板
│   ├── admin/            # 后台管理模板
│   └── blog/             # 博客前端模板
├── tests/                 # 测试文件
├── util/                  # 工具函数
├── main.go               # 应用入口文件
├── go.mod                # Go模块定义
└── go.sum                # Go模块校验
```

## 功能特性

### 前台功能
- 博客首页展示
- 文章分类浏览
- 文章详情查看
- 评论系统
- 关于页面
- 时间线展示
- 资源分享

### 后台功能
- 用户登录/登出
- 文章管理（增删改查）
- 分类管理
- 系统配置
- 评论管理

### 特色功能
- 完整的富文本编辑器支持
- 多文件上传功能
- 响应式设计
- 代码高亮显示
- 表情包支持

## 安装与部署

### 环境要求
- Go 1.13+
- Git

### 安装步骤

1. 克隆仓库
```bash
git clone <repository-url>
cd beego_blog2
```

2. 安装依赖
```bash
go mod download
```

3. 配置数据库
   编辑 `conf/app.conf` 文件，配置数据库连接信息。

4. 运行应用
```bash
go run main.go
```

5. 访问应用
   打开浏览器访问 `http://localhost:8080`

## 配置说明

### 主要配置文件
- `conf/app.conf`: 应用配置文件，包含数据库连接、端口设置等

### 静态资源配置
- 所有静态资源位于 `static/` 目录下
- 上传文件存储于 `static/upload/` 目录

## 开发说明

### 添加新功能
1. 在 `models/` 中添加数据模型
2. 在 `controllers/` 中添加控制器
3. 在 `routers/router.go` 中配置路由
4. 在 `views/` 中添加对应的模板文件

### 测试
运行测试：
```bash
go test ./...
```

## 许可证

本项目采用 MIT 许可证。详见 LICENSE 文件。

## 贡献指南

1. Fork 本仓库
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 联系方式

如有问题或建议，请提交 Issue 或通过相关渠道联系项目维护者。

---

**注意**: 本项目为学习目的而开发，可用于个人博客搭建或作为 Beego 框架学习参考。