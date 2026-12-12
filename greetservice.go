package main

import "market-ruler/backend/pkg/logger"

type GreetService struct{}

// Greet 业务层日志示例：直接用 logger 包级函数，无需注入依赖
func (g *GreetService) Greet(name string) string {
	logger.With("module", "greet").Info("Greet 被调用", "name", name)
	return "Hello " + name + "!"
}
