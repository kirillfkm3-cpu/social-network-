<template>
  <div class="card chat-window">
    <div class="chat-header">
      <h4>{{ title }}</h4>
      <span class="badge" v-if="online">🟢 Online</span>
    </div>
    <div class="chat-messages" ref="container">
      <div v-for="msg in messages" :key="msg.id" class="chat-message" :class="{ own: msg.sender_id === userId }">
        <div class="message-bubble">{{ msg.content }}</div>
        <small class="message-time">{{ formatTime(msg.created_at) }}</small>
      </div>
    </div>
    <div class="chat-input">
      <input class="input" v-model="message" placeholder="Type message... 😊" @keyup.enter="send">
      <button class="btn" @click="send" :disabled="!message.trim()">Send</button>
    </div>
  </div>
</template>
<script setup>
import { ref, watch, nextTick } from 'vue'
import axios from 'axios'
const props = defineProps({
  userId: String,
  recipientId: String,
  groupId: String,
  title: String,
  online: Boolean
})
const messages = ref([])
const message = ref('')
const container = ref(null)
const ws = ref(null)
const formatTime = (ts) => new Date(ts).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
const fetchMessages = async () => {
  if (!props.recipientId) return
  const res = await axios.get(`/api/chat/${props.recipientId}`, { withCredentials: true })
  messages.value = res.data
  scrollToBottom()
}
const connect = () => {
  ws.value = new WebSocket(`ws://localhost:8080/api/ws`)
  ws.value.onmessage = (e) => {
    const msg = JSON.parse(e.data)
    if (msg.recipient_id === props.userId || msg.sender_id === props.userId) {
      messages.value.push(msg)
      scrollToBottom()
    }
  }
}
const send = () => {
  if (!message.value.trim() || !ws.value) return
  ws.value.send(JSON.stringify({
    recipient_id: props.recipientId,
    group_id: props.groupId,
    content: message.value
  }))
  message.value = ''
}
const scrollToBottom = () => nextTick(() => container.value?.scrollTo(0, container.value.scrollHeight))
watch(() => props.recipientId, () => { fetchMessages(); connect() }, { immediate: true })
</script>
<style scoped>
.chat-window { display: flex; flex-direction: column; height: 500px; padding: 0 }
.chat-header { padding: 1rem 1.5rem; border-bottom: 1px solid var(--border); display: flex; justify-content: space-between; align-items: center }
.chat-messages { flex: 1; overflow-y: auto; padding: 1rem; display: flex; flex-direction: column; gap: 0.5rem }
.chat-message { display: flex; flex-direction: column; max-width: 75% }
.chat-message.own { align-self: flex-end; align-items: flex-end }
.message-bubble { padding: 0.75rem 1rem; border-radius: 12px; background: var(--surface) }
.chat-message.own .message-bubble { background: var(--primary); color: #000 }
.message-time { font-size: 0.75rem; color: var(--text-sec); margin-top: 0.25rem }
.chat-input { display: flex; gap: 0.5rem; padding: 1rem; border-top: 1px solid var(--border) }
.chat-input input { flex: 1 }
</style>