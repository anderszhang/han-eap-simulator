import api from '../utils/api'

 export const smlApi = {
   getTree(userId?: number): Promise<any> {
     const params = userId ? { userId } : {}
     return api.get('/sml/tree', { params })
   },

   getNode(id: number): Promise<any> {
     return api.get(`/sml/${id}`)
   },

   createNode(data: any): Promise<any> {
     return api.post('/sml', data)
   },

   updateNode(id: number, data: any): Promise<any> {
     return api.put(`/sml/${id}`, data)
   },

   deleteNode(id: number): Promise<any> {
     return api.delete(`/sml/${id}`)
   },

   countChildren(id: number): Promise<number> {
     return api.get(`/sml/${id}/children`)
   }
 }

export default smlApi
