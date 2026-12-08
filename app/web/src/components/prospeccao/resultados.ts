/**
 * Apoio da tela de resultados da pesquisa (prévia em cartões): os filtros
 * aplicados como chips removíveis, os cartões "Contatos desta pesquisa" a
 * partir das parciais da contagem e a busca rápida do início.
 */
import { formatMoney, formatNumber } from '../../format'
import {
  dividaFiltroLabels,
  emailTipoFiltroLabels,
  matrizLabels,
  porteLabels,
  regimeLabels,
  type CatalogoCnae,
  type CatalogoMunicipio,
  type Contagem
} from '../../types-prospeccao'
import { ehTodosDe, rotuloNivel, rotuloTodosDe } from './cnae'
import { ATALHOS_ABERTURA, cnpjsDoForm, formVazio, formatarCnae, raioAtivo, type FormFiltros } from './filtros'

// ===== Filtros aplicados =====

export interface ChipFiltro {
  /** Identifica o que remover: "cnae:5611201", "uf:CE", "com_celular"... */
  chave: string
  rotulo: string
}

function rotuloCnae(c: CatalogoCnae): string {
  if (ehTodosDe(c)) return c.descricao ? rotuloTodosDe(c) : rotuloNivel(c)
  return c.descricao ? `${formatarCnae(c.codigo)} ${c.descricao}` : `CNAE ${formatarCnae(c.codigo)}`
}

function faixa(rotulo: string, min: number | null, max: number | null, fmt: (n: number) => string): string {
  if (min && max) return `${rotulo} de ${fmt(min)} a ${fmt(max)}`
  if (min) return `${rotulo} a partir de ${fmt(min)}`
  if (max) return `${rotulo} até ${fmt(max)}`
  return ''
}

/**
 * chipsDoForm lista o que está filtrando agora, na ordem do formulário, para
 * o resumo da pesquisa. Cada chip pode ser removido com `removerChip`.
 */
export function chipsDoForm(form: FormFiltros): ChipFiltro[] {
  const chips: ChipFiltro[] = []
  const cnpjs = cnpjsDoForm(form)
  if (cnpjs.length) {
    chips.push({ chave: 'cnpjs', rotulo: cnpjs.length === 1 ? '1 CNPJ informado' : `${formatNumber(cnpjs.length)} CNPJs informados` })
    return chips
  }
  for (const c of form.cnaes) chips.push({ chave: `cnae:${c.codigo}`, rotulo: rotuloCnae(c) })
  if (form.cnae_secundario && form.cnaes.length) chips.push({ chave: 'cnae_secundario', rotulo: 'Inclui CNAE secundário' })
  if (raioAtivo(form)) {
    const m = form.municipios[0]
    chips.push({ chave: `municipio:${m.codigo}`, rotulo: `${m.nome}${m.uf ? `/${m.uf}` : ''} + ${form.raio_km} km` })
  } else if (form.municipios.length) {
    for (const m of form.municipios) chips.push({ chave: `municipio:${m.codigo}`, rotulo: `${m.nome}${m.uf ? `/${m.uf}` : ''}` })
  } else {
    for (const uf of form.ufs) chips.push({ chave: `uf:${uf}`, rotulo: uf })
  }
  for (const b of form.bairros) chips.push({ chave: `bairro:${b}`, rotulo: `Bairro ${b}` })
  for (const c of form.ceps) chips.push({ chave: `cep:${c}`, rotulo: `CEP ${c}` })
  if (form.logradouro.trim()) chips.push({ chave: 'logradouro', rotulo: `Rua "${form.logradouro.trim()}"${form.numero.trim() ? `, ${form.numero.trim()}` : ''}` })
  if (form.nome.trim()) chips.push({ chave: 'nome', rotulo: `Nome contém "${form.nome.trim()}"` })
  if (form.socio_nome.trim()) chips.push({ chave: 'socio_nome', rotulo: `Sócio "${form.socio_nome.trim()}"` })
  const hab = faixa('Cidades', form.habitantes_min, form.habitantes_max, (n) => `${formatNumber(n)} hab.`)
  if (hab) chips.push({ chave: 'habitantes', rotulo: hab })
  for (const p of form.portes) chips.push({ chave: `porte:${p}`, rotulo: porteLabels[p] })
  if (form.matriz !== 'todas') chips.push({ chave: 'matriz', rotulo: matrizLabels[form.matriz] })
  if (form.naturezas.length) chips.push({ chave: 'naturezas', rotulo: form.naturezas.length === 1 ? '1 natureza jurídica' : `${form.naturezas.length} naturezas jurídicas` })
  if (form.abertura_modo === 'dias' && form.abertura_ultimos_dias) {
    const atalho = ATALHOS_ABERTURA.find((a) => a.dias === form.abertura_ultimos_dias)
    chips.push({ chave: 'abertura', rotulo: `Abertas nos últimos ${atalho ? atalho.rotulo : `${form.abertura_ultimos_dias} dias`}` })
  } else if (form.abertura_modo === 'intervalo' && (form.abertura_de || form.abertura_ate)) {
    chips.push({ chave: 'abertura', rotulo: 'Abertura em intervalo' })
  }
  const capital = faixa('Capital', form.capital_min, form.capital_max, formatMoney)
  if (capital) chips.push({ chave: 'capital', rotulo: capital })
  for (const r of form.regimes) chips.push({ chave: `regime:${r}`, rotulo: regimeLabels[r] })
  if (form.mei !== 'todos') chips.push({ chave: 'mei', rotulo: form.mei === 'sim' ? 'Só MEI' : 'Sem MEI' })
  if (form.incluir_pf) chips.push({ chave: 'incluir_pf', rotulo: 'Inclui pessoa física' })
  if (form.divida !== 'todos') chips.push({ chave: 'divida', rotulo: dividaFiltroLabels[form.divida] })
  if (form.com_celular) chips.push({ chave: 'com_celular', rotulo: 'Com celular' })
  if (form.com_telefone) chips.push({ chave: 'com_telefone', rotulo: 'Com telefone' })
  if (form.com_fixo) chips.push({ chave: 'com_fixo', rotulo: 'Com fixo' })
  if (form.com_email) chips.push({ chave: 'com_email', rotulo: 'Com e-mail' })
  if (form.email_tipo) chips.push({ chave: 'email_tipo', rotulo: `E-mail ${emailTipoFiltroLabels[form.email_tipo].toLowerCase()}` })
  return chips
}

