<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Solicitud } from '../tipos'
import { comoErrorApi, crearSolicitud, type ErrorApi } from '../api'
import { formatearMonto } from '../formato'
import { LIMITES } from '../limites'
import MensajeError from './MensajeError.vue'

const props = defineProps<{ token: string }>()
const emit = defineEmits<{ creada: [solicitud: Solicitud] }>()

const titulo = ref('')
const descripcion = ref('')
const monto = ref<number | ''>('') // '' mientras el campo está vacío
const enviando = ref(false)
const error = ref<ErrorApi | null>(null)

// Vista previa del monto en pesos mientras se escribe: 4500000 -> "$ 4.500.000".
const montoLegible = computed(() =>
  typeof monto.value === 'number' && monto.value > 0 ? formatearMonto(monto.value) : '',
)

async function enviar() {
  error.value = null
  enviando.value = true
  try {
    // Las reglas (largos, monto) las valida el backend y sus mensajes se muestran tal cual.
    const creada = await crearSolicitud(props.token, {
      titulo: titulo.value,
      descripcion: descripcion.value,
      monto: monto.value === '' ? 0 : monto.value,
    })
    titulo.value = ''
    descripcion.value = ''
    monto.value = ''
    emit('creada', creada)
  } catch (e) {
    error.value = comoErrorApi(e)
  } finally {
    enviando.value = false
  }
}
</script>

<template>
  <!-- novalidate: el navegador no bloquea el envío; las reglas las aplica el backend. -->
  <form class="tarjeta" novalidate @submit.prevent="enviar">
    <h2>Nueva solicitud</h2>

    <div class="campo-encabezado">
      <label for="titulo">Título</label>
      <span class="contador">{{ titulo.length }}/{{ LIMITES.titulo }}</span>
    </div>
    <input id="titulo" v-model="titulo" :maxlength="LIMITES.titulo" placeholder="Ej.: Monitor 27 pulgadas" />

    <div class="campo-encabezado">
      <label for="descripcion">Descripción</label>
      <span class="contador">{{ descripcion.length }}/{{ LIMITES.descripcion }}</span>
    </div>
    <textarea id="descripcion" v-model="descripcion" rows="3" :maxlength="LIMITES.descripcion" />

    <div class="campo-encabezado">
      <label for="monto">Monto en pesos (sin decimales)</label>
      <span class="ayuda">{{ montoLegible }}</span>
    </div>
    <input id="monto" v-model.number="monto" type="number" inputmode="numeric" min="1" step="1" placeholder="Ej.: 1200000" />

    <button type="submit" :disabled="enviando">{{ enviando ? 'Creando…' : 'Crear solicitud' }}</button>
    <MensajeError :error="error" />
  </form>
</template>
