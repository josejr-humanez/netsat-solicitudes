// Formatos para mostrar datos en pantalla (en español de Colombia).

const pesos = new Intl.NumberFormat('es-CO', { style: 'currency', currency: 'COP', maximumFractionDigits: 0 })

export function formatearMonto(monto: number): string {
  return pesos.format(monto)
}

// El backend envía fechas en UTC; aquí se muestran en la hora local del navegador.
const fechas = new Intl.DateTimeFormat('es-CO', { dateStyle: 'medium', timeStyle: 'short' })

export function formatearFecha(iso: string): string {
  return fechas.format(new Date(iso))
}