/** removerChip devolve uma cópia do formulário sem o filtro do chip. */
export function removerChip(form: FormFiltros, chave: string): FormFiltros {
  const f: FormFiltros = { ...form }
  const [tipo, ...resto] = chave.split(':')
  const valor = resto.join(':')
  const vazio = formVazio()
  switch (tipo) {
    case 'cnpjs':
      f.cnpjs_texto = ''
      break
    case 'cnae':
      f.cnaes = form.cnaes.filter((c) => c.codigo !== valor)
      break
    case 'cnae_secundario':
      f.cnae_secundario = false
      break
    case 'municipio':
      f.municipios = form.municipios.filter((m) => String(m.codigo) !== valor)
      if (!f.municipios.length) f.raio_km = null
      break
    case 'uf':
      f.ufs = form.ufs.filter((u) => u !== valor)
      break
    case 'bairro':
      f.bairros = form.bairros.filter((b) => b !== valor)
      break
    case 'cep':
      f.ceps = form.ceps.filter((c) => c !== valor)
      break
    case 'logradouro':
      f.logradouro = ''
      f.numero = ''
      break
    case 'habitantes':
      f.habitantes_min = null
      f.habitantes_max = null
      break
    case 'porte':
      f.portes = form.portes.filter((p) => p !== valor)
      break
    case 'regime':
      f.regimes = form.regimes.filter((r) => r !== valor)
      break
    case 'abertura':
      f.abertura_modo = ''
      f.abertura_ultimos_dias = null
      f.abertura_de = ''
      f.abertura_ate = ''
      break
    case 'capital':
      f.capital_min = null
      f.capital_max = null
      break
    case 'divida':
      f.divida = 'todos'
      f.divida_min = null
      f.divida_max = null
      break
    case 'incluir_pf':
      f.incluir_pf = false
      if (f.mei === 'sim') f.mei = 'todos'
      break
    case 'nome':
    case 'socio_nome':
    case 'matriz':
    case 'naturezas':
    case 'mei':
    case 'com_celular':
    case 'com_telefone':
    case 'com_fixo':
    case 'com_email':
    case 'email_tipo':
      ;(f as any)[tipo] = (vazio as any)[tipo]
      break
  }
  return f
}

// ===== Contatos desta pesquisa =====

export type TipoCartaoContato = 'celular' | 'fixo' | 'email_corporativo' | 'email_pessoal' | 'email' | 'divida'

