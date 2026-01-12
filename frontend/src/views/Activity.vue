<template>
  <div class="app-container activity-page">
    <div class="bg-animation">
      <div class="circle circle-1"></div>
      <div class="circle circle-2"></div>
    </div>

    <!-- 顶部导航 -->
    <header class="page-header">
      <router-link to="/" class="back-btn">←</router-link>
      <h1 class="page-title">{{ campaign?.name || '幸运大转盘' }}</h1>
      <router-link to="/rewards" class="rewards-btn">🎁</router-link>
    </header>

    <!-- 用户信息 -->
    <div class="user-info-bar" v-if="user">
      <div class="user-avatar">{{ user.nickname?.[0] || 'U' }}</div>
      <div class="user-details">
        <span class="user-name">{{ user.nickname }}</span>
        <span class="user-chances">今日剩余 <strong>{{ remaining }}</strong> 次</span>
      </div>
    </div>

    <!-- 转盘 -->
    <div class="wheel-section">
      <div class="wheel-container">
        <div class="wheel-lights">
          <div v-for="i in 12" :key="i" class="light"></div>
        </div>
        <div class="wheel" :style="{ transform: `rotate(${rotation}deg)` }"></div>
        <div class="wheel-center" @click="spin" :class="{ disabled: spinning || remaining <= 0 }">
          <div class="wheel-pointer"></div>
          <span class="spin-text">抽奖</span>
        </div>
      </div>
    </div>

    <!-- 奖品列表 -->
    <div class="prizes-section">
      <h3 class="section-title">🎁 奖品一览</h3>
      <div class="prizes-grid">
        <div v-for="(r, i) in rewards" :key="r.id" class="prize-card">
          <div class="prize-icon">{{ ['🏆','🎧','🎫','📱','🎁'][i % 5] }}</div>
          <div class="prize-name">{{ r.name }}</div>
          <div class="prize-probability">概率 {{ (r.probability * 100).toFixed(1) }}%</div>
        </div>
      </div>
    </div>

    <!-- 结果弹窗 -->
    <div class="modal" v-if="showResult" @click.self="showResult = false">
      <div class="modal-content result-modal">
        <div class="result-icon">{{ result?.result === 'win' ? '🎉' : '😢' }}</div>
        <h2 class="result-title">{{ result?.result === 'win' ? '恭喜中奖！' : '差一点就中了' }}</h2>
        <p class="result-desc">{{ result?.reward ? `您获得了：${result.reward.name}` : '别灰心，再试一次吧！' }}</p>
        <div class="result-actions">
          <button class="btn-secondary" @click="showResult = false">继续抽奖</button>
          <button v-if="result?.result === 'win'" class="btn-primary" @click="$router.push('/rewards')">查看奖励</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { campaignApi } from '../api'

const router = useRouter()

const user = ref(null)
const campaign = ref(null)
const rewards = ref([])
const remaining = ref(3)
const spinning = ref(false)
const rotation = ref(0)
const showResult = ref(false)
const result = ref(null)

onMounted(async () => {
  user.value = JSON.parse(localStorage.getItem('user') || 'null')
  if (!user.value) {
    router.push('/')
    return
  }

  // 加载活动
  try {
    const res = await campaignApi.active()
    if (res.data.success) {
      campaign.value = res.data.data
      rewards.value = res.data.data.rewards || []
    }
  } catch (e) {
    console.error(e)
  }

  // 检查资格
  await checkEligibility()
})

async function checkEligibility() {
  if (!campaign.value) return
  try {
    const res = await campaignApi.eligibility(user.value.id, campaign.value.id)
    if (res.data.success) {
      remaining.value = res.data.data.remaining_today
    }
  } catch (e) {
    console.error(e)
  }
}

async function spin() {
  if (spinning.value || remaining.value <= 0) return
  
  spinning.value = true
  
  try {
    const res = await campaignApi.participate(
      user.value.id, 
      campaign.value.id, 
      localStorage.getItem('session_token')
    )
    
    if (res.data.success) {
      result.value = res.data.data
      remaining.value = res.data.data.remaining_today
      
      // 动画
      const extraRotation = 360 * 5 + Math.random() * 360
      rotation.value += extraRotation
      
      setTimeout(() => {
        showResult.value = true
        spinning.value = false
      }, 4000)
    }
  } catch (e) {
    alert(e.response?.data?.message || '抽奖失败')
    spinning.value = false
  }
}
</script>
