<template>
  <div class="card post-form">
    <textarea class="input" v-model="content" placeholder="What's on your mind?" rows="3"></textarea>
    <div class="post-options">
      <select class="input" v-model="privacy" style="width:auto">
        <option value="public">Public</option>
        <option value="almost_private">Followers Only</option>
        <option value="private">Selected</option>
      </select>
      <label class="btn btn-outline" style="cursor:pointer">
        📷 Image
        <input type="file" accept="image/jpeg,image/png,image/gif" @change="handleImage" style="display:none">
      </label>
    </div>
    <button class="btn" @click="submit" :disabled="loading || !content.trim()">{{ loading ? 'Posting...' : 'Post' }}</button>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import axios from 'axios'
const emit = defineEmits(['posted'])
const content = ref('')
const privacy = ref('public')
const image = ref(null)
const loading = ref(false)
const handleImage = (e) => {
  const file = e.target.files[0]
  if (file) {
    const reader = new FileReader()
    reader.onload = (ev) => image.value = ev.target.result
    reader.readAsDataURL(file)
  }
}
const submit = async () => {
  if (!content.value.trim()) return
  loading.value = true
  try {
    await axios.post('/api/posts', {
      content: content.value,
      image: image.value,
      privacy: privacy.value
    }, { withCredentials: true })
    content.value = ''
    image.value = null
    emit('posted')
  } catch {
    alert('Failed to post')
  } finally {
    loading.value = false
  }
}
</script>
<style scoped>
.post-form { display: flex; flex-direction: column; gap: 0.75rem }
.post-options { display: flex; gap: 0.5rem; align-items: center }
</style>