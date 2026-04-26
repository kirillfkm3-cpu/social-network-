<template>
  <div class="posts-list">
    <div class="card post" v-for="post in posts" :key="post.id">
      <div class="post-header">
        <div class="avatar" @click="$emit('view-profile', post.user.id)">{{ post.user.first_name[0] }}</div>
        <div>
          <strong>{{ post.user.first_name }} {{ post.user.last_name }}</strong>
          <span class="badge">{{ post.privacy }}</span>
        </div>
        <small style="margin-left:auto;color:var(--text-sec)">{{ new Date(post.created_at).toLocaleString() }}</small>
      </div>
      <p class="post-content">{{ post.content }}</p>
      <img v-if="post.image" :src="post.image" class="post-image" @click="$emit('preview', post.image)">
      <div class="post-actions">
        <button class="btn btn-outline" style="padding:0.5rem 1rem" @click="toggleComments(post)">💬 {{ post.comments?.length || 0 }}</button>
        <button class="btn btn-outline" style="padding:0.5rem 1rem">❤️ Like</button>
      </div>
      <div class="comments" v-if="post.showComments">
        <div class="comment" v-for="c in post.comments" :key="c.id">
          <strong>{{ c.user.first_name }}:</strong> {{ c.content }}
        </div>
        <div class="comment-form">
          <input class="input" v-model="post.newComment" placeholder="Write a comment..." @keyup.enter="addComment(post)">
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>
import axios from 'axios'
defineProps({ posts: Array })
const emit = defineEmits(['view-profile', 'preview'])
const toggleComments = (post) => { post.showComments = !post.showComments }
const addComment = async (post) => {
  if (!post.newComment?.trim()) return
  await axios.post(`/api/posts/${post.id}/comments`, { content: post.newComment }, { withCredentials: true })
  post.newComment = ''
  emit('posted')
}
</script>
<style scoped>
.posts-list { display: flex; flex-direction: column; gap: 1rem }
.post { border-left: 4px solid var(--primary) }
.post-header { display: flex; align-items: center; gap: 0.75rem }
.post-content { margin: 0.75rem 0; white-space: pre-wrap }
.post-image { max-width: 100%; border-radius: 8px; cursor: pointer }
.post-actions { display: flex; gap: 0.5rem; margin-top: 0.75rem }
.comments { margin-top: 1rem; padding-top: 1rem; border-top: 1px solid var(--border) }
.comment { padding: 0.5rem 0; border-bottom: 1px solid var(--border) }
.comment-form { margin-top: 0.5rem }
</style>