<script setup lang="ts">
import type { Estado } from '../tipos'

defineProps<{ estado: Estado }>()
</script>

<template>
  <span class="estado" :class="estado.toLowerCase()">{{ estado }}</span>
</template>
