<template>
  <div class="notification-bell" @click="toggle">
    🔔
    <span class="badge" v-if="unreadCount">{{ unreadCount }}</span>
    <div class="dropdown" v-if="open">
      <div class="dropdown-header">
        <strong>Notifications</strong>
        <button class="btn btn-outline" style="padding:0.25rem 0.5rem;font-size:0.875rem" @click="markAllRead">Mark all read</button>
      </div>
      <div class="dropdown-list">
        <div v-if="notifications.length === 0" class="empty">No notifications</div>
        <div v-for="n in notifications" :key="n.id" class="notification-item" :class="{ unread: !n.is_read }" @click="handleClick(n)">
          <strong>{{ n.title }}</strong>
          <p>{{ n.message }}</p>
          <small>{{ new Date(n.created_at).toLocaleString() }}</small>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import { ref, computed } from 'vue'
import axios from 'axios'
const emit = defineEmits(['notification-click'])
const notifications = ref([])
const open = ref(false)
const fetch = async () => {
  const res = await axios.get('/api/notifications', { withCredentials: true })
  notifications.value = res.data
}
const unreadCount = computed(() => notifications.value.filter(n => !n.is_read).length)
const toggle = () => { open.value = !open.value; if (open.value) fetch() }
const markAllRead = async () => {
  await axios.post('/api/notifications/read', {}, { withCredentials: true })
  notifications.value.forEach(n => n.is_read = true)
}
const handleClick = (n) => {
  n.is_read = true
  emit('notification-click', n)
  open.value = false
}
</script>
<style scoped>
.notification-bell { position: relative; cursor: pointer; font-size: 1.25rem }
.badge { position: absolute; top: -8px; right: -8px; background: var(--error); color: white; border-radius: 50%; width: 20px; height: 20px; font-size: 0.75rem; display: flex; align-items: center; justify-content: center }
.dropdown { position: absolute; right: 0; top: 100%; width: 320px; background: var(--surface); border: 1px solid var(--border); border-radius: 12px; margin-top: 0.5rem; z-index: 1000; box-shadow: 0 4px 20px rgba(0,0,0,0.3) }
.dropdown-header { padding: 1rem; border-bottom: 1px solid var(--border); display: flex; justify-content: space-between; align-items: center }
.dropdown-list { max-height: 400px; overflow-y: auto }
.notification-item { padding: 1rem; border-bottom: 1px solid var(--border); cursor: pointer; transition: 0.2s }
.notification-item:hover { background: rgba(187,134,252,0.1) }
.notification-item.unread { background: rgba(3,218,196,0.1); border-left: 3px solid var(--secondary) }
.notification-item p { margin: 0.25rem 0; font-size: 0.9rem; color: var(--text-sec) }
.notification-item small { color: var(--text-sec) }
.empty { padding: 1rem; text-align: center; color: var(--text-sec) }
</style>