<template>
  <nav class="nav" v-if="$route.path !== '/login' && $route.path !== '/register'">
    <div class="nav-brand">SocialNet</div>
    <ul class="nav-links">
      <li><router-link to="/">Home</router-link></li>
      <li><router-link to="/groups">Groups</router-link></li>
      <li><router-link :to="`/profile/${store.user?.id}`">Profile</router-link></li>
      <li class="notification" @click="store.fetchNotifications">
        🔔 <span class="notification-badge" v-if="store.notifications.filter(n => !n.is_read).length">{{ store.notifications.filter(n => !n.is_read).length }}</span>
      </li>
      <li><button class="btn btn-outline" @click="store.logout">Logout</button></li>
    </ul>
  </nav>
  <div class="container"><router-view /></div>
</template>
<script setup>
import { useStore } from './store'
const store = useStore()
</script>