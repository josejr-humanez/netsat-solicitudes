// Convierte los errores de la API en mensajes pensados para personas.
import { ErrorApi } from './api'

export interface MensajeDeError {
  titulo: string
  detalles: string[]
}

// describirError da un título claro según el tipo de error y, debajo, los detalles.
export function describirError(error: ErrorApi): MensajeDeError {
  // El navegador no pudo hablar con el backend (o el proxy no lo alcanzó).
  if (error.codigo === 'SIN_CONEXION' || error.codigo === 'SIN_RESPUESTA') {
    return {
      titulo: 'No pudimos conectar con el servidor',
      detalles: ['Verifica que el backend esté en ejecución e inténtalo de nuevo.'],
    }
  }

  switch (error.estado) {
    case 400:
      return { titulo: 'Algunos datos no tienen el formato correcto', detalles: [error.message] }
    case 401:
      return { titulo: 'No pudimos verificar tu identidad', detalles: [error.message] }
    case 403:
      return { titulo: 'No tienes permiso para hacer esto', detalles: [error.message] }
    case 404:
      // A propósito no se distingue "no existe" de "es de otra empresa".
      return {
        titulo: 'No encontramos esta solicitud',
        detalles: ['Puede que no exista o que pertenezca a otra empresa.'],
      }
    case 409:
      return {
        titulo: 'Esta solicitud ya fue decidida',
        detalles: ['Otra persona la decidió antes que tú. Te mostramos su estado actual.'],
      }
    case 422:
      // El backend junta todos los problemas en un solo mensaje, separados por "; ".
      return { titulo: 'Revisa los datos', detalles: error.message.split('; ') }
  }

  if (error.estado >= 500) {
    return {
      titulo: 'Algo salió mal de nuestro lado',
      detalles: ['Inténtalo de nuevo. Si el problema sigue, comparte el código de soporte.'],
    }
  }
  return { titulo: 'Algo salió mal', detalles: [error.message] }
}

// Cada problema de validación del backend empieza con el nombre del campo
// ("El título debe...", "El monto debe..."): así se ubica debajo del campo.
const INICIO_POR_CAMPO: Record<string, string> = {
  titulo: 'El título',
  descripcion: 'La descripción',
  monto: 'El monto',
  justificacion: 'La justificación',
}

export interface ErroresDeFormulario {
  campos: Record<string, string> // campo -> mensaje que se muestra debajo de ese campo
  general: ErrorApi | null // lo que no corresponde a ningún campo, para el recuadro de error
}

// separarPorCampo reparte un error entre los campos del formulario y un recuadro general.
export function separarPorCampo(error: ErrorApi | null): ErroresDeFormulario {
  if (!error) {
    return { campos: {}, general: null }
  }

  if (error.estado === 422) {
    const campos: Record<string, string> = {}
    const otros: string[] = []
    for (const problema of error.message.split('; ')) {
      const campo = Object.keys(INICIO_POR_CAMPO).find((c) => problema.startsWith(INICIO_POR_CAMPO[c]))
      if (campo) {
        campos[campo] = problema
      } else {
        otros.push(problema)
      }
    }
    const general = otros.length ? new ErrorApi(error.estado, error.codigo, otros.join('; '), error.requestId) : null
    return { campos, general }
  }

  // 400 por el tipo del monto (por ejemplo, con decimales): se explica junto al campo.
  if (error.estado === 400 && error.message.includes('"monto"')) {
    return { campos: { monto: 'Escribe el monto como un número entero, sin decimales.' }, general: null }
  }

  return { campos: {}, general: error }
}
