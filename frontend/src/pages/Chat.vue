<template>
  <div class="card chat-window">
    <h3>Chat with {{ otherUser?.first_name }}</h3>
    <div class="chat-messages" ref="msgs">
      <div v-for="m in messages" :key="m.id" class="chat-message" :class="{ own: m.sender_id === store.user?.id }">{{ m.content }}</div>
    </div>
    <div class="chat-input"><input class="input" v-model="message" @keyup.enter="send" placeholder="Type message..."><button class="btn" @click="send">Send</button></div>
  </div>
</template>
<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import axios from 'axios'
import { useStore } from '../store'
const route = useRoute()
const store = useStore()
const messages = ref([])
const message = ref('')
const otherUser = ref(null)
const msgs = ref(null)
const fetchMessages = async () => { const res = await axios.get(`/api/chat/${route.params.id}`, { withCredentials: true }); messages.value = res.data }
const send = async () => { if(!message.value.trim()) return; const ws = new WebSocket(`ws://localhost:8080/api/ws`); ws.onopen = () => { ws.send(JSON.stringify({ recipient_id: route.params.id, content: message.value })); message.value = ''; fetchMessages(); nextTick(() => msgs.value?.scrollTo(0, msgs.value.scrollHeight)) } }
onMounted(() => { fetchMessages(); axios.get(`/api/users/${route.params.id}`, { withCredentials: true }).then(r => otherUser.value = r.data) })
</script>