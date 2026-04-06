package users

import "context"

// 拆分方法时需要定义包专属结构体
type UsersApp struct {
	ctx context.Context
}

// 专属包的初始化函数
func NewUsersApp() *UsersApp {
	return &UsersApp{}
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
func (a *UsersApp) LoginModel(input LoginInput) LoginResult {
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
