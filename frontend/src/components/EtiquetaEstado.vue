<script setup lang="ts">
import type { Estado } from '../tipos'
import { nombreEstado } from '../formato'

defineProps<{ estado: Estado }>()
</script>

<template>
  <span class="estado" :class="estado.toLowerCase()">{{ nombreEstado(estado) }}</span>
</template>
