import { defineStore } from 'pinia'
import axios from 'axios'
export const useStore = defineStore('main', {
  state: () => ({ user: JSON.parse(localStorage.getItem('user') || 'null'), notifications: [] }),
  actions: {
    async login(credentials) {
      const res = await axios.post('/api/login', credentials, { withCredentials: true })
      this.user = res.data
      localStorage.setItem('user', JSON.stringify(res.data))
      return res.data
    },
    async register(data) {
      const res = await axios.post('/api/register', data, { withCredentials: true })
      this.user = res.data
      localStorage.setItem('user', JSON.stringify(res.data))
      return res.data
    },
    logout() {
      axios.post('/api/logout', {}, { withCredentials: true })
      this.user = null
      localStorage.removeItem('user')
    },
    async fetchNotifications() {
      const res = await axios.get('/api/notifications', { withCredentials: true })
      this.notifications = res.data
    }
  }
})