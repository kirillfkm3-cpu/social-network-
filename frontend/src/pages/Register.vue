<template>
  <div class="card" style="max-width:500px;margin:2rem auto">
    <h2>Register</h2>
    <form @submit.prevent="submit">
      <div class="flex"><input class="input" v-model="form.first_name" placeholder="First Name" required><input class="input" v-model="form.last_name" placeholder="Last Name" required></div>
      <input class="input" v-model="form.email" type="email" placeholder="Email" required>
      <input class="input" v-model="form.password" type="password" placeholder="Password" required>
      <input class="input" v-model="form.date_of_birth" type="date">
      <input class="input" v-model="form.nickname" placeholder="Nickname (optional)">
      <textarea class="input" v-model="form.about_me" placeholder="About Me (optional)"></textarea>
      <button class="btn" type="submit">Register</button>
    </form>
    <p style="margin-top:1rem">Have account? <router-link to="/login" style="color:var(--primary)">Login</router-link></p>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from '../store'
const form = ref({ email: '', password: '', first_name: '', last_name: '', date_of_birth: '', nickname: '', about_me: '' })
const router = useRouter()
const store = useStore()
const submit = async () => {
  try { await store.register(form.value); router.push('/') } catch(e) { alert('Registration failed') }
}
</script>