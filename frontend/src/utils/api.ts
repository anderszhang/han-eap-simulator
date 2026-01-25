import axios from 'axios'

// Create axios instance
const api = axios.create({
  baseURL: '',  // In development, this will use relative URLs
  timeout: 10000
})

// Add request interceptor to include basic auth
api.interceptors.request.use(
  (config: any) => {
    // Skip auth for login endpoint
    if (!config.url?.includes('/api/login')) {
      const userData = localStorage.getItem('user')
      if (userData) {
        const user = JSON.parse(userData)
        const authCredentials = btoa(`${user.username}:123456`) // In production, use proper token
        ;(config as any).headers = {
          ...(config as any).headers,
          Authorization: `Basic ${authCredentials}`
        }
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
  (response: any): any => {
    return response
  },
  (error: any) => {
    return Promise.reject(error)
  }
)

// API methods
export const apiGet = (url: string, config?: any): Promise<any> => {
  return api.get(url, config)
}

export const apiPost = (url: string, data?: any, config?: any): Promise<any> => {
  return api.post(url, data, config)
}

export const apiPut = (url: string, data?: any, config?: any): Promise<any> => {
  return api.put(url, data, config)
}

export const apiDelete = (url: string, config?: any): Promise<any> => {
  return api.delete(url, config)
}

export default api