export interface CartaoContato {
  tipo: TipoCartaoContato
  rotulo: string
  descricao: string
  valor: number
  /** Percentual do total (uma casa), ou `null` quando o total não é exato. */
  percentual: number | null
  /** O filtro correspondente já está ligado. */
  ativo: boolean
}

/** Percentual com uma casa: 50 de 323 → 15,5. `null` sem base. */
export function percentualDe(parte: number, total: number): number | null {
  if (!total || total <= 0 || !Number.isFinite(parte)) return null
  return Math.round((parte / total) * 1000) / 10
}

export function formatPercentual(p: number | null): string {
  if (p === null) return ''
  return `${p.toLocaleString('pt-BR', { maximumFractionDigits: 1 })}%`
}

function valido(n: number | null | undefined): n is number {
  return typeof n === 'number' && Number.isFinite(n)
}

/**
 * cartoesContato monta os cartões a partir de `parciais` (parcial nula ou
 * ausente fica de fora). Sem os tipos de e-mail (serviço antigo), mostra o
 * cartão de e-mail em geral.
 */
export function cartoesContato(contagem: Contagem | null | undefined, form: FormFiltros): CartaoContato[] {
  const p = contagem?.parciais
  if (!contagem || !p) return []
  const total = contagem.total_modo === 'exato' ? contagem.total : 0
  const cartoes: CartaoContato[] = []
  const add = (tipo: TipoCartaoContato, rotulo: string, descricao: string, valor: number | null | undefined, ativo: boolean) => {
    if (!valido(valor)) return
    cartoes.push({ tipo, rotulo, descricao, valor, percentual: percentualDe(valor, total), ativo })
  }
  add('celular', 'Celular', 'empresas com celular', p.com_celular, form.com_celular)
  add('fixo', 'Telefone fixo', 'empresas com fixo', p.com_fixo, form.com_fixo)
  if (valido(p.com_email_corporativo) || valido(p.com_email_pessoal)) {
    add('email_corporativo', 'E-mail corporativo', 'com e-mail da empresa', p.com_email_corporativo, form.email_tipo === 'corporativo')
    add('email_pessoal', 'E-mail pessoal', 'com Gmail, Hotmail…', p.com_email_pessoal, form.email_tipo === 'pessoal')
  } else {
    add('email', 'E-mail', 'empresas com e-mail', p.com_email, form.com_email)
  }
  if (form.divida !== 'sem') add('divida', 'Com dívida ativa', 'na PGFN', p.com_divida, form.divida === 'com')
  return cartoes
}

/**
 * alternarCartao liga (ou desliga, se já ligado) o filtro do cartão clicado e
 * devolve o formulário novo.
 */
export function alternarCartao(form: FormFiltros, tipo: TipoCartaoContato): FormFiltros {
  const f: FormFiltros = { ...form }
  switch (tipo) {
    case 'celular':
      f.com_celular = !form.com_celular
      break
    case 'fixo':
      f.com_fixo = !form.com_fixo
      break
    case 'email':
      f.com_email = !form.com_email
      break
    case 'email_corporativo':
      f.email_tipo = form.email_tipo === 'corporativo' ? '' : 'corporativo'
      break
    case 'email_pessoal':
      f.email_tipo = form.email_tipo === 'pessoal' ? '' : 'pessoal'
      break
    case 'divida':
      f.divida = form.divida === 'com' ? 'todos' : 'com'
      break
  }
  return f
}

// ===== Busca rápida =====

export interface BuscaRapidaValor {
  cnaes: CatalogoCnae[]
  uf: string
  municipios: CatalogoMunicipio[]
}

/** formDaBuscaRapida parte do formulário vazio (contador oculto ligado) com segmento e lugar. */
export function formDaBuscaRapida(v: BuscaRapidaValor): FormFiltros {
  const form = formVazio()
  form.cnaes = [...v.cnaes]
  form.municipios = v.uf ? v.municipios.filter((m) => !m.uf || m.uf === v.uf) : [...v.municipios]
  const ufs = new Set<string>()
  if (v.uf) ufs.add(v.uf)
  for (const m of form.municipios) if (m.uf) ufs.add(m.uf)
  form.ufs = [...ufs]
  return form
}

/** A busca rápida precisa de um segmento ou de um lugar (mesma regra dos filtros obrigatórios). */
export function buscaRapidaPronta(v: BuscaRapidaValor): boolean {
  return v.cnaes.length > 0 || !!v.uf || v.municipios.length > 0
}
