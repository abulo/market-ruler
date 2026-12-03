// Package main 是应用入口包，负责组装 Wails 应用、注册服务与窗口，并把前端构建产物内嵌进二进制。
//
// GreetService 以导出方法的形式暴露给前端：Wails 生成 bindings 后，前端可直接调用
// `GreetService.Greet(name)` 触发 Go 侧逻辑。
package main

// GreetService 示例服务：演示 Go 结构体方法如何通过 Wails 绑定暴露给前端。
// 结构体本身不持有状态，方法仅做纯函数式处理。
type GreetService struct{}

// Greet 根据传入的名字拼出一句问候语。
//
// 参数：
//   - name：前端输入框中的名字（空值时由前端兜底为 anonymous）。
//
// 返回值：供前端 toast 展示的问候文案。
func (g *GreetService) Greet(name string) string {
	return "Hello " + name + "!"
}
