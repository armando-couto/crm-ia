/**
 * Estado do formulário do gerador de listas e a conversão de e para `Filtros`
 * (contrato da prospecção). O formulário guarda os itens de catálogo inteiros
 * (para mostrar os chips com nome); a API só recebe códigos.
 */
import { api } from '../../api'
import { separarCNPJs } from '../../cnpj'
import { formatNumber } from '../../format'
import {
  REGIMES,
  regimeLabels,
  type Catalogo,
  type CatalogoCnae,
  type CatalogoMunicipio,
  type Contagem,
  type Cota,
  type EmailTipoFiltro,
  type Filtros,
  type Ordem,
  type Porte,
  type Regime
} from '../../types-prospeccao'

export type ModoAbertura = '' | 'dias' | 'intervalo'

export interface FormFiltros {
  // 1. Segmento e empresa específica
  cnaes: CatalogoCnae[]
  cnae_secundario: boolean
  nome: string
  /** Texto colado; os CNPJs válidos saem de `separarCNPJs`. */
  cnpjs_texto: string
  socio_nome: string
  // 2. Localização
  ufs: string[]
  municipios: CatalogoMunicipio[]
  bairros: string[]
  ceps: string[]
  logradouro: string
  numero: string
  habitantes_min: number | null
  habitantes_max: number | null
  /** Raio em km em volta da única cidade escolhida. */
  raio_km: number | null
  // 3. Perfil
  portes: Porte[]
  matriz: 'todas' | 'matriz' | 'filial'
  naturezas: number[]
  abertura_modo: ModoAbertura
  abertura_ultimos_dias: number | null
  abertura_de: string
  abertura_ate: string
  capital_min: number | null
  capital_max: number | null
  // 4. Preferências
  com_celular: boolean
  com_telefone: boolean
  com_fixo: boolean
  com_email: boolean
  email_tipo: '' | EmailTipoFiltro
  ocultar_contador: boolean
  regimes: Regime[]
  mei: 'todos' | 'sim' | 'nao'
  incluir_pf: boolean
  divida: 'todos' | 'com' | 'sem'
  divida_min: number | null
  divida_max: number | null
  ordem: Ordem
}

/** Teto de empresas por lista (contrato 6.3). */
export const MAX_QUANTIDADE = 20000
/** Teto de CNPJs colados (contrato 2). */
export const MAX_CNPJS = 5000

/** Mínimo de letras de `nome` e `socio_nome`. */
export const MIN_LETRAS_NOME = 3
/** Faixa aceita do raio em km (contrato). */
export const RAIO_MIN_KM = 1
export const RAIO_MAX_KM = 300

/** Atalhos de "abertas nos últimos N dias". */
export const ATALHOS_ABERTURA: { dias: number; rotulo: string }[] = [
  { dias: 30, rotulo: '30 dias' },
  { dias: 90, rotulo: '90 dias' },
  { dias: 180, rotulo: '180 dias' },
  { dias: 365, rotulo: '1 ano' }
]

/** Atalhos de "abertas há mais de N anos" (vira intervalo com só a data final). */
export const ATALHOS_ABERTURA_ANTIGA: { anos: number; rotulo: string }[] = [
  { anos: 1, rotulo: '1 ano' },
  { anos: 3, rotulo: '3 anos' },
  { anos: 5, rotulo: '5 anos' },
  { anos: 10, rotulo: '10 anos' }
]

/** Atalhos de raio em km. */
export const ATALHOS_RAIO = [10, 25, 50, 100]

/** Faixas prontas de habitantes da cidade. */
export const FAIXAS_HABITANTES: { rotulo: string; min: number | null; max: number | null }[] = [
  { rotulo: 'Até 20 mil', min: null, max: 20000 },
  { rotulo: '20 a 100 mil', min: 20000, max: 100000 },
  { rotulo: '100 a 500 mil', min: 100000, max: 500000 },
  { rotulo: 'Mais de 500 mil', min: 500000, max: null }
]

