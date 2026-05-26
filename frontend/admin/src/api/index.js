import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '@/router'
import { useAuthStore } from '@/stores/auth'

const api = axios.create({
  baseURL: '/api/v1/admin',
  timeout: 15000
})

api.interceptors.request.use(config => {
  const auth = useAuthStore()
  if (auth.token) {
    config.headers.Authorization = `Bearer ${auth.token}`
  }
  return config
})

api.interceptors.response.use(
  response => {
    const data = response.data
    if (data.code === 401) {
      const auth = useAuthStore()
      auth.clearAuth()
      router.push('/login')
      ElMessage.error(data.msg || '认证失败，请重新登录')
      return Promise.reject(new Error(data.msg))
    }
    return data
  },
  error => {
    ElMessage.error('网络请求失败')
    return Promise.reject(error)
  }
)

export default api
