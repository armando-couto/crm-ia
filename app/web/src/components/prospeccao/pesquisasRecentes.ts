/**
 * "Minhas últimas pesquisas" do início da prospecção. A pesquisa é guardada
 * quando o usuário vê os resultados ou gera uma lista: no navegador (por
 * cliente e por usuário) e, se o servidor oferecer, em
 * `/prospeccao/pesquisas-recentes`. Falha do servidor nunca atrapalha a busca.
 */
import { api } from '../../api'
import { chaveLocal } from '../../tenant'
import type { Contagem, Filtros, Ordem, PesquisaRecente } from '../../types-prospeccao'

/** Quantas pesquisas o início guarda e mostra. */
export const MAX_PESQUISAS = 8

function chave(usuario: number | string | null | undefined): string {
  return chaveLocal(`prospeccao:pesquisas:${usuario ?? 'anonimo'}`)
}

/** Mesma pesquisa = mesmos filtros e mesma ordem (a repetida sobe para o topo). */
export function assinatura(filtros: Filtros, ordem: Ordem): string {
  const ordenado = Object.keys(filtros)
    .sort()
    .reduce<Record<string, unknown>>((acc, k) => {
      acc[k] = (filtros as Record<string, unknown>)[k]
      return acc
    }, {})
  return `${ordem}|${JSON.stringify(ordenado)}`
}

/** Normaliza o que veio do servidor (ou do navegador) para `PesquisaRecente`. */
export function normalizarPesquisa(bruto: any): PesquisaRecente | null {
  if (!bruto || typeof bruto !== 'object' || !bruto.filtros || typeof bruto.filtros !== 'object') return null
  return {
    id: String(bruto.id ?? `${bruto.criada_em ?? bruto.criado_em ?? Date.now()}`),
    criada_em: String(bruto.criada_em ?? bruto.criado_em ?? new Date().toISOString()),
    filtros: bruto.filtros as Filtros,
    ordem: (bruto.ordem as Ordem) || 'relevancia',
    resumo: typeof bruto.resumo === 'string' ? bruto.resumo : '',
    total: typeof bruto.total === 'number' ? bruto.total : null,
    total_modo: bruto.total_modo === 'exato' || bruto.total_modo === 'teto' ? bruto.total_modo : null,
    acao: bruto.acao === 'lista' ? 'lista' : 'previa'
  }
}

export function lerLocais(usuario: number | string | null | undefined): PesquisaRecente[] {
  try {
    const bruto = JSON.parse(localStorage.getItem(chave(usuario)) ?? '[]')
    if (!Array.isArray(bruto)) return []
    return bruto.map(normalizarPesquisa).filter((p): p is PesquisaRecente => !!p).slice(0, MAX_PESQUISAS)
  } catch {
    return []
  }
}

function gravarLocais(usuario: number | string | null | undefined, lista: PesquisaRecente[]): void {
  try {
    localStorage.setItem(chave(usuario), JSON.stringify(lista.slice(0, MAX_PESQUISAS)))
  } catch {
    /* armazenamento cheio ou indisponível: a lista some ao recarregar */
  }
}

/** Junta a nova pesquisa no topo, sem repetir a mesma (filtros e ordem). */
export function juntarPesquisa(lista: PesquisaRecente[], nova: PesquisaRecente): PesquisaRecente[] {
  const alvo = assinatura(nova.filtros, nova.ordem)
  return [nova, ...lista.filter((p) => assinatura(p.filtros, p.ordem) !== alvo)].slice(0, MAX_PESQUISAS)
}

export interface NovaPesquisa {
  filtros: Filtros
  ordem: Ordem
  resumo: string
  contagem: Contagem | null
  acao: PesquisaRecente['acao']
}

/** Guarda no navegador e avisa o servidor (sem esperar nem mostrar erro). */
export function registrarPesquisa(usuario: number | string | null | undefined, p: NovaPesquisa, agora: Date = new Date()): PesquisaRecente {
  const nova: PesquisaRecente = {
    id: `${agora.getTime()}`,
    criada_em: agora.toISOString(),
    filtros: p.filtros,
    ordem: p.ordem,
    resumo: p.resumo,
    total: p.contagem ? p.contagem.total : null,
    total_modo: p.contagem ? p.contagem.total_modo : null,
    acao: p.acao
  }
  gravarLocais(usuario, juntarPesquisa(lerLocais(usuario), nova))
  void api
    .post('/prospeccao/pesquisas-recentes', {
      filtros: nova.filtros,
      ordem: nova.ordem,
      resumo: nova.resumo,
      total: nova.total,
      // O serviço aceita '' (sem total) mas não `null` como texto.
      total_modo: nova.total_modo ?? '',
      acao: nova.acao
    })
    .catch(() => undefined)
  return nova
}

/**
 * Pesquisas do servidor quando ele as tem; senão (rota ausente, erro ou lista
 * vazia), as guardadas neste navegador.
 */
export async function carregarPesquisas(usuario: number | string | null | undefined): Promise<PesquisaRecente[]> {
  const locais = lerLocais(usuario)
  try {
    const r: any = await api.get('/prospeccao/pesquisas-recentes')
    const bruto = Array.isArray(r) ? r : Array.isArray(r?.itens) ? r.itens : Array.isArray(r?.data) ? r.data : []
    const remotas = bruto.map(normalizarPesquisa).filter((p: PesquisaRecente | null): p is PesquisaRecente => !!p)
    if (!remotas.length) return locais
    let lista: PesquisaRecente[] = []
    for (const p of [...locais, ...remotas].sort((a, b) => a.criada_em.localeCompare(b.criada_em))) lista = juntarPesquisa(lista, p)
    return lista
  } catch {
    return locais
  }
}
