<template>
  <LegalPage :type="type" />
</template>

<script setup lang="ts">
import LegalPage from '../../views/Legal.vue'

defineProps<{
  type: 'terms' | 'privacy'
}>()
</script>
