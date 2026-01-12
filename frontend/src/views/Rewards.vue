<template>
  <div class="app-container">
    <div class="bg-animation">
      <div class="circle circle-1"></div>
      <div class="circle circle-2"></div>
    </div>

    <header class="page-header">
      <router-link to="/" class="back-btn">←</router-link>
      <h1 class="page-title">我的奖励</h1>
      <div style="width: 40px"></div>
    </header>

    <!-- 未登录 -->
    <div v-if="!user" class="login-prompt">
      <div class="prompt-icon">🔐</div>
      <h3>请先登录查看奖励</h3>
      <router-link to="/" class="btn-primary">去登录</router-link>
    </div>

    <!-- 已登录 -->
    <div v-else class="rewards-section">
      <!-- 统计 -->
      <div class="stats-card">
        <div class="stat-item">
          <div class="stat-value">{{ rewards.length }}</div>
          <div class="stat-label">中奖次数</div>
        </div>
        <div class="stat-divider"></div>
        <div class="stat-item">
          <div class="stat-value">{{ pendingCount }}</div>
          <div class="stat-label">待领取</div>
        </div>
        <div class="stat-divider"></div>
        <div class="stat-item">
          <div class="stat-value">{{ claimedCount }}</div>
          <div class="stat-label">已领取</div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="tabs">
        <button v-for="t in tabs" :key="t.key" class="tab" 
                :class="{ active: currentTab === t.key }" @click="currentTab = t.key">
          {{ t.label }}
        </button>
      </div>

      <!-- 列表 -->
      <div class="rewards-list" v-if="filteredRewards.length">
        <div v-for="r in filteredRewards" :key="r.id" class="reward-card">
          <div class="reward-icon">{{ { physical: '📦', digital: '🎫' }[r.reward_type] || '🎁' }}</div>
          <div class="reward-info">
            <div class="reward-name">{{ r.reward_name }}</div>
            <div class="reward-campaign">{{ r.campaign_name }}</div>
          </div>
          <div class="reward-status">
            <button v-if="r.status === 'pending'" class="claim-btn" @click="openClaim(r)">领取</button>
            <span v-else class="status-badge claimed">已领取</span>
          </div>
        </div>
      </div>

      <div v-else class="empty-state">
        <div class="empty-icon">🎁</div>
        <p>暂无奖励记录</p>
        <router-link to="/activity" class="btn-primary">去抽奖</router-link>
      </div>
    </div>

    <!-- 领取弹窗 -->
    <div class="modal" v-if="showClaim" @click.self="showClaim = false">
      <div class="modal-content claim-modal">
        <div class="modal-header">
          <h3>领取奖励</h3>
          <button class="modal-close" @click="showClaim = false">&times;</button>
        </div>
        <div class="modal-body">
          <div class="reward-preview">
            <div class="reward-icon large">🎁</div>
            <h4>{{ claimReward?.reward_name }}</h4>
          </div>
          <form v-if="claimReward?.reward_type === 'physical'" class="claim-form">
            <div class="form-group">
              <label>收货人姓名</label>
              <input v-model="claimInfo.name" type="text" required>
            </div>
            <div class="form-group">
              <label>联系电话</label>
              <input v-model="claimInfo.phone" type="tel" required>
            </div>
            <div class="form-group">
              <label>收货地址</label>
              <textarea v-model="claimInfo.address" required></textarea>
            </div>
          </form>
          <div v-else class="digital-claim">
            <p>点击确认后，奖励将自动发放</p>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn-primary" @click="submitClaim">确认领取</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { rewardApi } from '../api'

const user = ref(null)
const rewards = ref([])
const currentTab = ref('all')
const showClaim = ref(false)
const claimReward = ref(null)
const claimInfo = ref({ name: '', phone: '', address: '' })

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'pending', label: '待领取' },
  { key: 'claimed', label: '已领取' }
]

const pendingCount = computed(() => rewards.value.filter(r => r.status === 'pending').length)
const claimedCount = computed(() => rewards.value.filter(r => r.status === 'claimed').length)
const filteredRewards = computed(() => {
  if (currentTab.value === 'all') return rewards.value
  return rewards.value.filter(r => r.status === currentTab.value)
})

onMounted(async () => {
  user.value = JSON.parse(localStorage.getItem('user') || 'null')
  if (user.value) {
    await loadRewards()
  }
})

async function loadRewards() {
  try {
    const res = await rewardApi.my(user.value.id)
    if (res.data.success) {
      rewards.value = res.data.data || []
    }
  } catch (e) {
    console.error(e)
  }
}

function openClaim(reward) {
  claimReward.value = reward
  claimInfo.value = { name: '', phone: '', address: '' }
  showClaim.value = true
}

async function submitClaim() {
  try {
    const info = claimReward.value.reward_type === 'physical' ? claimInfo.value : null
    await rewardApi.claim(claimReward.value.id, user.value.id, info)
    alert('领取成功！')
    showClaim.value = false
    await loadRewards()
  } catch (e) {
    alert(e.response?.data?.message || '领取失败')
  }
}
</script>
