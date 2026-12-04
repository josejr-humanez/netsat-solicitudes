<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import type { Estado, Solicitud, Usuario } from './tipos'
import { obtenerUsuario } from './api'
import Aviso from './components/Aviso.vue'
import Ingreso from './components/Ingreso.vue'
import ListaSolicitudes from './components/ListaSolicitudes.vue'
import NuevaSolicitud from './components/NuevaSolicitud.vue'
import DetalleSolicitud from './components/DetalleSolicitud.vue'

// El token se guarda en sessionStorage: sobrevive a recargar la página,
// pero se borra al cerrar la pestaña.
const CLAVE_TOKEN = 'solicitudes.token'

const token = ref('')
const usuario = ref<Usuario | null>(null)
const seleccionada = ref<string | null>(null) // id de la solicitud abierta en el detalle
const versionLista = ref(0) // al incrementarla, la lista se vuelve a cargar
const aviso = ref<string | null>(null) // mensaje de éxito que se muestra unos segundos

function leerTokenGuardado(): string {
  try {
    return sessionStorage.getItem(CLAVE_TOKEN) ?? ''
  } catch {
    return '' // el navegador puede bloquear el almacenamiento
  }
}

function guardarToken(valor: string) {
  try {
    if (valor) {
      sessionStorage.setItem(CLAVE_TOKEN, valor)
    } else {
      sessionStorage.removeItem(CLAVE_TOKEN)
    }
  } catch {
    // Sin almacenamiento la app funciona igual; solo hay que ingresar al recargar.
  }
}

let temporizadorAviso: number | undefined
function mostrarAviso(texto: string) {
  aviso.value = texto
  window.clearTimeout(temporizadorAviso)
  temporizadorAviso = window.setTimeout(() => (aviso.value = null), 4000)
}

function alIngresar(nuevoToken: string, nuevoUsuario: Usuario) {
  token.value = nuevoToken
  usuario.value = nuevoUsuario
  guardarToken(nuevoToken)
}

function salir() {
  token.value = ''
  usuario.value = null
  seleccionada.value = null
  aviso.value = null
  guardarToken('')
}

// En pantallas angostas el detalle queda DEBAJO de la lista: al abrir una
// solicitud se desplaza la vista hasta él. Se espera a que termine de cargar,
// porque antes la página aún no es lo bastante alta para llegar hasta él.
const pantallaAngosta = window.matchMedia('(max-width: 900px)')
let desplazarAlCargar = false

function abrir(id: string) {
  seleccionada.value = id
  desplazarAlCargar = pantallaAngosta.matches
}

async function alCargarDetalle() {
  if (!desplazarAlCargar) {
    return
  }
  desplazarAlCargar = false
  await nextTick() // esperar a que Vue dibuje los datos que acaban de llegar
  document.getElementById('detalle')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function alCrear(solicitud: Solicitud) {
  versionLista.value++
  mostrarAviso(`Solicitud "${solicitud.titulo}" creada`)
  abrir(solicitud.id)
}

function alDecidir(estado: Estado) {
  versionLista.value++
  mostrarAviso(estado === 'APROBADA' ? 'Solicitud aprobada' : 'Solicitud rechazada')
}

// Al recargar la página, si hay un token guardado se valida de nuevo con el backend.
onMounted(async () => {
  const guardado = leerTokenGuardado()
  if (!guardado) {
    return
  }
  try {
    alIngresar(guardado, await obtenerUsuario(guardado))
  } catch {
    salir()
  }
})
</script>

<template>
  <header class="barra">
    <h1>Solicitudes de compra</h1>
    <div v-if="usuario" class="sesion">
      <span>{{ usuario.nombre }} · <strong>{{ usuario.empresa_id }}</strong> · {{ usuario.rol }}</span>
      <button type="button" class="secundario" @click="salir">Salir</button>
    </div>
  </header>

  <Ingreso v-if="!usuario" @ingreso="alIngresar" />

  <main v-else class="contenido">
    <section class="columna">
      <!-- Solo el solicitante ve el formulario. Es comodidad: quien protege es el backend (403). -->
      <NuevaSolicitud v-if="usuario.rol === 'SOLICITANTE'" :token="token" @creada="alCrear" />
      <ListaSolicitudes :token="token" :version="versionLista" :seleccionada="seleccionada" @seleccionar="abrir" />
    </section>
    <section id="detalle" class="columna">
      <!-- :key hace que el detalle se vuelva a crear (y a cargar) al elegir otra solicitud. -->
      <DetalleSolicitud
        v-if="seleccionada"
        :key="seleccionada"
        :token="token"
        :id="seleccionada"
        :usuario="usuario"
        @cargada="alCargarDetalle"
        @decidida="alDecidir"
        @actualizada="versionLista++"
        @cerrar="seleccionada = null"
      />
      <p v-else class="vacio">Selecciona una solicitud para ver su detalle e historial.</p>
    </section>
  </main>

  <Aviso :texto="aviso" />
</template>
