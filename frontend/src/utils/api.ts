import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse, InternalAxiosRequestConfig, AxiosHeaders } from 'axios'

const api: AxiosInstance = axios.create({
  baseURL: '',
  timeout: 10000
})

api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const configUrl = config.url as string | undefined
    if (configUrl && !configUrl.includes('/api/login')) {
      const userData = localStorage.getItem('user')
      if (userData) {
        const user = JSON.parse(userData)
        const authCredentials = btoa(`${user.username}:123456`)
        const headers = new AxiosHeaders()
        headers.set('Authorization', `Basic ${authCredentials}`)
        if (config.headers) {
          Object.entries(config.headers).forEach(([key, value]) => {
            headers.set(key, value as string)
          })
        }
        config.headers = headers
      }
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

api.interceptors.response.use(
  (response: AxiosResponse) => {
    return response
  },
  (error: any) => {
    if (error.response && error.response.status === 401) {
      localStorage.removeItem('user')
      window.location.href = '/'
    }
    return Promise.reject(error)
  }
)

export default api

export const apiGet = (url: string, config?: AxiosRequestConfig): Promise<AxiosResponse> => {
  return api.get(url, config)
}

export const apiPost = (url: string, data?: any, config?: AxiosRequestConfig): Promise<AxiosResponse> => {
  return api.post(url, data, config)
}

export const apiPut = (url: string, data?: any, config?: AxiosRequestConfig): Promise<AxiosResponse> => {
  return api.put(url, data, config)
}

export const apiDelete = (url: string, config?: AxiosRequestConfig): Promise<AxiosResponse> => {
  return api.delete(url, config)
}
