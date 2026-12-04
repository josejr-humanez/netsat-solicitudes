<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { Estado, Solicitud, Usuario } from './tipos'
import { obtenerUsuario } from './api'
import { nombreEmpresa, nombreRol } from './formato'
import Aviso from './components/Aviso.vue'
import DetalleSolicitud from './components/DetalleSolicitud.vue'
import Ingreso from './components/Ingreso.vue'
import ListaSolicitudes from './components/ListaSolicitudes.vue'
import Modal from './components/Modal.vue'
import NuevaSolicitud from './components/NuevaSolicitud.vue'

// El token se guarda en sessionStorage: sobrevive a recargar la página,
// pero se borra al cerrar la pestaña.
const CLAVE_TOKEN = 'solicitudes.token'

const token = ref('')
const usuario = ref<Usuario | null>(null)
const seleccionada = ref<string | null>(null) // id de la solicitud abierta en el detalle
const versionLista = ref(0) // al incrementarla, la lista se vuelve a cargar
const formularioAbierto = ref(false) // diálogo "Nueva solicitud"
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
  formularioAbierto.value = false
  aviso.value = null
  guardarToken('')
}

// En pantallas angostas el detalle ocupa toda la pantalla (la lista se oculta
// con CSS); al abrirlo se vuelve al inicio de la página.
const pantallaAngosta = window.matchMedia('(max-width: 900px)')

function abrir(id: string) {
  seleccionada.value = id
  if (pantallaAngosta.matches) {
    window.scrollTo({ top: 0 })
  }
}

function alCrear(solicitud: Solicitud) {
  formularioAbierto.value = false
  versionLista.value++
  mostrarAviso(`Se creó la solicitud "${solicitud.titulo}"`)
  abrir(solicitud.id)
}

function alDecidir(estado: Estado) {
  versionLista.value++
  mostrarAviso(estado === 'APROBADA' ? 'La solicitud fue aprobada' : 'La solicitud fue rechazada')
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
  <Ingreso v-if="!usuario" @ingreso="alIngresar" />

  <!-- aplicacion ocupa el alto de la pantalla: la página no se desplaza,
       se desplazan por dentro la lista y el detalle (ver estilos.css). -->
  <div v-else class="aplicacion">
    <header class="barra">
      <div class="marca">
        <span class="marca-nombre">Solicitudes de compra</span>
        <!-- La empresa actual siempre visible: todo lo que se ve es solo de ella. -->
        <span class="empresa-actual">Empresa: <strong>{{ nombreEmpresa(usuario.empresa_id) }}</strong></span>
      </div>
      <div class="sesion">
        <div class="usuario-datos">
          <strong>{{ usuario.nombre }}</strong>
          <small>{{ nombreRol(usuario.rol) }}</small>
        </div>
        <button type="button" class="boton boton-secundario" @click="salir">Cerrar sesión</button>
      </div>
    </header>

    <!-- viendo-detalle: en celular, muestra el detalle y oculta la lista. -->
    <main class="contenido" :class="{ 'viendo-detalle': seleccionada }">
      <section class="panel-lista">
        <ListaSolicitudes
          :token="token"
          :version="versionLista"
          :seleccionada="seleccionada"
          :puede-crear="usuario.rol === 'SOLICITANTE'"
          @seleccionar="abrir"
          @nueva="formularioAbierto = true"
        />
      </section>
      <section class="panel-detalle">
        <!-- :key hace que el detalle se vuelva a crear (y a cargar) al elegir otra solicitud. -->
        <DetalleSolicitud
          v-if="seleccionada"
          :key="seleccionada"
          :token="token"
          :id="seleccionada"
          :usuario="usuario"
          @decidida="alDecidir"
          @actualizada="versionLista++"
          @cerrar="seleccionada = null"
        />
        <div v-else class="tarjeta estado-vacio">
          <p><strong>Selecciona una solicitud</strong></p>
          <p class="texto-suave">Aquí verás su detalle, su historial y, si te corresponde, las acciones para decidir.</p>
        </div>
      </section>
    </main>
  </div>

  <!-- Solo el solicitante puede abrirlo. Es comodidad: quien protege es el backend (403). -->
  <Modal :abierto="formularioAbierto" titulo="Nueva solicitud" @cerrar="formularioAbierto = false">
    <NuevaSolicitud v-if="formularioAbierto" :token="token" @creada="alCrear" @cancelar="formularioAbierto = false" />
  </Modal>

  <Aviso :texto="aviso" />
</template>
