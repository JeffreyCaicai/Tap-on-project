import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import './styles/main.css'

// 路由配置
const routes = [
    { path: '/', name: 'Home', component: () => import('./views/Home.vue') },
    { path: '/activity', name: 'Activity', component: () => import('./views/Activity.vue') },
    { path: '/rewards', name: 'Rewards', component: () => import('./views/Rewards.vue') },
    { path: '/admin', name: 'Admin', component: () => import('./views/Admin.vue') },
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

const app = createApp(App)
app.use(router)
app.mount('#app')
