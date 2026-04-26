<template>
  <div class="grid grid-2">
    <div>
      <div class="card">
        <h3>Create Post</h3>
        <textarea class="input" v-model="postContent" placeholder="What's on your mind?"></textarea>
        <select class="input" v-model="postPrivacy"><option value="public">Public</option><option value="almost_private">Followers Only</option><option value="private">Selected</option></select>
        <button class="btn" @click="createPost">Post</button>
      </div>
      <div class="card post" v-for="p in posts" :key="p.id">
        <div class="post-header"><div class="avatar">{{ p.user.first_name[0] }}</div><strong>{{ p.user.first_name }} {{ p.user.last_name }}</strong><span class="badge">{{ p.privacy }}</span></div>
        <p class="post-content">{{ p.content }}</p>
        <img v-if="p.image" :src="p.image" class="post-image">
        <div style="margin-top:1rem"><input class="input" v-model="p.comment" placeholder="Comment..."><button class="btn btn-outline" @click="addComment(p)">Send</button></div>
      </div>
    </div>
    <div>
      <div class="card"><h3>Notifications</h3><div v-for="n in store.notifications" :key="n.id" style="padding:0.5rem 0;border-bottom:1px solid var(--border)">{{ n.message }}</div></div>
      <div class="card"><h3>Followers</h3><p>Manage your connections</p></div>
    </div>
  </div>
</template>
<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'
import { useStore } from '../store'
const store = useStore()
const posts = ref([])
const postContent = ref('')
const postPrivacy = ref('public')
const fetchPosts = async () => { const res = await axios.get('/api/posts', { withCredentials: true }); posts.value = res.data }
const createPost = async () => { await axios.post('/api/posts', { content: postContent.value, privacy: postPrivacy.value }, { withCredentials: true }); postContent.value = ''; fetchPosts() }
const addComment = async (post) => { await axios.post(`/api/posts/${post.id}/comments`, { content: post.comment }, { withCredentials: true }); post.comment = ''; fetchPosts() }
onMounted(() => { fetchPosts(); store.fetchNotifications() })
</script>