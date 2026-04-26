<template>
  <form @submit.prevent="submit" class="auth-form">
    <div class="flex">
      <input class="input" v-model="firstName" placeholder="First Name" required>
      <input class="input" v-model="lastName" placeholder="Last Name" required>
    </div>
    <input class="input" v-model="email" type="email" placeholder="Email" required>
    <input class="input" v-model="password" type="password" placeholder="Password" required>
    <input class="input" v-model="dateOfBirth" type="date">
    <input class="input" v-model="nickname" placeholder="Nickname (optional)">
    <textarea class="input" v-model="aboutMe" placeholder="About Me (optional)"></textarea>
    <button class="btn" type="submit" :disabled="loading">{{ loading ? '...' : 'Register' }}</button>
  </form>
</template>
<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from '../../store'
const emit = defineEmits(['success'])
const firstName = ref('')
const lastName = ref('')
const email = ref('')
const password = ref('')
const dateOfBirth = ref('')
const nickname = ref('')
const aboutMe = ref('')
const loading = ref(false)
const router = useRouter()
const store = useStore()
const submit = async () => {
  loading.value = true
  try {
    await store.register({
      email: email.value, password: password.value, first_name: firstName.value,
      last_name: lastName.value, date_of_birth: dateOfBirth.value,
      nickname: nickname.value, about_me: aboutMe.value
    })
    emit('success')
    router.push('/')
  } catch {
    alert('Registration failed')
  } finally {
    loading.value = false
  }
}
</script>
<style scoped>
.auth-form { display: flex; flex-direction: column; gap: 0.75rem }
.flex { display: flex; gap: 0.5rem }
</style>