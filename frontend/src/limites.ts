// Los mismos límites que valida el backend. Aquí solo se usan para mostrar
// contadores de caracteres: quien decide si un dato es válido es el backend.
export const LIMITES = {
  titulo: 120,
  descripcion: 2000,
  justificacion: 500,
} as const
