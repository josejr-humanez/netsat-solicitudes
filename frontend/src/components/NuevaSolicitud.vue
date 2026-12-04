<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Solicitud } from '../tipos'
import { comoErrorApi, crearSolicitud, type ErrorApi } from '../api'
import { formatearMonto } from '../formato'
import { LIMITES } from '../limites'
import { separarPorCampo } from '../mensajes'
import MensajeError from './MensajeError.vue'

const props = defineProps<{ token: string }>()
const emit = defineEmits<{ creada: [solicitud: Solicitud]; cancelar: [] }>()

const titulo = ref('')
const descripcion = ref('')
const monto = ref<number | ''>('') // '' mientras el campo está vacío
const enviando = ref(false)

// Errores del backend: cada uno debajo de su campo, y el resto en un recuadro.
const erroresCampo = ref<Record<string, string>>({})
const errorGeneral = ref<ErrorApi | null>(null)

// Vista previa del monto en pesos mientras se escribe: 4500000 -> "$ 4.500.000".
const montoLegible = computed(() =>
  typeof monto.value === 'number' && monto.value > 0 ? formatearMonto(monto.value) : '',
)

// Al corregir un campo, su mensaje de error desaparece.
function limpiar(campo: string) {
  delete erroresCampo.value[campo]
}

async function enviar() {
  erroresCampo.value = {}
  errorGeneral.value = null
  enviando.value = true
  try {
    // Las reglas (largos, monto) las valida el backend; sus mensajes se muestran junto a cada campo.
    const creada = await crearSolicitud(props.token, {
      titulo: titulo.value,
      descripcion: descripcion.value,
      monto: monto.value === '' ? 0 : monto.value,
    })
    emit('creada', creada)
  } catch (e) {
    const separados = separarPorCampo(comoErrorApi(e))
    erroresCampo.value = separados.campos
    errorGeneral.value = separados.general
  } finally {
    enviando.value = false
  }
}
</script>

<template>
  <!-- novalidate: el navegador no bloquea el envío; las reglas las aplica el backend. -->
  <form class="formulario" novalidate @submit.prevent="enviar">
    <div class="campo">
      <div class="campo-encabezado">
        <label for="titulo">Título</label>
        <span class="contador">{{ titulo.length }}/{{ LIMITES.titulo }}</span>
      </div>
      <input
        id="titulo"
        v-model="titulo"
        autofocus
        :maxlength="LIMITES.titulo"
        placeholder="Ej.: Monitor de 27 pulgadas"
        :aria-invalid="erroresCampo.titulo ? 'true' : undefined"
        :aria-describedby="erroresCampo.titulo ? 'error-titulo' : undefined"
        @input="limpiar('titulo')"
      />
      <p v-if="erroresCampo.titulo" id="error-titulo" class="error-campo">{{ erroresCampo.titulo }}</p>
    </div>

    <div class="campo">
      <div class="campo-encabezado">
        <label for="descripcion">Descripción</label>
        <span class="contador">{{ descripcion.length }}/{{ LIMITES.descripcion }}</span>
      </div>
      <textarea
        id="descripcion"
        v-model="descripcion"
        rows="3"
        :maxlength="LIMITES.descripcion"
        placeholder="¿Qué se necesita comprar y para qué?"
        :aria-invalid="erroresCampo.descripcion ? 'true' : undefined"
        :aria-describedby="erroresCampo.descripcion ? 'error-descripcion' : undefined"
        @input="limpiar('descripcion')"
      />
      <p v-if="erroresCampo.descripcion" id="error-descripcion" class="error-campo">{{ erroresCampo.descripcion }}</p>
    </div>

    <div class="campo">
      <div class="campo-encabezado">
        <label for="monto">Monto</label>
        <span class="ayuda">{{ montoLegible || 'Pesos colombianos, sin decimales' }}</span>
      </div>
      <div class="campo-prefijo">
        <span aria-hidden="true">$</span>
        <input
          id="monto"
          v-model.number="monto"
          type="number"
          inputmode="numeric"
          min="1"
          step="1"
          placeholder="1200000"
          :aria-invalid="erroresCampo.monto ? 'true' : undefined"
          :aria-describedby="erroresCampo.monto ? 'error-monto' : undefined"
          @input="limpiar('monto')"
        />
      </div>
      <p v-if="erroresCampo.monto" id="error-monto" class="error-campo">{{ erroresCampo.monto }}</p>
    </div>

    <MensajeError :error="errorGeneral" />

    <div class="acciones-modal">
      <button type="button" class="boton boton-secundario" :disabled="enviando" @click="emit('cancelar')">Cancelar</button>
      <button type="submit" class="boton boton-primario" :disabled="enviando">
        {{ enviando ? 'Creando…' : 'Crear solicitud' }}
      </button>
    </div>
  </form>
</template>
