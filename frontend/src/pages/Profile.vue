<template>
  <div class="card">
    <div class="flex justify-between items-center">
      <div class="flex items-center" style="gap:1rem">
        <div class="avatar" style="width:80px;height:80px;font-size:2rem">{{ user?.first_name?.[0] }}</div>
        <div><h2>{{ user?.first_name }} {{ user?.last_name }}</h2><p>@{{ user?.nickname || 'no-nickname' }}</p><p>{{ user?.about_me }}</p></div>
      </div>
      <button v-if="isOwn" class="btn" @click="togglePublic">{{ user?.is_public ? 'Make Private' : 'Make Public' }}</button>
      <button v-else-if="!following" class="btn" @click="follow">Follow</button>
      <button v-else class="btn btn-outline" @click="unfollow">Unfollow</button>
    </div>
    <div style="margin:1rem 0;display:flex;gap:2rem"><span><strong>Followers:</strong> {{ followers.length }}</span><span><strong>Following:</strong> {{ following.length }}</span></div>
  </div>
  <div class="card" v-for="p in posts" :key="p.id"><p>{{ p.content }}</p><small>{{ new Date(p.created_at).toLocaleString() }}</small></div>
</template>
<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import axios from 'axios'
import { useStore } from '../store'
const route = useRoute()
const store = useStore()
const user = ref(null)
const posts = ref([])
const followers = ref([])
const following = ref([])
const isOwn = computed(() => store.user?.id === route.params.id)
const following = ref(false)
const fetchProfile = async () => { const res = await axios.get(`/api/users/${route.params.id}`, { withCredentials: true }); user.value = res.data }
const fetchPosts = async () => { const res = await axios.get('/api/posts', { withCredentials: true }); posts.value = res.data.filter(p => p.user_id === route.params.id) }
const follow = async () => { await axios.post(`/api/users/${route.params.id}/follow`, {}, { withCredentials: true }); following.value = true }
const unfollow = async () => { await axios.delete(`/api/users/${route.params.id}/follow`, { withCredentials: true }); following.value = false }
const togglePublic = async () => { await axios.put('/api/me', { is_public: !user.value.is_public }, { withCredentials: true }); user.value.is_public = !user.value.is_public }
onMounted(() => { fetchProfile(); fetchPosts() })
</script>