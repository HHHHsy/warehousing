package main

import (
	"context"
	"fmt"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// 登录验证的结构体
type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// 登录返回的结构体
type LoginResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	UserId  int    `json:"userId,omitempty"`
}

// 登录方法
func (a *App) Login(input LoginInput) LoginResult {
	if input.Username == "hrxcy" && input.Password == "123456" {
		return LoginResult{
			Success: true,
			Message: "登录成功",
			UserId:  1,
		}
	}
	return LoginResult{
		Success: false,
		Message: "登录失败",
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) GetUserInfo() map[string]interface{} {
	return map[string]interface{}{
		"name": "hrxcy",
		"age":  28,
	}
}
