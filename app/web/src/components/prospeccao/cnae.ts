/**
 * Opções do seletor de CNAE: seção (letra) e divisão (2 dígitos) viram
 * "Todos de …" e vão para `filtros.cnae_prefixos`; as subclasses, para
 * `filtros.cnaes`.
 */
import type { CatalogoCnae } from '../../types-prospeccao'

/** Seção e divisão aparecem como "Todos de …". */
export function ehTodosDe(c: Pick<CatalogoCnae, 'nivel'>): boolean {
  return c.nivel === 'secao' || c.nivel === 'divisao'
}

/** Tira o "Seção de"/"Divisão de" do começo da descrição para não repetir. */
function descricaoLimpa(descricao: string): string {
  return descricao.replace(/^\s*(se[cç][aã]o|divis[aã]o)\s+(de\s+)?/i, '').trim()
}

export function rotuloTodosDe(c: Pick<CatalogoCnae, 'descricao' | 'codigo'>): string {
  const d = descricaoLimpa(c.descricao || '')
  return d ? `Todos de ${d.charAt(0).toLowerCase()}${d.slice(1)}` : `Todos do código ${c.codigo}`
}

/** "Seção G", "Divisão 45". */
export function rotuloNivel(c: Pick<CatalogoCnae, 'nivel' | 'codigo'>): string {
  if (c.nivel === 'secao') return `Seção ${c.codigo}`
  if (c.nivel === 'divisao') return `Divisão ${c.codigo}`
  return c.codigo
}

const PESO: Record<CatalogoCnae['nivel'], number> = { secao: 0, divisao: 1, grupo: 2, classe: 3, subclasse: 4 }

/**
 * Normaliza os itens do catálogo: o código do nível inteiro passa a ser o
 * `prefixo` (quando vem), seção em maiúscula, e os "Todos de …" vêm primeiro,
 * na ordem seção, divisão e o resto como o catálogo mandou.
 */
export function ordenarOpcoes(itens: CatalogoCnae[]): CatalogoCnae[] {
  return itens
    .map((c, i) => {
      let codigo = String(c.nivel !== 'subclasse' && c.prefixo ? c.prefixo : c.codigo)
      if (c.nivel === 'secao') codigo = codigo.toUpperCase()
      return { item: { ...c, codigo }, i }
    })
    .sort((a, b) => {
      const pa = ehTodosDe(a.item) ? PESO[a.item.nivel] : 9
      const pb = ehTodosDe(b.item) ? PESO[b.item.nivel] : 9
      return pa - pb || a.i - b.i
    })
    .map((x) => x.item)
}
