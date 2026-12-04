<script setup lang="ts">
import { computed } from 'vue'
import type { ErrorApi } from '../api'
import { describirError } from '../mensajes'

// Muestra un error de la API: un título claro, los detalles y el código de
// soporte (request_id) para que el usuario pueda reportarlo.
const props = defineProps<{ error: ErrorApi | null }>()

const mensaje = computed(() => (props.error ? describirError(props.error) : null))
</script>

<template>
  <div v-if="error && mensaje" class="error" role="alert">
    <p class="error-titulo">{{ mensaje.titulo }}</p>
    <ul v-if="mensaje.detalles.length > 1" class="error-lista">
      <li v-for="detalle in mensaje.detalles" :key="detalle">{{ detalle }}</li>
    </ul>
    <p v-else class="error-texto">{{ mensaje.detalles[0] }}</p>
    <p v-if="error.requestId" class="error-soporte">
      HTTP {{ error.estado }} · Código de soporte: <code>{{ error.requestId }}</code>
    </p>
  </div>
</template>
