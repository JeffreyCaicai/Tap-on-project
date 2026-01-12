import axios from 'axios'

const api = axios.create({
    baseURL: '/api',
    timeout: 10000,
    headers: { 'Content-Type': 'application/json' }
})

// NFC API
export const nfcApi = {
    validate: (nfcId) => api.post('/nfc/validate', { nfc_id: nfcId }),
    verify: (token) => api.get('/nfc/verify', { params: { token } }),
    bind: (token, userId) => api.post('/nfc/bind', { token, user_id: userId })
}

// User API
export const userApi = {
    login: (phone) => api.post('/user/login', { phone }),
    profile: (userId) => api.get('/user/profile', { params: { user_id: userId } })
}

// Campaign API
export const campaignApi = {
    active: () => api.get('/campaign/active'),
    eligibility: (userId, campaignId) =>
        api.get('/campaign/eligibility', { params: { user_id: userId, campaign_id: campaignId } }),
    participate: (userId, campaignId, sessionToken) =>
        api.post('/campaign/participate', { user_id: userId, campaign_id: campaignId, session_token: sessionToken })
}

// Reward API
export const rewardApi = {
    my: (userId) => api.get('/reward/my', { params: { user_id: userId } }),
    claim: (id, userId, claimInfo) => api.post(`/reward/claim/${id}`, { user_id: userId, claim_info: claimInfo })
}

// Admin API
export const adminApi = {
    stats: () => api.get('/admin/stats'),
    campaigns: () => api.get('/admin/campaigns'),
    createCampaign: (data) => api.post('/admin/campaigns', data),
    updateCampaign: (id, data) => api.put(`/admin/campaigns/${id}`, data),
    rewards: (campaignId) => api.get('/admin/rewards', { params: { campaign_id: campaignId } }),
    createReward: (data) => api.post('/admin/rewards', data),
    updateReward: (id, data) => api.put(`/admin/rewards/${id}`, data),
    users: () => api.get('/admin/users'),
    participations: () => api.get('/admin/participations')
}

export default api
