<template>
  <div class="groups-list">
    <div class="card group-card" v-for="group in groups" :key="group.id">
      <div class="group-header">
        <h4>{{ group.title }}</h4>
        <span class="badge">{{ members[group.id] || 0 }} members</span>
      </div>
      <p>{{ group.description }}</p>
      <div class="group-actions">
        <button class="btn btn-outline" @click="$emit('view', group.id)">View</button>
        <button class="btn" v-if="!isMember[group.id]" @click="$emit('join', group.id)">Join</button>
        <button class="btn btn-outline" v-else @click="$emit('leave', group.id)">Leave</button>
      </div>
    </div>
  </div>
</template>
<script setup>
defineProps({
  groups: Array,
  members: { type: Object, default: () => ({}) },
  isMember: { type: Object, default: () => ({}) }
})
defineEmits(['view', 'join', 'leave'])
</script>
<style scoped>
.groups-list { display: grid; gap: 1rem }
.group-card { display: flex; flex-direction: column; gap: 0.5rem }
.group-header { display: flex; justify-content: space-between; align-items: center }
.group-actions { display: flex; gap: 0.5rem; margin-top: 0.5rem }
</style>