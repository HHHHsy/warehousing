<template>
    <div class="login-container">
        <!-- 顶部悬浮的 Toast 提示框 -->
        <Transition name="toast">
            <div v-if="toast.show" class="toast-message" :class="toast.type">
                <span class="toast-icon">
                    <!-- 成功 SVG 图标 -->
                    <svg v-if="toast.type === 'success'" xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path>
                        <polyline points="22 4 12 14.01 9 11.01"></polyline>
                    </svg>
                    <!-- 警告/错误 SVG 图标 -->
                    <svg v-else xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                        <circle cx="12" cy="12" r="10"></circle>
                        <line x1="12" y1="8" x2="12" y2="12"></line>
                        <line x1="12" y1="16" x2="12.01" y2="16"></line>
                    </svg>
                </span>
                <span >{{ toast.message }}</span>
            </div>
        </Transition>

        <div class="login-card">
            <div class="card-header">
                <h2>欢迎回来</h2>
                <p class="subtitle">登录到您的账户</p>
            </div>
            <form @submit.prevent="handleLogin" class="login-form">
                <div class="input-group">
                    <div class="input-wrapper">
                        <span class="icon">
                            <!-- 用户名 SVG 图标 -->
                            <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                                <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
                                <circle cx="12" cy="7" r="4"></circle>
                            </svg>
                        </span>
                        <input 
                            type="text" 
                            id="userName" 
                            v-model="form.userName" 
                            placeholder="用户名"
                            required>
                    </div>
                </div>
                <div class="input-group">
                    <div class="input-wrapper">
                        <span class="icon">
                            <!-- 密码 SVG 图标 -->
                            <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                                <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                                <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
                            </svg>
                        </span>
                        <input 
                            type="password" 
                            id="password" 
                            v-model="form.password" 
                            placeholder="密码"
                            required>
                    </div>
                </div>
                <button type="submit" class="submit-btn" :disabled="loading">
                    <span v-if="loading" class="spinner"></span>
                    {{ loading ? '登录中...' : '立即登录' }}
                </button>
            </form>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { LoginModel } from '../../wailsjs/go/users/UsersApp';
import router from '../router';

const form = ref({
    userName: '',
    password: '',
})

// Toast 状态管理
const toast = ref({
    show: false,
    message: '',
    type: 'error' // 'error' | 'success'
})
let toastTimeout: ReturnType<typeof setTimeout> | null = null

// 显示 Toast 方法
const showToast = (message: string, type: 'error' | 'success' = 'error') => {
    toast.value = { show: true, message, type }
    if (toastTimeout) clearTimeout(toastTimeout)
    // 3秒后自动消失
    toastTimeout = setTimeout(() => {
        toast.value.show = false
    }, 2000)
}

const loading = ref(false)

async function handleLogin() {
    if(!form.value.password || !form.value.userName) {
        showToast('请输入用户名和密码', 'error')
        return
    }
    loading.value = true

    try{
        const res = await LoginModel({
            username: form.value.userName,
            password: form.value.password,
        })
        if(res.success) {
            showToast('登录成功！', 'success')
            form.value.userName = ''
            form.value.password = ''
            setTimeout(() => {
                // 使用 replace 替换 push，防止用户通过后退键返回登录页
                router.replace('/warehousing')
            },1000)
        } else {
            showToast(res.message, 'error')
        }
    } catch (error) {
        console.error('调用 Go 方法失败',error)
        showToast('网络错误，请稍后重试', 'error')
    } finally {
        loading.value = false
    }
}
</script>

<style scoped>
.login-container {
  flex: 1;
  width: 100vw;
  display: flex;
  justify-content: center;
  align-items: center;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%); /* 更加现代清新的渐变色 */
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
}

.login-card {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(10px); /* 毛玻璃效果 */
  padding: 40px 45px;
  border-radius: 16px;
  box-shadow: 0 15px 35px rgba(0, 0, 0, 0.1), 0 5px 15px rgba(0, 0, 0, 0.05);
  width: 380px;
  border: 1px solid rgba(255, 255, 255, 0.5);
  transition: transform 0.3s ease;
}

.login-card:hover {
  transform: translateY(-5px);
}

.card-header {
  text-align: center;
  margin-bottom: 35px;
}

.card-header h2 {
  margin: 0;
  color: #2d3748;
  font-size: 28px;
  font-weight: 700;
  letter-spacing: 1px;
}

.subtitle {
  color: #718096;
  font-size: 14px;
  margin-top: 8px;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
}

.icon {
  position: absolute;
  left: 15px;
  font-size: 18px;
  color: #a0aec0;
  pointer-events: none; /* 防止图标影响点击输入框 */
}

.input-wrapper input {
  width: 100%;
  padding: 14px 15px 14px 45px; /* 左侧留出图标空间 */
  border: 2px solid #e2e8f0;
  border-radius: 10px;
  font-size: 15px;
  color: #2d3748;
  background-color: #f7fafc;
  transition: all 0.3s ease;
  box-sizing: border-box;
}

.input-wrapper input::placeholder {
  color: #a0aec0;
}

.input-wrapper input:focus {
  outline: none;
  border-color: #667eea;
  background-color: #ffffff;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.2);
}

/* ====== Toast 提示框样式 ====== */
.toast-message {
  position: fixed;
  top: 40px;
  left: 50%;
  transform: translateX(-50%);
  padding: 12px 24px;
  border-radius: 50px; /* 胶囊形状 */
  font-size: 15px;
  font-weight: 500;
  display: flex;
  align-items: center;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.15);
  z-index: 1000;
  pointer-events: none; /* 不阻挡下方点击 */
}

.toast-message.error {
  background-color: #fff5f5;
  color: #e53e3e;
  border: 1px solid #feb2b2;
}

.toast-message.success {
  background-color: #f0fff4;
  color: #38a169;
  border: 1px solid #9ae6b4;
}

.toast-icon {
  margin-right: 8px;
  font-size: 16px;
  display: flex;
}

/* Toast Vue 过渡动画 */
.toast-enter-active,
.toast-leave-active {
  transition: all 0.4s cubic-bezier(0.68, -0.55, 0.265, 1.55); /* 带有弹性的动画 */
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  top: 0px;
  transform: translate(-50%, -20px);
}

.submit-btn {
  width: 100%;
  padding: 14px;
  margin-top: 10px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 10px;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 1px;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  justify-content: center;
  align-items: center;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.4);
}

.submit-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.5);
}

.submit-btn:active:not(:disabled) {
  transform: translateY(1px);
  box-shadow: 0 2px 10px rgba(102, 126, 234, 0.4);
}

.submit-btn:disabled {
  background: #cbd5e0;
  cursor: not-allowed;
  box-shadow: none;
  transform: none;
}

.spinner {
  width: 18px;
  height: 18px;
  border: 3px solid rgba(255,255,255,0.3);
  border-radius: 50%;
  border-top-color: #fff;
  animation: spin 1s ease-in-out infinite;
  margin-right: 10px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>