<script setup lang="ts">
// Íconos SVG de trazo, escritos a mano (sin librerías). Solo se usan para
// controles: cerrar (×) y las flechas de paginación. Nada decorativo.
const TRAZOS: Record<string, string[]> = {
  x: ['M18 6 6 18', 'M6 6l12 12'],
  anterior: ['m15 18-6-6 6-6'],
  siguiente: ['m9 18 6-6-6-6'],
}

defineProps<{ nombre: string }>()
</script>

<template>
  <svg
    class="icono"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-for="(trazo, i) in TRAZOS[nombre] ?? []" :key="i" :d="trazo" />
  </svg>
</template>