/** Data local (AAAA-MM-DD) de N anos atrás. */
export function dataAnosAtras(anos: number, hoje: Date = new Date()): string {
  const d = new Date(hoje.getFullYear() - anos, hoje.getMonth(), hoje.getDate())
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}`
}

export function formVazio(): FormFiltros {
  return {
    cnaes: [],
    cnae_secundario: false,
    nome: '',
    cnpjs_texto: '',
    socio_nome: '',
    ufs: [],
    municipios: [],
    bairros: [],
    ceps: [],
    logradouro: '',
    numero: '',
    habitantes_min: null,
    habitantes_max: null,
    raio_km: null,
    portes: [],
    matriz: 'todas',
    naturezas: [],
    abertura_modo: '',
    abertura_ultimos_dias: null,
    abertura_de: '',
    abertura_ate: '',
    capital_min: null,
    capital_max: null,
    com_celular: false,
    com_telefone: false,
    com_fixo: false,
    com_email: false,
    email_tipo: '',
    // Ligada por padrão: telefone de contador não serve para prospectar.
    ocultar_contador: true,
    regimes: [],
    mei: 'todos',
    incluir_pf: false,
    divida: 'todos',
    divida_min: null,
    divida_max: null,
    ordem: 'relevancia'
  }
}

function positivo(n: number | null | undefined): n is number {
  return typeof n === 'number' && Number.isFinite(n) && n > 0
}

function numeroValido(n: number | null | undefined): n is number {
  return typeof n === 'number' && Number.isFinite(n)
}

/** CNPJs válidos do texto colado em "Pesquisar empresa específica". */
export function cnpjsDoForm(form: FormFiltros): string[] {
  return form.cnpjs_texto.trim() ? separarCNPJs(form.cnpjs_texto).validos : []
}

/** O raio vale com exatamente uma cidade (o centro) e um valor em km. */
export function raioAtivo(form: FormFiltros): boolean {
  return form.municipios.length === 1 && positivo(form.raio_km)
}

/**
 * Nome, sócio, rua, bairro e CEP são conferidos na ficha pelo serviço e só
 * valem com cidade, raio (que exige a cidade do centro) ou CNAE no mesmo
 * filtro; só com UF o serviço responde 422.
 */
export function localFinoPermitido(form: FormFiltros): boolean {
  return form.cnaes.length > 0 || form.municipios.length > 0
}

/** Letras de um termo de busca como o serviço conta: sem os espaços. */
export function letrasDoTermo(v: string): number {
  return v.replace(/\s+/g, '').length
}

/**
 * UFs marcadas que ficam de fora da busca porque há cidades escolhidas em
 * outros estados (com cidades, a busca vale só para as cidades).
 */
export function ufsSemCidade(form: FormFiltros): string[] {
  if (!form.municipios.length) return []
  const comCidade = new Set(form.municipios.map((m) => m.uf))
  return form.ufs.filter((uf) => !comCidade.has(uf))
}

/**
 * paraFiltros monta o `Filtros` da API só com o que realmente filtra: campo
 * vazio, `todos`/`todas` e chave desligada ficam de fora.
 */
export function paraFiltros(form: FormFiltros): Filtros {
  const f: Filtros = {}

  // CNPJs colados: o serviço ignora os demais filtros, exceto `incluir_pf`.
  const cnpjs = cnpjsDoForm(form)
  if (cnpjs.length) {
    f.cnpjs = cnpjs
    if (form.incluir_pf) f.incluir_pf = true
    return f
  }

  const subclasses = form.cnaes.filter((c) => c.nivel === 'subclasse').map((c) => Number(c.codigo))
  const prefixos = form.cnaes.filter((c) => c.nivel !== 'subclasse').map((c) => c.codigo)
  if (subclasses.length) f.cnaes = subclasses
  if (prefixos.length) f.cnae_prefixos = prefixos
  if (form.cnae_secundario && form.cnaes.length) f.cnae_secundario = true

  // Raio: a cidade escolhida é o centro e a busca passa das divisas (sem UF nem cidades).
  // Com cidades escolhidas a busca vale só para elas; a UF serve de recorte do seletor.
  if (raioAtivo(form)) {
    f.raio_km = form.raio_km as number
    f.raio_municipio = form.municipios[0].codigo
  } else if (form.municipios.length) f.municipios = form.municipios.map((m) => m.codigo)
  else if (form.ufs.length) f.ufs = [...form.ufs]

  if (localFinoPermitido(form)) {
    if (form.bairros.length) f.bairros = [...form.bairros]
    if (form.ceps.length) f.ceps = [...form.ceps]
  }
  const logradouro = form.logradouro.trim()
  if (letrasDoTermo(logradouro) >= MIN_LETRAS_NOME) {
    f.logradouro = logradouro
    const numero = form.numero.trim()
    if (numero) f.numero = numero
  }
  if (positivo(form.habitantes_min)) f.habitantes_min = Math.round(form.habitantes_min)
  if (positivo(form.habitantes_max)) f.habitantes_max = Math.round(form.habitantes_max)

  if (form.portes.length) f.portes = [...form.portes]
  if (form.matriz !== 'todas') f.matriz = form.matriz
  if (form.naturezas.length) f.naturezas = [...form.naturezas]

  if (form.abertura_modo === 'dias' && positivo(form.abertura_ultimos_dias)) {
    f.abertura_ultimos_dias = Math.round(form.abertura_ultimos_dias)
  } else if (form.abertura_modo === 'intervalo') {
    if (form.abertura_de) f.abertura_de = form.abertura_de
    if (form.abertura_ate) f.abertura_ate = form.abertura_ate
  }

  if (positivo(form.capital_min)) f.capital_min = form.capital_min
  if (positivo(form.capital_max)) f.capital_max = form.capital_max
  if (form.regimes.length) f.regimes = REGIMES.filter((r) => form.regimes.includes(r))

  if (form.incluir_pf) f.incluir_pf = true
  // `mei: 'sim'` só vale com `incluir_pf` (422 sem isso).
  if (form.mei === 'nao' || (form.mei === 'sim' && form.incluir_pf)) f.mei = form.mei

  if (form.divida !== 'todos') f.divida = form.divida
  if (form.divida !== 'sem') {
    if (positivo(form.divida_min)) f.divida_min = form.divida_min
    if (positivo(form.divida_max)) f.divida_max = form.divida_max
  }

  const nome = form.nome.trim()
  if (letrasDoTermo(nome) >= MIN_LETRAS_NOME) f.nome = nome
  const socio = form.socio_nome.trim()
  if (letrasDoTermo(socio) >= MIN_LETRAS_NOME) f.socio_nome = socio

  if (form.com_celular) f.com_celular = true
  if (form.com_telefone) f.com_telefone = true
  if (form.com_fixo) f.com_fixo = true
  if (form.com_email) f.com_email = true
  if (form.email_tipo) f.email_tipo = form.email_tipo
  if (form.ocultar_contador) f.ocultar_contador = true
  return f
}

/** Campos com mensagem de validação no formulário. */
export type CampoValidado =
  | 'nome'
  | 'socio_nome'
  | 'logradouro'
  | 'cnpjs'
  | 'numero'
  | 'habitantes'
  | 'raio'
  | 'abertura'
  | 'capital'
  | 'divida'

export type ErrosFiltros = Partial<Record<CampoValidado, string>>

function erroFaixa(min: number | null, max: number | null): string {
  if ((numeroValido(min) && min < 0) || (numeroValido(max) && max < 0)) return 'Use valores positivos.'
  if (numeroValido(min) && numeroValido(max) && min > 0 && max > 0 && min > max) return 'O mínimo é maior que o máximo.'
  return ''
}

/**
 * validarFormulario repete no navegador as regras do contrato que dão 422
 * `filtro_invalido`: com erro, a contagem não é pedida e o campo mostra a
 * mensagem.
 */
export function validarFormulario(form: FormFiltros): ErrosFiltros {
  const erros: ErrosFiltros = {}
  const cnpjs = cnpjsDoForm(form).length
  if (cnpjs > MAX_CNPJS) erros.cnpjs = `No máximo ${formatNumber(MAX_CNPJS)} CNPJs.`
  // Com CNPJs os demais filtros não vão (paraFiltros): nada mais a conferir.
  if (cnpjs) return erros

  // Com só UF o serviço recusa (422): o termo precisa de cidade, raio ou CNAE.
  if (!localFinoPermitido(form)) {
    const vale = (v: string) => letrasDoTermo(v) >= MIN_LETRAS_NOME
    if (vale(form.nome)) erros.nome = 'Para buscar por nome, escolha também uma cidade (ou raio) ou um CNAE.'
    if (vale(form.socio_nome)) erros.socio_nome = 'Para buscar por sócio, escolha também uma cidade (ou raio) ou um CNAE.'
    if (vale(form.logradouro)) erros.logradouro = 'Para buscar pela rua, escolha também uma cidade (ou raio) ou um CNAE.'
  }
  if (form.numero.trim() && !form.logradouro.trim()) erros.numero = 'Informe a rua para filtrar pelo número.'

  const habitantes = erroFaixa(form.habitantes_min, form.habitantes_max)
  if (habitantes) erros.habitantes = habitantes

  if (numeroValido(form.raio_km)) {
    if (form.raio_km < RAIO_MIN_KM || form.raio_km > RAIO_MAX_KM) erros.raio = `O raio vai de ${RAIO_MIN_KM} a ${RAIO_MAX_KM} km.`
    else if (form.municipios.length !== 1) erros.raio = 'O raio precisa de exatamente uma cidade escolhida (o centro).'
  }

  if (form.abertura_modo === 'intervalo' && form.abertura_de && form.abertura_ate && form.abertura_de > form.abertura_ate) {
    erros.abertura = 'A data inicial é depois da final.'
  }
  const capital = erroFaixa(form.capital_min, form.capital_max)
  if (capital) erros.capital = capital
  if (form.divida !== 'sem') {
    const divida = erroFaixa(form.divida_min, form.divida_max)
    if (divida) erros.divida = divida
  }
  return erros
}

/** temErros diz se algum erro impede contar, pré-visualizar e gerar. */
export function temErros(erros: ErrosFiltros): boolean {
  return Object.values(erros).some(Boolean)
}

/**
 * Avisos que não impedem a contagem: nome, sócio e rua curtos nem vão no filtro
 * (`paraFiltros` exige 3 letras), então a contagem segue enquanto o usuário
 * digita.
 */
export function avisosFormulario(form: FormFiltros): Partial<Record<'nome' | 'socio_nome' | 'logradouro', string>> {
  const avisos: Partial<Record<'nome' | 'socio_nome' | 'logradouro', string>> = {}
  const curto = (v: string) => {
    const n = letrasDoTermo(v)
    return n > 0 && n < MIN_LETRAS_NOME
  }
  if (curto(form.nome)) avisos.nome = `Digite pelo menos ${MIN_LETRAS_NOME} letras.`
  if (curto(form.socio_nome)) avisos.socio_nome = `Digite pelo menos ${MIN_LETRAS_NOME} letras do nome do sócio.`
  if (curto(form.logradouro)) avisos.logradouro = `Digite pelo menos ${MIN_LETRAS_NOME} letras da rua.`
  return avisos
}

// ===== Importar lista de CNAEs =====

export interface CodigosCnaeLidos {
  /** Só dígitos, sem repetição, na ordem em que apareceram. */
  codigos: string[]
  /** Trechos com número que não formam um código de CNAE. */
  invalidos: string[]
}

/**
 * lerCodigosCnae lê códigos colados (um por linha ou separados por vírgula,
 * ponto e vírgula ou espaço) em qualquer formato: 5611-2/01, 5611201, 56.11-2,
 * 47. Palavras sem número (a descrição colada junto) são ignoradas. Seis
 * dígitos são subclasse sem o zero da frente (0111-3/01 vira 111301).
 */
export function lerCodigosCnae(texto: string | null | undefined): CodigosCnaeLidos {
  const codigos: string[] = []
  const invalidos: string[] = []
  for (const trecho of (texto ?? '').split(/[\s,;|]+/)) {
    if (!/\d/.test(trecho)) continue
    let d = trecho.replace(/\D/g, '')
    if (d.length === 6) d = d.padStart(7, '0')
    if (![2, 3, 4, 5, 7].includes(d.length)) {
      invalidos.push(trecho)
      continue
    }
    if (!codigos.includes(d)) codigos.push(d)
  }
  return { codigos, invalidos }
}

/**
 * mesclarCnaes junta CNAEs novos aos já escolhidos sem repetir: um nível
 * inteiro (prefixo) dispensa os itens dele, e item já coberto por um prefixo
 * escolhido fica de fora.
 */
export function mesclarCnaes(atuais: CatalogoCnae[], novos: CatalogoCnae[]): { lista: CatalogoCnae[]; ignorados: CatalogoCnae[] } {
  let lista = [...atuais]
  const ignorados: CatalogoCnae[] = []
  for (const n of novos) {
    const coberto = lista.some((s) => s.codigo === n.codigo || (s.nivel !== 'subclasse' && n.codigo.startsWith(s.codigo)))
    if (coberto) {
      ignorados.push(n)
      continue
    }
    if (n.nivel !== 'subclasse') lista = lista.filter((s) => !s.codigo.startsWith(n.codigo))
    lista.push(n)
  }
  return { lista, ignorados }
}

/** Rótulos dos chips: os filtros guardados só têm códigos. */
export interface RotulosCatalogo {
  cnaes?: CatalogoCnae[]
  municipios?: CatalogoMunicipio[]
}

export function nivelPeloCodigo(codigo: string): CatalogoCnae['nivel'] {
  if (/^[A-Za-z]$/.test(codigo)) return 'secao'
  if (codigo.length <= 2) return 'divisao'
  if (codigo.length === 3) return 'grupo'
  if (codigo.length <= 5) return 'classe'
  return 'subclasse'
}

/**
 * deFiltros reconstrói o formulário a partir de um `Filtros` guardado
 * (segmento salvo ou lista). Código sem rótulo no catálogo vira chip com o
 * próprio código, para nunca sumir da tela.
 */
export function deFiltros(f: Filtros | null | undefined, ordem: Ordem = 'relevancia', rotulos: RotulosCatalogo = {}): FormFiltros {
  const form = formVazio()
  const filtros = f ?? {}
  form.ordem = ordem

  const porCodigoCnae = new Map((rotulos.cnaes ?? []).map((c) => [String(c.codigo), c]))
  const cnae = (codigo: string, subclasse: boolean): CatalogoCnae => {
    const achado = porCodigoCnae.get(codigo)
    if (achado && (achado.nivel === 'subclasse') === subclasse) return achado
    return { codigo, descricao: achado?.descricao ?? '', nivel: subclasse ? 'subclasse' : nivelPeloCodigo(codigo) }
  }
  form.cnaes = [
    ...(filtros.cnae_prefixos ?? []).map((p) => cnae(String(p), false)),
    ...(filtros.cnaes ?? []).map((c) => cnae(String(c).padStart(7, '0'), true))
  ]
  form.cnae_secundario = !!filtros.cnae_secundario

  form.nome = filtros.nome ?? ''
  form.cnpjs_texto = (filtros.cnpjs ?? []).join('\n')
  form.socio_nome = filtros.socio_nome ?? ''

  const porCodigoMun = new Map((rotulos.municipios ?? []).map((m) => [m.codigo, m]))
  const cidade = (codigo: number): CatalogoMunicipio => porCodigoMun.get(codigo) ?? { codigo, nome: `Cidade ${codigo}`, uf: '', empresas: 0 }
  if (positivo(filtros.raio_municipio)) {
    // O centro do raio volta como a única cidade escolhida.
    form.municipios = [cidade(filtros.raio_municipio)]
    form.raio_km = filtros.raio_km ?? null
  } else {
    form.municipios = (filtros.municipios ?? []).map(cidade)
  }
  const ufs = new Set<string>(filtros.ufs ?? [])
  for (const m of form.municipios) if (m.uf) ufs.add(m.uf)
  form.ufs = [...ufs]

  form.bairros = [...(filtros.bairros ?? [])]
  form.ceps = [...(filtros.ceps ?? [])]
  form.logradouro = filtros.logradouro ?? ''
  form.numero = filtros.numero ?? ''
  form.habitantes_min = filtros.habitantes_min ?? null
  form.habitantes_max = filtros.habitantes_max ?? null
  form.portes = [...(filtros.portes ?? [])]
  form.matriz = filtros.matriz ?? 'todas'
  form.naturezas = [...(filtros.naturezas ?? [])]

  if (positivo(filtros.abertura_ultimos_dias)) {
    form.abertura_modo = 'dias'
    form.abertura_ultimos_dias = filtros.abertura_ultimos_dias
  } else if (filtros.abertura_de || filtros.abertura_ate) {
    form.abertura_modo = 'intervalo'
    form.abertura_de = filtros.abertura_de ?? ''
    form.abertura_ate = filtros.abertura_ate ?? ''
  }

  form.capital_min = filtros.capital_min ?? null
  form.capital_max = filtros.capital_max ?? null
  form.regimes = REGIMES.filter((r) => (filtros.regimes ?? []).includes(r))
  // Segmento antigo com `simples`: vira o regime equivalente (toda empresa fora do
  // Simples ou já foi excluída ou nunca optou).
  if (!form.regimes.length && filtros.simples === 'sim') form.regimes = ['simples']
  if (!form.regimes.length && filtros.simples === 'nao') form.regimes = ['excluido_simples', 'fora_simples']
  form.mei = filtros.mei ?? 'todos'
  form.incluir_pf = !!filtros.incluir_pf
  form.divida = filtros.divida ?? 'todos'
  form.divida_min = filtros.divida_min ?? null
  form.divida_max = filtros.divida_max ?? null
  form.com_celular = !!filtros.com_celular
  form.com_telefone = !!filtros.com_telefone
  form.com_fixo = !!filtros.com_fixo
  form.com_email = !!filtros.com_email
  form.email_tipo = filtros.email_tipo ?? ''
  form.ocultar_contador = !!filtros.ocultar_contador
  return form
}

/**
 * Busca no catálogo os nomes dos CNAEs e das cidades de um `Filtros` guardado
 * (`catalogos/cnaes?codigos=` e `catalogos/municipios?codigos=`). Falha de
 * catálogo não impede o uso do segmento: os chips saem só com o código.
 */
export async function carregarRotulos(f: Filtros | null | undefined): Promise<RotulosCatalogo> {
  const codigosCnae = [...(f?.cnae_prefixos ?? []).map(String), ...(f?.cnaes ?? []).map((c) => String(c).padStart(7, '0'))]
  const codigosMun = [...(f?.municipios ?? []), ...(f?.raio_municipio ? [f.raio_municipio] : [])]
  const rotulos: RotulosCatalogo = {}
  await Promise.all([
    (async () => {
      if (!codigosCnae.length) return
      try {
        const partes = await Promise.all(
          lotes(codigosCnae).map((l) => api.get<Catalogo<CatalogoCnae>>(`/prospeccao/catalogos/cnaes?codigos=${l.join(',')}`))
        )
        rotulos.cnaes = partes.flatMap((p) => p?.itens ?? []).map((c) => ({ ...c, codigo: String(c.codigo) }))
      } catch {
        /* chips só com o código */
      }
    })(),
    (async () => {
      if (!codigosMun.length) return
      try {
        const partes = await Promise.all(
          lotes(codigosMun).map((l) => api.get<Catalogo<CatalogoMunicipio>>(`/prospeccao/catalogos/municipios?codigos=${l.join(',')}`))
        )
        rotulos.municipios = partes.flatMap((p) => p?.itens ?? [])
      } catch {
        /* chips só com o código */
      }
    })()
  ])
  return rotulos
}

/** Divide em lotes de 200 (teto de `?codigos=` nos catálogos). */
export function lotes<T>(lista: T[], tamanho = 200): T[][] {
  const saida: T[][] = []
  for (let i = 0; i < lista.length; i += tamanho) saida.push(lista.slice(i, i + tamanho))
  return saida
}

/** Código de CNAE como o vendedor conhece: 5611-2/01, 56.11-2, 56.1, 56. */
export function formatarCnae(codigo: string | number): string {
  const c = String(codigo)
  if (/^[A-Za-z]$/.test(c)) return `Seção ${c.toUpperCase()}`
  if (c.length === 7) return `${c.slice(0, 4)}-${c[4]}/${c.slice(5)}`
  if (c.length === 5) return `${c.slice(0, 2)}.${c.slice(2, 4)}-${c[4]}`
  if (c.length === 4) return `${c.slice(0, 2)}.${c.slice(2)}`
  if (c.length === 3) return `${c.slice(0, 2)}.${c[2]}`
  return c
}

export interface TetoQuantidade {
  /** Maior quantidade que dá para pedir agora (0 = não dá para gerar). */
  maximo: number
  /** O total real é desconhecido: "a lista pode sair menor que o pedido". */
  podeSairMenor: boolean
}

/**
 * Teto da quantidade da nova lista: `min(20.000, cota.restante, total)` com
 * contagem exata; sem total exato, `min(20.000, cota.restante)` com aviso.
 */
export function tetoQuantidade(contagem: Contagem | null | undefined, cota: Cota | null | undefined): TetoQuantidade {
  const restante = Math.max(0, cota?.restante ?? 0)
  if (contagem && contagem.total_modo === 'exato') {
    return { maximo: Math.max(0, Math.min(MAX_QUANTIDADE, restante, contagem.total)), podeSairMenor: false }
  }
  return { maximo: Math.min(MAX_QUANTIDADE, restante), podeSairMenor: true }
}

/** Sugestão de nome para a lista: "Restaurantes · Fortaleza/CE". */
export function sugerirNome(form: FormFiltros): string {
  const cnpjs = cnpjsDoForm(form).length
  if (cnpjs) return cnpjs === 1 ? '1 CNPJ informado' : `${formatNumber(cnpjs)} CNPJs informados`
  const partes: string[] = []
  const cnae = form.cnaes[0]
  if (cnae) {
    const descricao = cnae.descricao || `CNAE ${formatarCnae(cnae.codigo)}`
    partes.push(form.cnaes.length > 1 ? `${descricao} +${form.cnaes.length - 1}` : descricao)
  }
  if (form.municipios.length) {
    const m = form.municipios[0]
    const nome = m.uf ? `${m.nome}/${m.uf}` : m.nome
    if (raioAtivo(form)) partes.push(`${nome} + ${form.raio_km} km`)
    else partes.push(form.municipios.length > 1 ? `${nome} +${form.municipios.length - 1}` : nome)
  } else if (form.ufs.length) {
    partes.push(form.ufs.slice(0, 4).join(', ') + (form.ufs.length > 4 ? ` +${form.ufs.length - 4}` : ''))
  }
  const nome = partes.join(' · ')
  return nome.length > 90 ? `${nome.slice(0, 89)}…` : nome
}

/** Filtros em uso em "Pesquisar empresa específica" (bloco 1). */
export function usadosNaEmpresaEspecifica(form: FormFiltros): number {
  let n = 0
  if (form.nome.trim()) n++
  if (form.cnpjs_texto.trim()) n++
  if (form.socio_nome.trim()) n++
  return n
}

/** Filtros em uso em "Localização específica" (bloco 2). */
export function usadosNaLocalizacaoEspecifica(form: FormFiltros): number {
  let n = 0
  if (form.bairros.length) n++
  if (form.ceps.length) n++
  if (form.logradouro.trim() || form.numero.trim()) n++
  if (positivo(form.habitantes_min) || positivo(form.habitantes_max)) n++
  if (numeroValido(form.raio_km)) n++
  return n
}

/** Quantos filtros opcionais do bloco 3 estão em uso (aparece no bloco recolhido). */
export function usadosNoPerfil(form: FormFiltros): number {
  let n = 0
  if (form.portes.length) n++
  if (form.matriz !== 'todas') n++
  if (form.naturezas.length) n++
  if (form.abertura_modo === 'dias' ? positivo(form.abertura_ultimos_dias) : form.abertura_modo === 'intervalo' && (form.abertura_de || form.abertura_ate)) n++
  if (positivo(form.capital_min) || positivo(form.capital_max)) n++
  return n
}

/** Quantos itens do bloco 4 (contato, regime, MEI, dívida e ordem) fogem do padrão. */
export function usadosNasPreferencias(form: FormFiltros): number {
  let n = 0
  if (form.com_celular) n++
  if (form.com_telefone) n++
  if (form.com_fixo) n++
  if (form.com_email) n++
  if (form.email_tipo) n++
  if (form.ocultar_contador) n++
  if (form.regimes.length) n++
  if (form.mei !== 'todos') n++
  if (form.incluir_pf) n++
  if (form.divida !== 'todos' || positivo(form.divida_min) || positivo(form.divida_max)) n++
  if (form.ordem !== 'relevancia') n++
  return n
}

/**
 * Resumo legível de um `Filtros` guardado (aba de segmentos), sem consultar
 * catálogo: "2 CNAEs · CE · 3 cidades · com celular".
 */
export function resumoFiltros(f: Filtros | null | undefined): string {
  if (!f) return ''
  const partes: string[] = []
  const nCnae = (f.cnaes?.length ?? 0) + (f.cnae_prefixos?.length ?? 0)
  if (f.cnpjs?.length) partes.push(`${f.cnpjs.length} CNPJs colados`)
  if (nCnae) partes.push(nCnae === 1 ? `CNAE ${formatarCnae(String(f.cnae_prefixos?.[0] ?? f.cnaes?.[0] ?? ''))}` : `${nCnae} CNAEs`)
  if (f.raio_km && f.raio_municipio) partes.push(`raio de ${formatNumber(f.raio_km)} km`)
  else if (f.municipios?.length) partes.push(f.municipios.length === 1 ? '1 cidade' : `${f.municipios.length} cidades`)
  else if (f.ufs?.length) partes.push(f.ufs.length > 5 ? `${f.ufs.length} estados` : f.ufs.join(', '))
  if (f.logradouro) partes.push(`rua "${f.logradouro}"${f.numero ? `, ${f.numero}` : ''}`)
  if (f.habitantes_min || f.habitantes_max) partes.push('por habitantes')
  if (f.portes?.length) partes.push(`${f.portes.length} porte${f.portes.length > 1 ? 's' : ''}`)
  if (f.abertura_ultimos_dias) partes.push(`abertas há até ${f.abertura_ultimos_dias} dias`)
  else if (f.abertura_de || f.abertura_ate) partes.push('abertura em intervalo')
  if (f.divida === 'com') partes.push('com dívida ativa')
  if (f.divida === 'sem') partes.push('sem dívida ativa')
  if (f.regimes?.length) partes.push(f.regimes.length <= 2 ? f.regimes.map((r) => regimeLabels[r] ?? r).join(' ou ') : `${f.regimes.length} regimes`)
  if (f.socio_nome) partes.push(`sócio "${f.socio_nome}"`)
  if (f.com_celular) partes.push('com celular')
  if (f.com_fixo) partes.push('com fixo')
  if (f.com_email) partes.push('com e-mail')
  if (f.email_tipo === 'corporativo') partes.push('e-mail corporativo')
  if (f.email_tipo === 'pessoal') partes.push('e-mail pessoal')
  if (f.incluir_pf) partes.push('inclui pessoa física')
  return partes.join(' · ')
}
