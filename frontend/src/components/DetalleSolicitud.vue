<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { DetalleSolicitud, Estado, Usuario } from '../tipos'
import { comoErrorApi, decidirSolicitud, obtenerDetalle, type ErrorApi } from '../api'
import { formatearFecha, formatearMonto } from '../formato'
import { LIMITES } from '../limites'
import EtiquetaEstado from './EtiquetaEstado.vue'
import MensajeError from './MensajeError.vue'

const props = defineProps<{ token: string; id: string; usuario: Usuario }>()
const emit = defineEmits<{
  cargada: [] // terminó la primera carga (con datos o con error)
  decidida: [estado: Estado] // la decisión de ESTE usuario se guardó
  actualizada: [] // el estado cambió por otra razón (otro aprobador decidió antes)
  cerrar: []
}>()

const detalle = ref<DetalleSolicitud | null>(null)
const cargando = ref(true)
const justificacion = ref('')
const enviando = ref(false)
const error = ref<ErrorApi | null>(null)

async function cargar() {
  cargando.value = true
  error.value = null
  try {
    detalle.value = await obtenerDetalle(props.token, props.id)
  } catch (e) {
    error.value = comoErrorApi(e)
  } finally {
    cargando.value = false
    emit('cargada')
  }
}

async function decidir(decision: 'APROBAR' | 'RECHAZAR') {
  const texto = justificacion.value.trim()

  // La decisión es definitiva, por eso se pide confirmación. Si es un rechazo
  // sin justificación no se pregunta: el backend responderá qué falta.
  const faltaJustificacion = decision === 'RECHAZAR' && texto === ''
  const pregunta =
    decision === 'APROBAR'
      ? '¿Aprobar esta solicitud? La decisión es definitiva.'
      : '¿Rechazar esta solicitud? La decisión es definitiva.'
  if (!faltaJustificacion && !window.confirm(pregunta)) {
    return
  }

  error.value = null
  enviando.value = true
  try {
    // La respuesta trae la solicitud ya actualizada, con su historial.
    detalle.value = await decidirSolicitud(props.token, props.id, texto ? { decision, justificacion: texto } : { decision })
    justificacion.value = ''
    emit('decidida', detalle.value.estado)
  } catch (e) {
    error.value = comoErrorApi(e)
    // 409: otro aprobador decidió primero. Se muestra el estado actual sin borrar el aviso.
    if (error.value.estado === 409) {
      detalle.value = await obtenerDetalle(props.token, props.id).catch(() => detalle.value)
      emit('actualizada')
    }
  } finally {
    enviando.value = false
  }
}

onMounted(cargar)
</script>

<template>
  <div class="tarjeta">
    <div class="encabezado-detalle">
      <h2>{{ detalle ? detalle.titulo : 'Detalle' }}</h2>
      <EtiquetaEstado v-if="detalle" :estado="detalle.estado" />
      <button type="button" class="cerrar" aria-label="Cerrar detalle" title="Cerrar" @click="emit('cerrar')">×</button>
    </div>

    <p v-if="cargando" class="vacio">Cargando…</p>
    <MensajeError :error="error" />

    <template v-if="detalle">
      <p class="descripcion">{{ detalle.descripcion }}</p>
      <dl class="datos">
        <dt>Monto</dt>
        <dd>{{ formatearMonto(detalle.monto) }}</dd>
        <dt>Creada por</dt>
        <dd>{{ detalle.creador_id }}</dd>
        <dt>Creada</dt>
        <dd>{{ formatearFecha(detalle.creada_en) }}</dd>
        <dt>Id</dt>
        <dd><code>{{ detalle.id }}</code></dd>
      </dl>

      <h3>Historial</h3>
      <ol class="historial">
        <li v-for="(paso, indice) in detalle.historial" :key="indice">
          <strong>{{ paso.evento }}</strong> por {{ paso.usuario_id }} · {{ formatearFecha(paso.creado_en) }}
          <p v-if="paso.justificacion" class="justificacion">“{{ paso.justificacion }}”</p>
        </li>
      </ol>

      <!-- Solo el aprobador ve las acciones, y solo si está PENDIENTE. El backend lo valida igual. -->
      <form v-if="usuario.rol === 'APROBADOR' && detalle.estado === 'PENDIENTE'" class="decision" @submit.prevent>
        <h3>Decisión</h3>
        <div class="campo-encabezado">
          <label for="justificacion">Justificación (obligatoria para rechazar)</label>
          <span class="contador">{{ justificacion.length }}/{{ LIMITES.justificacion }}</span>
        </div>
        <textarea id="justificacion" v-model="justificacion" rows="2" :maxlength="LIMITES.justificacion" />
        <div class="acciones">
          <button type="button" class="aprobar" :disabled="enviando" @click="decidir('APROBAR')">Aprobar</button>
          <button type="button" class="rechazar" :disabled="enviando" @click="decidir('RECHAZAR')">Rechazar</button>
        </div>
      </form>
    </template>
  </div>
</template>
