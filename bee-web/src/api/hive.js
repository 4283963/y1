import axios from 'axios'

const API_BASE = 'http://localhost:8080/api'

export async function fetchLatestHiveData() {
  const resp = await axios.get(`${API_BASE}/hive-data/latest`)
  return resp.data.data
}

export async function fetchHiveHistory(hiveId, limit = 100) {
  const resp = await axios.get(`${API_BASE}/hive-data/${hiveId}/history`, {
    params: { limit }
  })
  return resp.data.data
}

export async function extractHoney(hiveId, operator = '') {
  const resp = await axios.post(`${API_BASE}/hive-data/extract-honey`, {
    hive_id: hiveId,
    operator: operator
  })
  return resp.data
}
