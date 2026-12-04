<script setup lang="ts">
// Aviso breve de éxito ("Se creó la solicitud..."). La zona aria-live existe
// siempre, así los lectores de pantalla anuncian el texto cuando aparece.
defineProps<{ texto: string | null }>()
</script>

<template>
  <div class="aviso" role="status" aria-live="polite">
    <Transition name="aviso">
      <p v-if="texto" class="aviso-texto">{{ texto }}</p>
    </Transition>
  </div>
</template>
