<template>
  <div class="card" style="max-width:400px;margin:2rem auto">
    <h2>Login</h2>
    <form @submit.prevent="submit">
      <input class="input" v-model="form.email" type="email" placeholder="Email" required>
      <input class="input" v-model="form.password" type="password" placeholder="Password" required>
      <button class="btn" type="submit">Login</button>
    </form>
    <p style="margin-top:1rem">No account? <router-link to="/register" style="color:var(--primary)">Register</router-link></p>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from '../store'
const form = ref({ email: '', password: '' })
const router = useRouter()
const store = useStore()
const submit = async () => {
  try { await store.login(form.value); router.push('/') } catch(e) { alert('Login failed') }
}
</script>