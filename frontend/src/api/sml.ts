import api from '../utils/api'

 export const smlApi = {
  getTree(): Promise<any> {
    return api.get('/api/sml/tree')
  },

  getNode(id: number): Promise<any> {
    return api.get(`/api/sml/${id}`)
  },

  createNode(data: any): Promise<any> {
    return api.post('/api/sml', data)
  },

  updateNode(id: number, data: any): Promise<any> {
    return api.put(`/api/sml/${id}`, data)
  },

  deleteNode(id: number): Promise<any> {
    return api.delete(`/api/sml/${id}`)
  },

  countChildren(id: number): Promise<number> {
    return api.get(`/api/sml/${id}/children`)
  }
}

export default smlApi
