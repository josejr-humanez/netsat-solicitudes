<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { DetalleSolicitud, Estado, Usuario } from '../tipos'
import { comoErrorApi, decidirSolicitud, obtenerDetalle, type ErrorApi } from '../api'
import { formatearFecha, formatearMonto, nombreEvento } from '../formato'
import DialogoDecision from './DialogoDecision.vue'
import EtiquetaEstado from './EtiquetaEstado.vue'
import Icono from './Icono.vue'
import MensajeError from './MensajeError.vue'

const props = defineProps<{ token: string; id: string; usuario: Usuario }>()
const emit = defineEmits<{
  decidida: [estado: Estado] // la decisión de ESTE usuario se guardó
  actualizada: [] // el estado cambió por otra razón (otro aprobador decidió antes)
  cerrar: []
}>()

const detalle = ref<DetalleSolicitud | null>(null)
const cargando = ref(true)
const error = ref<ErrorApi | null>(null)

// Diálogo de decisión: cuál está abierto, si se está enviando y su error.
const decisionAbierta = ref<'APROBAR' | 'RECHAZAR' | null>(null)
const enviando = ref(false)
const errorDecision = ref<ErrorApi | null>(null)

// Solo el aprobador ve las acciones, y solo si está PENDIENTE. El backend lo valida igual (403/409).
const puedeDecidir = computed(() => props.usuario.rol === 'APROBADOR' && detalle.value?.estado === 'PENDIENTE')

// Marca al usuario actual en los datos: "alba-aprobador (tú)".
function etiquetaUsuario(id: string): string {
  return id === props.usuario.id ? `${id} (tú)` : id
}

async function cargar() {
  cargando.value = true
  error.value = null
  try {
    detalle.value = await obtenerDetalle(props.token, props.id)
  } catch (e) {
    error.value = comoErrorApi(e)
  } finally {
    cargando.value = false
  }
}

function abrirDecision(decision: 'APROBAR' | 'RECHAZAR') {
  errorDecision.value = null
  decisionAbierta.value = decision
}

function cerrarDecision() {
  if (!enviando.value) {
    decisionAbierta.value = null
  }
}

async function confirmar(justificacion: string) {
  const decision = decisionAbierta.value
  if (!decision) {
    return
  }
  enviando.value = true
  errorDecision.value = null
  try {
    const texto = justificacion.trim()
    // La respuesta trae la solicitud ya actualizada, con su historial.
    detalle.value = await decidirSolicitud(props.token, props.id, texto ? { decision, justificacion: texto } : { decision })
    decisionAbierta.value = null
    emit('decidida', detalle.value.estado)
  } catch (e) {
    const err = comoErrorApi(e)
    if (err.estado === 409) {
      // Otro aprobador decidió primero: se cierra el diálogo y se muestra el estado actual.
      decisionAbierta.value = null
      error.value = err
      detalle.value = await obtenerDetalle(props.token, props.id).catch(() => detalle.value)
      emit('actualizada')
    } else {
      errorDecision.value = err // se muestra dentro del diálogo
    }
  } finally {
    enviando.value = false
  }
}

onMounted(cargar)
</script>

<template>
  <article class="tarjeta detalle">
    <!-- En celular el detalle ocupa toda la pantalla: "Volver" regresa a la lista. -->
    <button type="button" class="boton boton-fantasma volver solo-movil" @click="emit('cerrar')">Volver a la lista</button>

    <div class="detalle-arriba">
      <EtiquetaEstado v-if="detalle" :estado="detalle.estado" />
      <span v-else />
      <button type="button" class="boton-icono solo-escritorio" aria-label="Cerrar detalle" title="Cerrar" @click="emit('cerrar')">
        <Icono nombre="x" />
      </button>
    </div>

    <div v-if="cargando" class="esqueleto-detalle" aria-busy="true" aria-label="Cargando detalle">
      <span /><span /><span />
    </div>
    <MensajeError :error="error" />

    <template v-if="detalle">
      <h2 class="detalle-titulo">{{ detalle.titulo }}</h2>
      <p class="detalle-monto">{{ formatearMonto(detalle.monto) }}</p>
      <p class="detalle-descripcion">{{ detalle.descripcion }}</p>

      <section v-if="puedeDecidir" class="decision-pendiente">
        <div>
          <strong>Esta solicitud espera tu decisión</strong>
          <p>Revisa el detalle y elige una opción. La decisión es definitiva.</p>
        </div>
        <div class="acciones">
          <button type="button" class="boton boton-peligro-suave" @click="abrirDecision('RECHAZAR')">Rechazar</button>
          <button type="button" class="boton boton-exito" @click="abrirDecision('APROBAR')">Aprobar</button>
        </div>
      </section>
      <p v-else-if="detalle.estado === 'PENDIENTE'" class="nota">Pendiente de revisión por un aprobador de tu empresa.</p>

      <dl class="detalle-datos">
        <div>
          <dt>Solicitada por</dt>
          <dd>{{ etiquetaUsuario(detalle.creador_id) }}</dd>
        </div>
        <div>
          <dt>Creada</dt>
          <dd>{{ formatearFecha(detalle.creada_en) }}</dd>
        </div>
        <div>
          <dt>Última actualización</dt>
          <dd>{{ formatearFecha(detalle.actualizada_en) }}</dd>
        </div>
        <div>
          <dt>Identificador</dt>
          <dd><code>{{ detalle.id }}</code></dd>
        </div>
      </dl>

      <h3>Historial</h3>
      <ol class="linea-tiempo">
        <li v-for="(paso, indice) in detalle.historial" :key="indice" :class="'evento-' + paso.evento.toLowerCase()">
          <p class="evento-titulo">
            <strong>{{ nombreEvento(paso.evento) }}</strong> · {{ etiquetaUsuario(paso.usuario_id) }}
          </p>
          <p class="evento-fecha">{{ formatearFecha(paso.creado_en) }}</p>
          <blockquote v-if="paso.justificacion" class="evento-justificacion">{{ paso.justificacion }}</blockquote>
        </li>
      </ol>
    </template>

    <DialogoDecision
      :decision="decisionAbierta"
      :solicitud="detalle"
      :enviando="enviando"
      :error="errorDecision"
      @confirmar="confirmar"
      @cancelar="cerrarDecision"
    />
  </article>
</template>
