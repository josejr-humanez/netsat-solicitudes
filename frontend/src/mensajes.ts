// Convierte un error de la API en un mensaje pensado para personas:
// un título claro según el tipo de error y, debajo, los detalles del backend.
import type { ErrorApi } from './api'

export interface MensajeDeError {
  titulo: string
  detalles: string[]
}

export function describirError(error: ErrorApi): MensajeDeError {
  // El navegador no pudo hablar con el backend (o el proxy no lo alcanzó).
  if (error.codigo === 'SIN_CONEXION' || error.codigo === 'SIN_RESPUESTA') {
    return { titulo: 'No hay conexión con el servidor', detalles: [error.message] }
  }

  switch (error.estado) {
    case 400:
      return { titulo: 'Los datos no tienen el formato esperado', detalles: [error.message] }
    case 401:
      return { titulo: 'No pudimos verificar tu identidad', detalles: [error.message] }
    case 403:
      return { titulo: 'No tienes permiso para esta acción', detalles: [error.message] }
    case 404:
      // A propósito no se distingue "no existe" de "es de otra empresa".
      return { titulo: 'No encontramos la solicitud', detalles: ['Puede que no exista o que pertenezca a otra empresa.'] }
    case 409:
      return { titulo: 'Esta solicitud ya fue decidida', detalles: ['Otra persona la decidió antes. Se muestra su estado actual.'] }
    case 422:
      // El backend junta todos los problemas en un solo mensaje, separados por "; ".
      return { titulo: 'Revisa los datos', detalles: error.message.split('; ') }
  }

  if (error.estado >= 500) {
    return {
      titulo: 'Ocurrió un error inesperado',
      detalles: ['Inténtalo de nuevo. Si se repite, comparte el código de soporte.'],
    }
  }
  return { titulo: 'Algo salió mal', detalles: [error.message] }
}
