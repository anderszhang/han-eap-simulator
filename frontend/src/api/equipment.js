import axios from 'axios'

const api = axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 10000
})

// Request interceptor
api.interceptors.request.use(
  (config) => {
    // Add auth token if available
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor
api.interceptors.response.use(
  (response) => {
    return response.data
  },
  (error) => {
    console.error('API Error:', error.response?.data || error.message)
    return Promise.reject(error)
  }
)

export const equipmentApi = {
  // Get equipment list with pagination and filtering
  getEquipments: (params = {}) => {
    return api.get('/equipments', { params })
  },

  // Get single equipment by ID
  getEquipment: (id) => {
    return api.get(`/equipments/${id}`)
  },

  // Create new equipment
  createEquipment: (data) => {
    return api.post('/equipments', data)
  },

  // Update equipment
  updateEquipment: (id, data) => {
    return api.put(`/equipments/${id}`, data)
  },

  // Delete equipment
  deleteEquipment: (id) => {
    return api.delete(`/equipments/${id}`)
  }
}

export default api