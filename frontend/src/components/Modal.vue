<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import Icono from './Icono.vue'

// Ventana de diálogo propia, basada en el elemento <dialog> del navegador:
// bloquea el resto de la página, lleva el foco adentro y se cierra con Esc.
// Reemplaza a window.confirm, que no se puede diseñar.
const props = defineProps<{ abierto: boolean; titulo: string }>()
const emit = defineEmits<{ cerrar: [] }>()

const dialogo = ref<HTMLDialogElement | null>(null)

// Abre o cierra el <dialog> según la propiedad "abierto".
function sincronizar() {
  const d = dialogo.value
  if (!d) {
    return
  }
  if (props.abierto && !d.open) {
    d.showModal() // enfoca el primer campo con "autofocus" que haya adentro
  } else if (!props.abierto && d.open) {
    d.close()
  }
}

// flush 'post': esperar a que Vue dibuje el contenido antes de abrir,
// para que el foco caiga en el campo correcto.
watch(() => props.abierto, sincronizar, { flush: 'post' })
onMounted(sincronizar)
</script>

<template>
  <!-- @cancel: tecla Esc. @click.self: clic en el fondo oscuro, fuera del contenido. -->
  <dialog
    ref="dialogo"
    class="modal"
    :aria-label="titulo"
    @cancel.prevent="emit('cerrar')"
    @click.self="emit('cerrar')"
  >
    <div class="modal-contenido">
      <header class="modal-encabezado">
        <h2>{{ titulo }}</h2>
        <button type="button" class="boton-icono" aria-label="Cerrar" @click="emit('cerrar')">
          <Icono nombre="x" />
        </button>
      </header>
      <slot />
    </div>
  </dialog>
</template>
