import axios from 'axios'

// Create axios instance
const api = axios.create({
  baseURL: '',  // In development, this will use relative URLs
  timeout: 10000
})

// Add request interceptor to include basic auth
api.interceptors.request.use(
  (config) => {
    // Skip auth for login endpoint
    if (!config.url.includes('/api/login')) {
      const userData = localStorage.getItem('user')
      if (userData) {
        const user = JSON.parse(userData)
        const credentials = btoa(`${user.username}:123456`) // In production, use proper token
        config.headers.Authorization = `Basic ${credentials}`
      }
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Add response interceptor to handle auth errors
api.interceptors.response.use(
  (response) => {
    return response
  },
  (error) => {
    if (error.response && error.response.status === 401) {
      localStorage.removeItem('user')
      window.location.href = '/'
    }
    return Promise.reject(error)
  }
)

export default api