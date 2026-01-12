<template>
  <div class="admin-layout">
    <aside class="sidebar">
      <div class="logo">
        <span class="logo-icon">📱</span>
        <span class="logo-text">TapOn Admin</span>
      </div>
      <nav class="nav-menu">
        <a v-for="p in pages" :key="p.key" href="#" class="nav-item" 
           :class="{ active: currentPage === p.key }" @click.prevent="currentPage = p.key">
          <span class="nav-icon">{{ p.icon }}</span> {{ p.label }}
        </a>
      </nav>
    </aside>

    <main class="main-content">
      <header class="header">
        <h1>{{ currentPageLabel }}</h1>
        <router-link to="/" class="btn-link" target="_blank">查看前台</router-link>
      </header>

      <!-- Dashboard -->
      <section v-if="currentPage === 'dashboard'" class="page">
        <div class="stats-grid">
          <div v-for="s in statsData" :key="s.key" class="stat-card">
            <div class="stat-icon">{{ s.icon }}</div>
            <div class="stat-info">
              <div class="stat-value">{{ stats[s.key] || 0 }}</div>
              <div class="stat-label">{{ s.label }}</div>
            </div>
          </div>
        </div>
      </section>

      <!-- Campaigns -->
      <section v-if="currentPage === 'campaigns'" class="page">
        <div class="page-actions">
          <button class="btn-primary" @click="showCampaignModal = true">+ 新建活动</button>
        </div>
        <div class="table-container">
          <table class="data-table">
            <thead>
              <tr><th>ID</th><th>名称</th><th>每日限制</th><th>参与数</th><th>状态</th><th>操作</th></tr>
            </thead>
            <tbody>
              <tr v-for="c in campaigns" :key="c.id">
                <td>{{ c.id }}</td>
                <td>{{ c.name }}</td>
                <td>{{ c.daily_limit }}</td>
                <td>{{ c.participation_count }}</td>
                <td><span :class="['status-badge', `status-${c.status}`]">{{ c.status === 'active' ? '进行中' : '已停止' }}</span></td>
                <td>
                  <button class="btn-secondary btn-sm" @click="toggleCampaign(c)">
                    {{ c.status === 'active' ? '停止' : '启用' }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- Rewards -->
      <section v-if="currentPage === 'rewards'" class="page">
        <div class="page-actions">
          <button class="btn-primary" @click="showRewardModal = true">+ 添加奖品</button>
        </div>
        <div class="table-container">
          <table class="data-table">
            <thead>
              <tr><th>ID</th><th>名称</th><th>活动</th><th>类型</th><th>概率</th><th>库存</th><th>已发放</th></tr>
            </thead>
            <tbody>
              <tr v-for="r in rewards" :key="r.id">
                <td>{{ r.id }}</td>
                <td>{{ r.name }}</td>
                <td>{{ r.campaign_name }}</td>
                <td>{{ { physical: '实物', digital: '数字', none: '谢谢参与' }[r.type] }}</td>
                <td>{{ (r.probability * 100).toFixed(1) }}%</td>
                <td>{{ r.stock }}</td>
                <td>{{ r.won_count }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- Users -->
      <section v-if="currentPage === 'users'" class="page">
        <div class="table-container">
          <table class="data-table">
            <thead><tr><th>ID</th><th>手机号</th><th>昵称</th><th>参与</th><th>中奖</th></tr></thead>
            <tbody>
              <tr v-for="u in users" :key="u.id">
                <td>{{ u.id }}</td><td>{{ u.phone }}</td><td>{{ u.nickname }}</td>
                <td>{{ u.participation_count }}</td><td>{{ u.win_count }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- Logs -->
      <section v-if="currentPage === 'logs'" class="page">
        <div class="table-container">
          <table class="data-table">
            <thead><tr><th>ID</th><th>用户</th><th>活动</th><th>结果</th><th>奖品</th></tr></thead>
            <tbody>
              <tr v-for="l in logs" :key="l.id">
                <td>{{ l.id }}</td><td>{{ l.user_phone }}</td><td>{{ l.campaign_name }}</td>
                <td><span :class="['status-badge', `status-${l.result}`]">{{ l.result === 'win' ? '中奖' : '未中奖' }}</span></td>
                <td>{{ l.reward_name || '-' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { adminApi } from '../api'

const pages = [
  { key: 'dashboard', label: '数据概览', icon: '📊' },
  { key: 'campaigns', label: '活动管理', icon: '🎯' },
  { key: 'rewards', label: '奖品管理', icon: '🎁' },
  { key: 'users', label: '用户管理', icon: '👥' },
  { key: 'logs', label: '参与记录', icon: '📋' }
]

const statsData = [
  { key: 'total_users', label: '注册用户', icon: '👥' },
  { key: 'total_participations', label: '参与次数', icon: '🎮' },
  { key: 'total_wins', label: '中奖次数', icon: '🏆' },
  { key: 'win_rate', label: '中奖率', icon: '📈' }
]

const currentPage = ref('dashboard')
const stats = ref({})
const campaigns = ref([])
const rewards = ref([])
const users = ref([])
const logs = ref([])
const showCampaignModal = ref(false)
const showRewardModal = ref(false)

const currentPageLabel = computed(() => pages.find(p => p.key === currentPage.value)?.label)

onMounted(() => loadData())
watch(currentPage, loadData)

async function loadData() {
  try {
    if (currentPage.value === 'dashboard') {
      const res = await adminApi.stats()
      if (res.data.success) stats.value = res.data.data
    } else if (currentPage.value === 'campaigns') {
      const res = await adminApi.campaigns()
      if (res.data.success) campaigns.value = res.data.data || []
    } else if (currentPage.value === 'rewards') {
      const res = await adminApi.rewards()
      if (res.data.success) rewards.value = res.data.data || []
    } else if (currentPage.value === 'users') {
      const res = await adminApi.users()
      if (res.data.success) users.value = res.data.data || []
    } else if (currentPage.value === 'logs') {
      const res = await adminApi.participations()
      if (res.data.success) logs.value = res.data.data || []
    }
  } catch (e) {
    console.error(e)
  }
}

async function toggleCampaign(c) {
  await adminApi.updateCampaign(c.id, { status: c.status === 'active' ? 'inactive' : 'active' })
  loadData()
}
</script>
