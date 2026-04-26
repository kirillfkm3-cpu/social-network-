<template>
  <button class="btn" :class="[variant, { loading }]" :disabled="disabled || loading" @click="$emit('click')">
    <span v-if="loading" class="spinner"></span>
    <slot></slot>
  </button>
</template>
<script setup>
defineProps({
  variant: { type: String, default: 'primary' },
  disabled: Boolean,
  loading: Boolean
})
defineEmits(['click'])
</script>
<style scoped>
.btn {
  background: var(--primary); color: #000; border: none; padding: 0.75rem 1.5rem;
  border-radius: 8px; cursor: pointer; font-weight: 600; transition: 0.2s;
  display: inline-flex; align-items: center; justify-content: center; gap: 0.5rem
}
.btn:hover { opacity: 0.9 }
.btn:disabled { opacity: 0.5; cursor: not-allowed }
.btn.outline { background: transparent; border: 2px solid var(--primary); color: var(--primary) }
.btn.danger { background: var(--error); color: white }
.spinner {
  width: 16px; height: 16px; border: 2px solid rgba(0,0,0,0.3);
  border-top-color: #000; border-radius: 50%; animation: spin 0.8s linear infinite
}
@keyframes spin { to { transform: rotate(360deg) } }
</style>