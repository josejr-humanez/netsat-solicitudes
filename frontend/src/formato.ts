// Formatos para mostrar datos en pantalla (en español de Colombia).
import type { Estado, Evento, Rol } from './tipos'

const pesos = new Intl.NumberFormat('es-CO', { style: 'currency', currency: 'COP', maximumFractionDigits: 0 })

export function formatearMonto(monto: number): string {
  return pesos.format(monto)
}

// El backend envía fechas en UTC; aquí se muestran en la hora local del navegador.
// Ejemplo: "4 dic 2026, 12:41 p. m."
const fechas = new Intl.DateTimeFormat('es-CO', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  hour: 'numeric',
  minute: '2-digit',
})

export function formatearFecha(iso: string): string {
  return fechas.format(new Date(iso))
}

// La API usa códigos en mayúsculas (PENDIENTE, SOLICITANTE...);
// en pantalla se muestran como texto normal.
const NOMBRES_ESTADO: Record<Estado, string> = {
  PENDIENTE: 'Pendiente',
  APROBADA: 'Aprobada',
  RECHAZADA: 'Rechazada',
}

export function nombreEstado(estado: Estado): string {
  return NOMBRES_ESTADO[estado]
}

const NOMBRES_EVENTO: Record<Evento['evento'], string> = {
  CREADA: 'Solicitud creada',
  APROBADA: 'Aprobada',
  RECHAZADA: 'Rechazada',
}

export function nombreEvento(evento: Evento['evento']): string {
  return NOMBRES_EVENTO[evento]
}

export function nombreRol(rol: Rol): string {
  return rol === 'SOLICITANTE' ? 'Solicitante' : 'Aprobador'
}

// "alba" -> "Alba"
export function nombreEmpresa(id: string): string {
  return id.charAt(0).toUpperCase() + id.slice(1)
}
