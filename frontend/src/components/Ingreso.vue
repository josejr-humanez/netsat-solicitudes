<script setup lang="ts">
import { ref } from 'vue'
import type { Usuario } from '../tipos'
import { comoErrorApi, obtenerUsuario, type ErrorApi } from '../api'
import MensajeError from './MensajeError.vue'

const emit = defineEmits<{ ingreso: [token: string, usuario: Usuario] }>()

// Usuarios de la demostración. Aquí solo van nombres y el NOMBRE de la variable
// de entorno: los tokens nunca se escriben en el código del frontend.
const USUARIOS_DEMO = [
  { nombre: 'Solicitante Alba', rol: 'Solicitante', variable: 'TOKEN_ALBA_SOLICITANTE' },
  { nombre: 'Aprobador Alba', rol: 'Aprobador', variable: 'TOKEN_ALBA_APROBADOR' },
  { nombre: 'Solicitante Brisa', rol: 'Solicitante', variable: 'TOKEN_BRISA_SOLICITANTE' },
  { nombre: 'Aprobador Brisa', rol: 'Aprobador', variable: 'TOKEN_BRISA_APROBADOR' },
]

const token = ref('')
const mostrarToken = ref(false)
const cargando = ref(false)
const error = ref<ErrorApi | null>(null)

// El token se valida con GET /yo: si el backend lo reconoce, devuelve el
// usuario con su empresa y su rol. Nada de eso lo decide el navegador.
async function ingresar() {
  error.value = null
  cargando.value = true
  try {
    const limpio = token.value.trim()
    emit('ingreso', limpio, await obtenerUsuario(limpio))
  } catch (e) {
    error.value = comoErrorApi(e)
  } finally {
    cargando.value = false
  }
}
</script>

<template>
  <div class="ingreso">
    <div class="ingreso-contenedor">
      <div class="ingreso-encabezado">
        <p class="ingreso-producto">Solicitudes de compra</p>
        <p class="ingreso-sub">NetSat · Prueba técnica</p>
      </div>

      <main class="tarjeta ingreso-tarjeta">
        <h1>Iniciar sesión</h1>
        <p class="texto-suave">Ingresa tu token de acceso para continuar.</p>

        <form novalidate @submit.prevent="ingresar">
          <div class="campo">
            <label for="token">Token de acceso</label>
            <div class="campo-con-boton">
              <input
                id="token"
                v-model="token"
                :type="mostrarToken ? 'text' : 'password'"
                autocomplete="off"
                spellcheck="false"
              />
              <button
                type="button"
                class="boton-texto"
                :aria-label="mostrarToken ? 'Ocultar token' : 'Mostrar token'"
                @click="mostrarToken = !mostrarToken"
              >
                {{ mostrarToken ? 'Ocultar' : 'Mostrar' }}
              </button>
            </div>
          </div>
          <MensajeError :error="error" />
          <button type="submit" class="boton boton-primario boton-ancho boton-grande" :disabled="cargando || !token.trim()">
            {{ cargando ? 'Verificando…' : 'Ingresar' }}
          </button>
        </form>
      </main>

      <section class="usuarios-demo" aria-labelledby="titulo-demo">
        <h2 id="titulo-demo">Usuarios de demostración</h2>
        <p class="texto-suave">Los valores de cada variable están en el archivo <code>backend/.env.example</code></p>
        <table class="tabla-demo">
          <thead>
            <tr>
              <th>Usuario</th>
              <th class="col-rol">Rol</th>
              <th>Variable</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in USUARIOS_DEMO" :key="u.variable">
              <td>{{ u.nombre }}</td>
              <td class="col-rol">{{ u.rol }}</td>
              <td><code>{{ u.variable }}</code></td>
            </tr>
          </tbody>
        </table>
      </section>
    </div>
  </div>
</template>
