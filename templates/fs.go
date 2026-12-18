package templates

import "embed"

//go:embed *.gohtml

// 把静态文件编译进二进制程序里的虚拟文件系统。
var FS embed.FS
