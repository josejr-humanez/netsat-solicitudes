<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import Icono from './Icono.vue'

// Diálogo propio sobre <dialog> del navegador (foco y Esc incluidos);
// reemplaza a window.confirm, que no se puede diseñar.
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

// Abrir después de dibujar el contenido, para que el foco caiga en el campo correcto.
watch(() => props.abierto, sincronizar, { flush: 'post' })
onMounted(sincronizar)
</script>

<template>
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
