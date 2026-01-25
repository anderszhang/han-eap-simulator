import axios, { AxiosInstance, InternalAxiosRequestConfig, AxiosHeaders } from 'axios'

const api: AxiosInstance = axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 10000
})

api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('token')
    if (token) {
      const headers = new AxiosHeaders()
      headers.set('Authorization', `Bearer ${token}`)
      if (config.headers) {
        Object.entries(config.headers).forEach(([key, value]) => {
          headers.set(key, value as string)
        })
      }
      config.headers = headers
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

api.interceptors.response.use(
  (response: any) => {
    return response.data
  },
  (error: any) => {
    console.error('API Error:', error.response?.data || error.message)
    return Promise.reject(error)
  }
)

export const equipmentApi = {
  getEquipments: (params: Record<string, any> = {}): Promise<any> => {
    return api.get('/equipments', { params })
  },

  getEquipment: (id: number): Promise<any> => {
    return api.get(`/equipments/${id}`)
  },

  createEquipment: (data: any): Promise<any> => {
    return api.post('/equipments', data)
  },

  updateEquipment: (id: number, data: any): Promise<any> => {
    return api.put(`/equipments/${id}`, data)
  },

  deleteEquipment: (id: number): Promise<any> => {
    return api.delete(`/equipments/${id}`)
  }
}

export default api
