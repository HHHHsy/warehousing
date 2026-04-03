import { createRouter, createWebHashHistory } from 'vue-router'
import LoginFrom from '../components/LoginFrom.vue'
import Warehousing from '../components/Warehousing.vue'

const routes = [
  { path: '/', component: LoginFrom },
  { path: '/warehousing', component: Warehousing }
]

// 注意：在 Wails 中，强烈建议使用 Hash 路由 (createWebHashHistory)
// 因为 Wails 使用的底层文件系统（file:// 或 wails://）对 History 路由支持不友好
const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

export default router