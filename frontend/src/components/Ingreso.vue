<script setup lang="ts">
import { ref } from 'vue'
import type { Usuario } from '../tipos'
import { comoErrorApi, obtenerUsuario, type ErrorApi } from '../api'
import MensajeError from './MensajeError.vue'

const emit = defineEmits<{ ingreso: [token: string, usuario: Usuario] }>()

const token = ref('')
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
  <main class="ingreso">
    <form class="tarjeta" @submit.prevent="ingresar">
      <h2>Ingresar</h2>
      <p>
        Pega el token de un usuario de demostración. Están en <code>backend/.env.example</code>:
      </p>
      <ul class="usuarios-demo">
        <li><code>TOKEN_ALBA_SOLICITANTE</code> · <code>TOKEN_ALBA_APROBADOR</code></li>
        <li><code>TOKEN_BRISA_SOLICITANTE</code> · <code>TOKEN_BRISA_APROBADOR</code></li>
      </ul>
      <label for="token">Token</label>
      <input id="token" v-model="token" type="password" autocomplete="off" />
      <button type="submit" :disabled="cargando || !token.trim()">
        {{ cargando ? 'Verificando…' : 'Entrar' }}
      </button>
      <MensajeError :error="error" />
    </form>
  </main>
</template>
