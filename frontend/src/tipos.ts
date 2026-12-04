// Tipos que reflejan las respuestas de la API (ver backend/openapi.yaml).

export type Rol = 'SOLICITANTE' | 'APROBADOR'
export type Estado = 'PENDIENTE' | 'APROBADA' | 'RECHAZADA'

export interface Usuario {
  id: string
  empresa_id: string
  nombre: string
  rol: Rol
}

export interface Solicitud {
  id: string
  empresa_id: string
  creador_id: string
  titulo: string
  descripcion: string
  monto: number
  estado: Estado
  creada_en: string
  actualizada_en: string
}

export interface Evento {
  evento: 'CREADA' | 'APROBADA' | 'RECHAZADA'
  usuario_id: string
  justificacion?: string // solo viene si el evento tiene justificación
  creado_en: string
}

export interface DetalleSolicitud extends Solicitud {
  historial: Evento[]
}

export interface Pagina {
  solicitudes: Solicitud[]
  total: number
  limit: number
  offset: number
}

// Lo único que el cliente puede enviar al crear: el resto lo asigna el servidor.
export interface NuevaSolicitud {
  titulo: string
  descripcion: string
  monto: number
}

export interface Decision {
  decision: 'APROBAR' | 'RECHAZAR'
  justificacion?: string
}
