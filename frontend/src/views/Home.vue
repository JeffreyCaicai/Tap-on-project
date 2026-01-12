<template>
  <div class="app-container">
    <!-- 背景动画 -->
    <div class="bg-animation">
      <div class="circle circle-1"></div>
      <div class="circle circle-2"></div>
      <div class="circle circle-3"></div>
    </div>

    <main class="main-content">
      <!-- Logo -->
      <div class="logo-section">
        <div class="logo-icon">📱</div>
        <h1 class="logo-text">TapOn</h1>
        <p class="logo-subtitle">NFC 互动抽奖平台</p>
      </div>

      <!-- 活动卡片 -->
      <div class="campaign-card" v-if="campaign">
        <div class="campaign-badge">进行中</div>
        <h2 class="campaign-title">{{ campaign.name }}</h2>
        <p class="campaign-desc">{{ campaign.description }}</p>
        <div class="campaign-prizes">
          <span v-for="r in campaign.rewards" :key="r.id" class="prize-tag">{{ r.name }}</span>
        </div>
      </div>

      <!-- 登录表单 -->
      <div class="login-section">
        <h3 class="login-title">输入手机号参与抽奖</h3>
        <div class="input-group">
          <div class="input-prefix">+86</div>
          <input type="tel" v-model="phone" class="phone-input" 
                 placeholder="请输入手机号" maxlength="11" @keyup.enter="handleLogin">
        </div>
        <button class="btn-primary" @click="handleLogin" :disabled="loading">
          <span>{{ loading ? '登录中...' : '立即参与' }}</span>
          <span v-if="!loading">→</span>
        </button>
      </div>

      <!-- 底部链接 -->
      <div class="footer-links">
        <router-link to="/rewards" class="link-item">我的奖励</router-link>
        <span class="link-divider">|</span>
        <a href="#" class="link-item" @click.prevent="showRules = true">活动规则</a>
      </div>
    </main>

    <!-- 规则弹窗 -->
    <div class="modal" v-if="showRules" @click.self="showRules = false">
      <div class="modal-content">
        <div class="modal-header">
          <h3>活动规则</h3>
          <button class="modal-close" @click="showRules = false">&times;</button>
        </div>
        <div class="modal-body">
          <ul class="rules-list">
            <li>1. 必须在指定户外屏幕前通过 NFC 触发参与</li>
            <li>2. 每人每天最多参与 {{ campaign?.daily_limit || 3 }} 次</li>
            <li>3. 每人活动期间最多中奖 {{ campaign?.win_limit || 2 }} 次</li>
            <li>4. 中奖后请在 7 天内领取奖励</li>
            <li>5. 最终解释权归活动主办方所有</li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { campaignApi, userApi, nfcApi } from '../api'

const router = useRouter()
const route = useRoute()

const phone = ref('')
const campaign = ref(null)
const loading = ref(false)
const showRules = ref(false)

onMounted(async () => {
  // 检查 session token
  const token = route.query.token
  if (token) {
    localStorage.setItem('session_token', token)
  }

  // 加载活动
  try {
    const res = await campaignApi.active()
    if (res.data.success) {
      campaign.value = res.data.data
    }
  } catch (e) {
    console.error('Load campaign error:', e)
  }

  // 已登录用户
  const user = JSON.parse(localStorage.getItem('user') || 'null')
  if (user) {
    phone.value = user.phone
  }
})

async function handleLogin() {
  if (!/^1[3-9]\d{9}$/.test(phone.value)) {
    alert('请输入正确的手机号')
    return
  }
  
  loading.value = true
  try {
    const res = await userApi.login(phone.value)
    if (res.data.success) {
      localStorage.setItem('user', JSON.stringify(res.data.data))
      
      // 绑定 session
      const token = localStorage.getItem('session_token')
      if (token) {
        await nfcApi.bind(token, res.data.data.id)
      }
      
      router.push('/activity')
    }
  } catch (e) {
    alert(e.response?.data?.message || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>
