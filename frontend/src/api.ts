// Cliente de la API. Todas las llamadas pasan por pedir(), que agrega el token
// y convierte los errores del formato único del backend en ErrorApi.
import type { DetalleSolicitud, Decision, Estado, NuevaSolicitud, Pagina, Solicitud, Usuario } from './tipos'

// ErrorApi es un error con el formato único del backend:
// {"error":{"code":"...","message":"...","request_id":"..."}}
export class ErrorApi extends Error {
  readonly estado: number // código HTTP (0 si no hubo conexión)
  readonly codigo: string // por ejemplo FORBIDDEN, VALIDATION_ERROR
  readonly requestId: string // para reportar a soporte

  constructor(estado: number, codigo: string, mensaje: string, requestId: string) {
    super(mensaje)
    this.estado = estado
    this.codigo = codigo
    this.requestId = requestId
  }
}

async function pedir<T>(token: string, metodo: string, ruta: string, cuerpo?: unknown): Promise<T> {
  const encabezados: Record<string, string> = { Authorization: `Bearer ${token}` }
  if (cuerpo !== undefined) {
    encabezados['Content-Type'] = 'application/json'
  }

  let respuesta: Response
  try {
    respuesta = await fetch(ruta, {
      method: metodo,
      headers: encabezados,
      body: cuerpo === undefined ? undefined : JSON.stringify(cuerpo),
    })
  } catch {
    throw new ErrorApi(0, 'SIN_CONEXION', 'No se pudo conectar con el servidor.', '')
  }

  // Si el cuerpo no es JSON (por ejemplo, el proxy no alcanza al backend), queda en null.
  const datos = await respuesta.json().catch(() => null)
  if (!respuesta.ok) {
    const error = datos?.error
    if (!error) {
      throw new ErrorApi(respuesta.status, 'SIN_RESPUESTA',
        `El servidor no respondió correctamente (HTTP ${respuesta.status}). ¿Está corriendo el backend en el puerto 8080?`, '')
    }
    throw new ErrorApi(respuesta.status, error.code, error.message, error.request_id)
  }
  return datos as T
}

export function obtenerUsuario(token: string): Promise<Usuario> {
  return pedir<Usuario>(token, 'GET', '/yo')
}

export function listarSolicitudes(token: string, estado: Estado | '', limit: number, offset: number): Promise<Pagina> {
  const consulta = new URLSearchParams({ limit: String(limit), offset: String(offset) })
  if (estado) {
    consulta.set('estado', estado)
  }
  return pedir<Pagina>(token, 'GET', `/solicitudes?${consulta}`)
}

export function crearSolicitud(token: string, datos: NuevaSolicitud): Promise<Solicitud> {
  return pedir<Solicitud>(token, 'POST', '/solicitudes', datos)
}

export function obtenerDetalle(token: string, id: string): Promise<DetalleSolicitud> {
  return pedir<DetalleSolicitud>(token, 'GET', `/solicitudes/${encodeURIComponent(id)}`)
}

export function decidirSolicitud(token: string, id: string, decision: Decision): Promise<DetalleSolicitud> {
  return pedir<DetalleSolicitud>(token, 'POST', `/solicitudes/${encodeURIComponent(id)}/decision`, decision)
}

// comoErrorApi convierte cualquier error atrapado en ErrorApi, para mostrarlo siempre igual.
export function comoErrorApi(e: unknown): ErrorApi {
  if (e instanceof ErrorApi) {
    return e
  }
  return new ErrorApi(0, 'ERROR', e instanceof Error ? e.message : String(e), '')
}
