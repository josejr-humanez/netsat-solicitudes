<script setup lang="ts">
import { ref, watch } from 'vue'
import type { Estado, Pagina } from '../tipos'
import { comoErrorApi, listarSolicitudes, type ErrorApi } from '../api'
import { formatearFecha, formatearMonto } from '../formato'
import EtiquetaEstado from './EtiquetaEstado.vue'
import MensajeError from './MensajeError.vue'

const props = defineProps<{ token: string; version: number; seleccionada: string | null }>()
const emit = defineEmits<{ seleccionar: [id: string] }>()

const POR_PAGINA = 10
const estado = ref<Estado | ''>('') // '' = todos
const desde = ref(0) // offset
const pagina = ref<Pagina | null>(null)
const cargando = ref(false)
const error = ref<ErrorApi | null>(null)

// El backend solo devuelve solicitudes de la empresa del usuario: aquí no se filtra nada.
async function cargar() {
  cargando.value = true
  error.value = null
  try {
    pagina.value = await listarSolicitudes(props.token, estado.value, POR_PAGINA, desde.value)
  } catch (e) {
    error.value = comoErrorApi(e)
  } finally {
    cargando.value = false
  }
}

function filtrar() {
  desde.value = 0 // al cambiar el filtro se vuelve a la primera página
  cargar()
}

function anterior() {
  desde.value = Math.max(0, desde.value - POR_PAGINA)
  cargar()
}

function siguiente() {
  desde.value += POR_PAGINA
  cargar()
}

// Al cambiar el filtro de estado (v-model del select), se recarga desde la primera página.
watch(estado, filtrar)

// Carga al inicio y cada vez que App avisa que algo cambió (creación o decisión).
watch(() => props.version, cargar, { immediate: true })
</script>

<template>
  <div class="tarjeta">
    <div class="encabezado-lista">
      <h2>Solicitudes</h2>
      <label for="filtro-estado">Estado</label>
      <select id="filtro-estado" v-model="estado">
        <option value="">Todos</option>
        <option value="PENDIENTE">Pendientes</option>
        <option value="APROBADA">Aprobadas</option>
        <option value="RECHAZADA">Rechazadas</option>
      </select>
    </div>

    <MensajeError :error="error" />

    <p v-if="cargando && !pagina" class="vacio">Cargando…</p>
    <p v-else-if="pagina && pagina.total === 0" class="vacio">
      No hay solicitudes{{ estado ? ' con ese estado' : '' }}.
    </p>
    <!-- recargando atenúa la tabla mientras llega la página nueva. -->
    <table v-else-if="pagina" class="tabla" :class="{ recargando: cargando }">
      <thead>
        <tr>
          <th>Título</th>
          <th class="numero">Monto</th>
          <th>Estado</th>
          <th>Creada</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="s in pagina.solicitudes"
          :key="s.id"
          :class="{ activa: s.id === seleccionada }"
          tabindex="0"
          @click="emit('seleccionar', s.id)"
          @keydown.enter="emit('seleccionar', s.id)"
        >
          <!-- data-label: en celular la fila se muestra como tarjeta y cada dato lleva su etiqueta. -->
          <td class="titulo-fila" data-label="Título">{{ s.titulo }}</td>
          <td class="numero" data-label="Monto">{{ formatearMonto(s.monto) }}</td>
          <td data-label="Estado"><EtiquetaEstado :estado="s.estado" /></td>
          <td data-label="Creada">{{ formatearFecha(s.creada_en) }}</td>
        </tr>
      </tbody>
    </table>

    <div v-if="pagina && pagina.total > 0" class="paginacion">
      <button type="button" class="secundario" :disabled="cargando || desde === 0" @click="anterior">
        Anterior
      </button>
      <span>{{ desde + 1 }}–{{ desde + pagina.solicitudes.length }} de {{ pagina.total }}</span>
      <button
        type="button"
        class="secundario"
        :disabled="cargando || desde + POR_PAGINA >= pagina.total"
        @click="siguiente"
      >
        Siguiente
      </button>
    </div>
  </div>
</template>
