// Package templates 负责管理和提供应用程序的 HTML 模板资源。
//
// 使用 Go 标准库 embed 将 HTML 模板嵌入可执行文件，
// 供 views 包在应用程序启动时加载和解析。
//
// 模板资源包括：
//   - 公共页面布局
//   - 导航栏和页脚
//   - 用户注册页面
//   - 首页和其他静态页面
package templates
