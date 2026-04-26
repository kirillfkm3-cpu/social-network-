<template>
  <div class="card profile-card">
    <div class="profile-header">
      <div class="avatar large">{{ user?.first_name?.[0] }}</div>
      <div class="profile-info">
        <h3>{{ user?.first_name }} {{ user?.last_name }}</h3>
        <p v-if="user?.nickname">@{{ user.nickname }}</p>
        <p v-if="user?.about_me">{{ user.about_me }}</p>
        <span class="badge" :class="{ public: user?.is_public }">{{ user?.is_public ? 'Public' : 'Private' }}</span>
      </div>
    </div>
    <div class="profile-actions" v-if="isOwn">
      <button class="btn btn-outline" @click="$emit('toggle-privacy')">{{ user?.is_public ? 'Make Private' : 'Make Public' }}</button>
      <button class="btn btn-outline" @click="$emit('edit')">Edit Profile</button>
    </div>
    <div class="profile-actions" v-else>
      <button class="btn" v-if="!isFollowing" @click="$emit('follow')">Follow</button>
      <button class="btn btn-outline" v-else @click="$emit('unfollow')">Unfollow</button>
      <button class="btn btn-outline" @click="$emit('chat')">Message</button>
    </div>
    <div class="profile-stats">
      <span><strong>{{ followers }}</strong> Followers</span>
      <span><strong>{{ following }}</strong> Following</span>
    </div>
  </div>
</template>
<script setup>
defineProps({
  user: Object,
  isOwn: Boolean,
  isFollowing: Boolean,
  followers: { type: Number, default: 0 },
  following: { type: Number, default: 0 }
})
defineEmits(['follow', 'unfollow', 'chat', 'toggle-privacy', 'edit'])
</script>
<style scoped>
.profile-card { text-align: left }
.profile-header { display: flex; gap: 1rem; align-items: center; margin-bottom: 1rem }
.avatar.large { width: 80px; height: 80px; font-size: 2rem }
.profile-info h3 { margin: 0 }
.profile-info p { margin: 0.25rem 0; color: var(--text-sec) }
.badge.public { background: var(--secondary) }
.profile-actions { display: flex; gap: 0.5rem; margin: 1rem 0 }
.profile-stats { display: flex; gap: 1.5rem; padding-top: 1rem; border-top: 1px solid var(--border) }
</style>