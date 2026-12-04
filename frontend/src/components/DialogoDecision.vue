<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { DetalleSolicitud } from '../tipos'
import type { ErrorApi } from '../api'
import { formatearMonto } from '../formato'
import { LIMITES } from '../limites'
import { separarPorCampo } from '../mensajes'
import MensajeError from './MensajeError.vue'
import Modal from './Modal.vue'

// Diálogo para confirmar una decisión. Al rechazar pide el motivo; al aprobar,
// un comentario opcional. La llamada a la API la hace DetalleSolicitud.
const props = defineProps<{
  decision: 'APROBAR' | 'RECHAZAR' | null // null = diálogo cerrado
  solicitud: DetalleSolicitud | null
  enviando: boolean
  error: ErrorApi | null
}>()
const emit = defineEmits<{ confirmar: [justificacion: string]; cancelar: [] }>()

const justificacion = ref('')
const esRechazo = computed(() => props.decision === 'RECHAZAR')
const errores = computed(() => separarPorCampo(props.error))

// Cada vez que se abre, el campo empieza vacío.
watch(
  () => props.decision,
  () => {
    justificacion.value = ''
  },
)
</script>

<template>
  <Modal
    :abierto="decision !== null"
    :titulo="esRechazo ? 'Rechazar solicitud' : 'Aprobar solicitud'"
    @cerrar="emit('cancelar')"
  >
    <form v-if="solicitud" class="formulario" novalidate @submit.prevent="emit('confirmar', justificacion)">
      <div class="resumen">
        <span class="resumen-titulo">{{ solicitud.titulo }}</span>
        <span class="resumen-monto">{{ formatearMonto(solicitud.monto) }}</span>
      </div>
      <p class="texto-suave">
        {{
          esRechazo
            ? 'Indica el motivo del rechazo. El solicitante lo verá en el historial.'
            : 'La solicitud quedará aprobada y no se podrá cambiar después.'
        }}
      </p>

      <div class="campo">
        <div class="campo-encabezado">
          <label for="justificacion">{{ esRechazo ? 'Motivo del rechazo' : 'Comentario (opcional)' }}</label>
          <span class="contador">{{ justificacion.length }}/{{ LIMITES.justificacion }}</span>
        </div>
        <textarea
          id="justificacion"
          v-model="justificacion"
          rows="3"
          :autofocus="esRechazo"
          :maxlength="LIMITES.justificacion"
          :placeholder="esRechazo ? 'Ej.: No hay presupuesto disponible este trimestre' : 'Ej.: Aprobado con el presupuesto del área'"
          :aria-invalid="errores.campos.justificacion ? 'true' : undefined"
          :aria-describedby="errores.campos.justificacion ? 'error-justificacion' : undefined"
        />
        <p v-if="errores.campos.justificacion" id="error-justificacion" class="error-campo">
          {{ errores.campos.justificacion }}
        </p>
      </div>

      <MensajeError :error="errores.general" />

      <div class="acciones-modal">
        <button type="button" class="boton boton-secundario" :disabled="enviando" @click="emit('cancelar')">
          Cancelar
        </button>
        <!-- Rechazar sin motivo no tiene sentido: el botón espera a que se escriba algo.
             El largo mínimo (5) lo valida el backend y su mensaje aparece bajo el campo. -->
        <button
          type="submit"
          class="boton"
          :class="esRechazo ? 'boton-peligro' : 'boton-exito'"
          :disabled="enviando || (esRechazo && !justificacion.trim())"
        >
          <template v-if="enviando">{{ esRechazo ? 'Rechazando…' : 'Aprobando…' }}</template>
          <template v-else>{{ esRechazo ? 'Rechazar solicitud' : 'Aprobar solicitud' }}</template>
        </button>
      </div>
    </form>
  </Modal>
</template>
