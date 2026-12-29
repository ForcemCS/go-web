// Package controllers 实现 MVC 架构中的控制器层（Controller）。
//
// 负责接收客户端的 HTTP 请求，解析请求参数，
// 调用模型层处理业务逻辑，并通过视图层渲染页面。
//
// 主要职责包括：
//   - 处理 HTTP 请求和响应
//   - 解析 URL 查询参数和表单数据
//   - 校验客户端输入
//   - 调用模型层处理业务逻辑
//   - 调用视图层渲染 HTML 页面
//   - 处理错误和页面重定向
package controllers
