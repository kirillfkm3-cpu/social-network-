<template>
  <form @submit.prevent="submit" class="auth-form">
    <input class="input" v-model="email" type="email" placeholder="Email" required>
    <input class="input" v-model="password" type="password" placeholder="Password" required>
    <button class="btn" type="submit" :disabled="loading">{{ loading ? '...' : 'Login' }}</button>
  </form>
</template>
<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from '../../store'
const emit = defineEmits(['success'])
const email = ref('')
const password = ref('')
const loading = ref(false)
const router = useRouter()
const store = useStore()
const submit = async () => {
  loading.value = true
  try {
    await store.login({ email: email.value, password: password.value })
    emit('success')
    router.push('/')
  } catch {
    alert('Login failed')
  } finally {
    loading.value = false
  }
}
</script>
<style scoped>
.auth-form { display: flex; flex-direction: column; gap: 0.75rem }
</style>