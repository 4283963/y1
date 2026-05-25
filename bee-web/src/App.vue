<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { fetchLatestHiveData, extractHoney } from './api/hive.js'

const hives = ref([])
const lastUpdate = ref('')
const loading = ref(true)
const refreshTimer = ref(null)
const POLL_INTERVAL = 3000

const extractingId = ref(null)
const toast = ref({ visible: false, message: '', type: '' })
let toastTimer = null

function showToast(message, type = 'success') {
  toast.value = { visible: true, message, type }
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toast.value.visible = false
  }, 3000)
}

const alertCount = computed(() =>
  hives.value.filter(h => h.alert === true).length
)

const totalHives = computed(() => hives.value.length)

async function loadData() {
  try {
    const data = await fetchLatestHiveData()
    if (data && Array.isArray(data)) {
      const valid = data.filter(h => h && h.hive_id && typeof h.hive_id === 'string' && h.hive_id.trim() !== '')
      hives.value = valid
    }
    lastUpdate.value = new Date().toLocaleTimeString('zh-CN')
  } catch (err) {
    console.error('获取蜂箱数据失败:', err.message)
  } finally {
    loading.value = false
  }
}

async function handleExtract(hive) {
  if (extractingId.value) return
  if (!hive.weight || hive.weight <= 0) {
    showToast(`${hive.hive_id} 当前重量为 0，无需摇蜜`, 'error')
    return
  }

  const confirmed = window.confirm(
    `确认对蜂箱 ${hive.hive_id} 进行摇蜜登记？\n` +
    `当前产蜜量：${Number(hive.weight).toFixed(1)} kg\n` +
    `登记后重量将清零，记录一笔摇蜜日志。`
  )
  if (!confirmed) return

  extractingId.value = hive.hive_id
  try {
    const result = await extractHoney(hive.hive_id, '养蜂工人')
    showToast(`${hive.hive_id} 摇蜜 ${Number(result.honey_weight_kg).toFixed(1)} kg 登记成功！`, 'success')
    loadData()
  } catch (err) {
    showToast(err.response?.data?.error || '摇蜜登记失败', 'error')
  } finally {
    extractingId.value = null
  }
}

function formatTime(isoStr) {
  if (!isoStr || isoStr === '0001-01-01T00:00:00Z') return '--'
  const d = new Date(isoStr)
  if (isNaN(d.getTime())) return '--'
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function formatMetric(value, unit) {
  if (value === null || value === undefined || isNaN(value)) return `-- ${unit}`
  return `${Number(value).toFixed(1)} ${unit}`
}

onMounted(() => {
  loadData()
  refreshTimer.value = setInterval(loadData, POLL_INTERVAL)
})

onUnmounted(() => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
  }
  if (toastTimer) {
    clearTimeout(toastTimer)
  }
})
</script>

<template>
  <div>
    <header class="app-header">
      <h1 class="app-title">🐝 蜂箱远程监控大屏</h1>
      <p class="app-subtitle">实时监测温度 · 湿度 · 产蜜量 · 异常报警</p>
    </header>

    <div class="status-bar">
      <div class="status-item">
        <span class="status-dot" :class="{ alert: alertCount > 0 }"></span>
        <span>蜂箱总数: <strong>{{ totalHives }}</strong></span>
      </div>
      <div class="status-item">
        <span>正常: <strong style="color:#4ade80">{{ totalHives - alertCount }}</strong></span>
      </div>
      <div class="status-item">
        <span>报警: <strong :style="{ color: alertCount > 0 ? '#ef4444' : '#888' }">{{ alertCount }}</strong></span>
      </div>
      <div class="status-item">
        <span>更新时间: {{ lastUpdate || '--' }}</span>
      </div>
    </div>

    <transition name="toast">
      <div v-if="toast.visible" class="toast" :class="toast.type">
        {{ toast.message }}
      </div>
    </transition>

    <div v-if="loading && hives.length === 0" class="empty-state">
      <div class="empty-icon">⏳</div>
      <p>正在连接蜂箱数据...</p>
    </div>

    <div v-else-if="hives.length === 0" class="empty-state">
      <div class="empty-icon">📭</div>
      <p>暂无蜂箱数据，请确认 bee-agent 和 bee-service 已启动</p>
    </div>

    <div v-else class="hive-grid">
      <div
        v-for="(hive, idx) in hives"
        :key="hive.hive_id || `hive-${idx}`"
        class="hive-card"
        :class="{ alert: hive.alert, extracting: extractingId === hive.hive_id }"
      >
        <div class="hive-card-header">
          <span class="hive-id">{{ hive.hive_id }}</span>
          <span v-if="hive.alert" class="alert-badge">⚠️ 报警</span>
          <span v-else class="normal-badge">✓ 正常</span>
        </div>

        <div class="metric-row">
          <span class="metric-label"><span class="metric-icon">🌡️</span>温度</span>
          <span class="metric-value temp">{{ formatMetric(hive.temperature, '°C') }}</span>
        </div>

        <div class="metric-row">
          <span class="metric-label"><span class="metric-icon">💧</span>湿度</span>
          <span class="metric-value humidity">{{ formatMetric(hive.humidity, '%') }}</span>
        </div>

        <div class="metric-row">
          <span class="metric-label"><span class="metric-icon">🍯</span>产蜜量</span>
          <span class="metric-value weight">{{ formatMetric(hive.weight, 'kg') }}</span>
        </div>

        <div class="hive-card-footer">
          <span class="timestamp">更新: {{ formatTime(hive.timestamp) }}</span>
          <button
            class="extract-btn"
            :disabled="extractingId === hive.hive_id || (hive.weight && hive.weight <= 0)"
            @click="handleExtract(hive)"
          >
            <span v-if="extractingId === hive.hive_id">登记中...</span>
            <template v-else>
              <span class="extract-icon">🍯</span>
              <span>摇蜜登记</span>
            </template>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
