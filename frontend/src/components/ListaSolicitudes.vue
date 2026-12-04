<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Estado, Pagina } from '../tipos'
import { comoErrorApi, listarSolicitudes, type ErrorApi } from '../api'
import { formatearFecha, formatearMonto } from '../formato'
import EtiquetaEstado from './EtiquetaEstado.vue'
import Icono from './Icono.vue'
import MensajeError from './MensajeError.vue'

const props = defineProps<{ token: string; version: number; seleccionada: string | null; puedeCrear: boolean }>()
const emit = defineEmits<{ seleccionar: [id: string]; nueva: [] }>()

const POR_PAGINA = 10
const FILTROS: { valor: Estado | ''; texto: string }[] = [
  { valor: '', texto: 'Todas' },
  { valor: 'PENDIENTE', texto: 'Pendientes' },
  { valor: 'APROBADA', texto: 'Aprobadas' },
  { valor: 'RECHAZADA', texto: 'Rechazadas' },
]

const estado = ref<Estado | ''>('') // '' = todas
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

// Las filas tienen su propio scroll (ver estilos.css). Al cambiar de página o de
// filtro se vuelve arriba. Al recargar por una decisión o una creación NO se
// mueve, para que el usuario no pierda el lugar donde iba.
const filas = ref<HTMLUListElement | null>(null)

function volverArriba() {
  filas.value?.scrollTo({ top: 0 })
}

function filtrar() {
  desde.value = 0 // al cambiar el filtro se vuelve a la primera página
  volverArriba()
  cargar()
}

function anterior() {
  desde.value = Math.max(0, desde.value - POR_PAGINA)
  volverArriba()
  cargar()
}

function siguiente() {
  desde.value += POR_PAGINA
  volverArriba()
  cargar()
}

// Texto del estado vacío, según el filtro y el rol.
const vacio = computed(() => {
  if (estado.value) {
    const filtro = FILTROS.find((f) => f.valor === estado.value)?.texto.toLowerCase()
    return { titulo: `No hay solicitudes ${filtro}`, texto: 'Prueba con otro filtro.' }
  }
  return {
    titulo: 'Aún no hay solicitudes',
    texto: props.puedeCrear
      ? 'Crea la primera con el botón «Nueva solicitud».'
      : 'Cuando tu empresa registre solicitudes, aparecerán aquí.',
  }
})

// Al cambiar el filtro, se recarga desde la primera página.
watch(estado, filtrar)

// Carga al inicio y cada vez que App avisa que algo cambió (creación o decisión).
watch(() => props.version, cargar, { immediate: true })
</script>

<template>
  <div class="tarjeta">
    <div class="encabezado-panel">
      <h2>
        Solicitudes
        <span v-if="pagina" class="contador-chip">{{ pagina.total }}</span>
      </h2>
      <button v-if="puedeCrear" type="button" class="boton boton-primario" @click="emit('nueva')">Nueva solicitud</button>
    </div>

    <div class="filtros" role="group" aria-label="Filtrar por estado">
      <button
        v-for="filtro in FILTROS"
        :key="filtro.valor"
        type="button"
        class="filtro"
        :class="{ activo: estado === filtro.valor }"
        :aria-pressed="estado === filtro.valor"
        @click="estado = filtro.valor"
      >
        {{ filtro.texto }}
      </button>
    </div>

    <MensajeError :error="error" />

    <!-- Primera carga: filas grises de relleno ("esqueleto"). -->
    <ul v-if="cargando && !pagina" class="lista" aria-busy="true" aria-label="Cargando solicitudes">
      <li v-for="n in 3" :key="n" class="fila-esqueleto" />
    </ul>

    <div v-else-if="pagina && pagina.total === 0" class="estado-vacio">
      <p><strong>{{ vacio.titulo }}</strong></p>
      <p class="texto-suave">{{ vacio.texto }}</p>
    </div>

    <!-- recargando atenúa la lista mientras llega la página nueva. -->
    <ul v-else-if="pagina" ref="filas" class="lista" :class="{ recargando: cargando }">
      <li v-for="s in pagina.solicitudes" :key="s.id">
        <button
          type="button"
          class="fila"
          :class="{ activa: s.id === seleccionada }"
          :aria-current="s.id === seleccionada ? 'true' : undefined"
          @click="emit('seleccionar', s.id)"
        >
          <span class="fila-principal">
            <span class="fila-titulo">{{ s.titulo }}</span>
            <span class="fila-fecha">{{ formatearFecha(s.creada_en) }}</span>
          </span>
          <span class="fila-lateral">
            <span class="fila-monto">{{ formatearMonto(s.monto) }}</span>
            <EtiquetaEstado :estado="s.estado" />
          </span>
        </button>
      </li>
    </ul>

    <div v-if="pagina && pagina.total > POR_PAGINA" class="paginacion">
      <span>{{ desde + 1 }}–{{ desde + pagina.solicitudes.length }} de {{ pagina.total }}</span>
      <div class="acciones">
        <button type="button" class="boton-icono" aria-label="Página anterior" :disabled="cargando || desde === 0" @click="anterior">
          <Icono nombre="anterior" />
        </button>
        <button
          type="button"
          class="boton-icono"
          aria-label="Página siguiente"
          :disabled="cargando || desde + POR_PAGINA >= pagina.total"
          @click="siguiente"
        >
          <Icono nombre="siguiente" />
        </button>
      </div>
    </div>
  </div>
</template>
