<template>
  <div class="card">
    <h3>Create Group</h3>
    <input class="input" v-model="title" placeholder="Group Title">
    <textarea class="input" v-model="description" placeholder="Description"></textarea>
    <button class="btn" @click="createGroup">Create</button>
  </div>
  <div class="grid grid-2">
    <div class="card" v-for="g in groups" :key="g.id">
      <h4>{{ g.title }}</h4><p>{{ g.description }}</p>
      <button class="btn btn-outline" @click="joinGroup(g.id)">Join</button>
    </div>
  </div>
</template>
<script setup>
import { ref, onMounted } from 'vue'
import axios from 'axios'
const groups = ref([])
const title = ref('')
const description = ref('')
const fetchGroups = async () => { const res = await axios.get('/api/groups', { withCredentials: true }); groups.value = res.data }
const createGroup = async () => { await axios.post('/api/groups', { title: title.value, description: description.value }, { withCredentials: true }); title.value = ''; description.value = ''; fetchGroups() }
const joinGroup = async (id) => { await axios.post(`/api/groups/${id}/join`, {}, { withCredentials: true }) }
onMounted(fetchGroups)
</script>