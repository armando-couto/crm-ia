/**
 * Apoio da ficha da empresa (página /prospeccao/empresas/:cnpj, cartões da
 * pesquisa e aba Inteligência): endereço e mapa, contatos com origem e tipo,
 * idade da empresa, regimes, dívidas por trimestre, números da base e a linha
 * do tempo das atualizações. Nada aqui inventa dado: o que não veio da base
 * nem do enriquecimento fica de fora.
 */
import { formatDate, formatNumber } from '../../format'
import { formatarTelefone } from '../../telefone'
import {
  regimeEmpresaLabels,
  tipoTelefoneLabels,
  type DividaTrimestre,
  type Empresa,
  type Endereco,
  type EstatisticasBase,
  type PerfilContato,
  type RegimeAno,
  type Telefone
} from '../../types-prospeccao'

// ===== Endereço e mapa =====

export function formatarCep(cep: string | null | undefined): string {
  const d = (cep ?? '').replace(/\D/g, '')
  return d.length === 8 ? `${d.slice(0, 5)}-${d.slice(5)}` : (cep ?? '')
}

/** Rua, número e complemento: "Rua das Flores, 12, Sala 3". */
export function linhaRua(e: Endereco | null | undefined): string {
  if (!e) return ''
  const rua = [e.tipo_logradouro, e.logradouro].filter(Boolean).join(' ')
  return [rua, e.numero, e.complemento].filter(Boolean).join(', ')
}

/** Endereço completo numa linha: "Rua X, 12 · Centro · Fortaleza/CE · CEP 60000-000". */
export function enderecoTexto(e: Endereco | null | undefined): string {
  if (!e) return ''
  const cidade = e.municipio ? `${e.municipio}${e.uf ? `/${e.uf}` : ''}` : e.uf
  const cep = e.cep ? `CEP ${formatarCep(e.cep)}` : ''
  return [linhaRua(e), e.bairro, cidade, cep].filter(Boolean).join(' · ')
}

/**
 * URL de busca do Google Maps (não precisa de chave). Com endereço, busca o
 * endereço; sem ele, o nome da empresa na cidade.
 */
export function mapaUrl(alvo: Endereco | string | null | undefined, extra = ''): string {
  let consulta = ''
  if (typeof alvo === 'string') consulta = alvo
  else if (alvo) {
    const rua = [[alvo.tipo_logradouro, alvo.logradouro].filter(Boolean).join(' '), alvo.numero].filter(Boolean).join(', ')
    const cidade = [alvo.municipio, alvo.uf].filter(Boolean).join(' - ')
    consulta = [rua, alvo.bairro, cidade, formatarCep(alvo.cep)].filter(Boolean).join(', ')
  }
  consulta = [extra, consulta].filter(Boolean).join(', ').trim()
  return `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(consulta)}`
}

// ===== Idade =====

/** Anos completos desde a abertura (data AAAA-MM-DD); `null` sem data. */
export function idadeEmAnos(abertura: string | null | undefined, hoje: Date = new Date()): number | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(abertura ?? '')
  if (!m) return null
  const ano = Number(m[1])
  const mes = Number(m[2])
  const dia = Number(m[3])
  let anos = hoje.getFullYear() - ano
  if (hoje.getMonth() + 1 < mes || (hoje.getMonth() + 1 === mes && hoje.getDate() < dia)) anos--
  return Math.max(0, anos)
}

/** "menos de 1 ano", "1 ano", "12 anos". */
export function rotuloIdade(anos: number | null): string {
  if (anos === null) return ''
  if (anos < 1) return 'menos de 1 ano'
  return anos === 1 ? '1 ano' : `${anos} anos`
}

/** Data no formato brasileiro sem fuso (AAAA-MM-DD não vira o dia anterior). */
export function dataBr(valor: string | null | undefined): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(valor ?? '')
  if (m) return `${m[3]}/${m[2]}/${m[1]}`
  return formatDate(valor)
}

// ===== Contatos =====

export type OrigemFicha = 'cadastral' | 'enriquecido' | 'manual'
export type TipoEmailFicha = 'empresa' | 'pessoal' | 'contabilidade' | ''

export const origemFichaLabels: Record<OrigemFicha, string> = {
  cadastral: 'Cadastral',
  enriquecido: 'Enriquecido',
  manual: 'Manual'
}

export const tipoEmailFichaLabels: Record<TipoEmailFicha, string> = {
  empresa: 'Empresa',
  pessoal: 'Pessoal',
  contabilidade: 'Contabilidade',
  '': ''
}

export interface ContatoFicha {
  canal: 'telefone' | 'email'
  /** Como copiar: só dígitos no telefone, o e-mail como veio. */
  valor: string
  /** Como mostrar: "(85) 99999-0000". */
  exibicao: string
  /** "Celular", "Fixo", "E-mail". */
  rotulo: string
  origem: OrigemFicha
  /** O provedor indicou como o melhor contato. */
  recomendado: boolean
  tipoEmail: TipoEmailFicha
  pessoa: string
  whatsapp: boolean
  naoPerturbe: boolean
  invalido: boolean
  compartilhado: boolean
  validado: boolean
}

const WEBMAIL = /@(gmail|googlemail|hotmail|outlook|live|msn|yahoo|ymail|bol|uol|terra|ig|icloud|me|protonmail|zoho|aol|globo|r7)\.(com|com\.br|net|br)$/i

/** Tipo do e-mail: o que a fonte informou; sem informação, webmail gratuito é pessoal. */
export function tipoDoEmail(email: string, tipo?: string | null): TipoEmailFicha {
  const t = (tipo ?? '').toLowerCase()
  if (t === 'corporativo' || t === 'empresa' || t === 'comercial') return 'empresa'
  if (t === 'gratuito' || t === 'pessoal') return 'pessoal'
  if (t === 'contabilidade') return 'contabilidade'
  if (!email.includes('@')) return ''
  return WEBMAIL.test(email.trim()) ? 'pessoal' : 'empresa'
}

function origemDe(t: Pick<Telefone, 'origem'>, padrao: OrigemFicha): OrigemFicha {
  if (t.origem === 'wholead') return 'enriquecido'
  if (t.origem === 'receita') return 'cadastral'
  if (t.origem === 'manual') return 'manual'
  return padrao
}

/**
 * contatosDaFicha junta telefones e e-mails da base (cadastral) e do último
 * enriquecimento, sem repetir, enriquecidos primeiro (são os validados).
 */
export function contatosDaFicha(empresa: Pick<Empresa, 'telefones' | 'email' | 'email_tipo'> | null | undefined, perfil: PerfilContato | null | undefined): ContatoFicha[] {
  const saida: ContatoFicha[] = []
  const vistos = new Set<string>()
  const telefone = (t: Telefone, padrao: OrigemFicha) => {
    const digitos = (t?.numero ?? '').replace(/\D/g, '')
    if (!digitos || vistos.has(`t:${digitos}`)) return
    vistos.add(`t:${digitos}`)
    saida.push({
      canal: 'telefone',
      valor: digitos,
      exibicao: formatarTelefone(t.numero),
      rotulo: t.whatsapp ? 'WhatsApp' : tipoTelefoneLabels[t.tipo] ?? 'Telefone',
      origem: origemDe(t, padrao),
      recomendado: !!t.principal,
      tipoEmail: '',
      pessoa: t.pessoa ?? '',
      whatsapp: !!t.whatsapp,
      naoPerturbe: !!t.nao_perturbe,
      invalido: !!t.invalido,
      compartilhado: !!t.compartilhado,
      validado: padrao === 'enriquecido'
    })
  }
  const email = (valor: string, tipo: string | undefined, origem: OrigemFicha, pessoa = '', validado = false) => {
    const e = (valor ?? '').trim()
    if (!e || vistos.has(`e:${e.toLowerCase()}`)) return
    vistos.add(`e:${e.toLowerCase()}`)
    saida.push({
      canal: 'email',
      valor: e,
      exibicao: e,
      rotulo: 'E-mail',
      origem,
      recomendado: false,
      tipoEmail: tipoDoEmail(e, tipo),
      pessoa,
      whatsapp: false,
      naoPerturbe: false,
      invalido: false,
      compartilhado: false,
      validado
    })
  }
  for (const t of perfil?.telefones ?? []) telefone(t, 'enriquecido')
  for (const t of empresa?.telefones ?? []) telefone(t, 'cadastral')
  for (const e of perfil?.emails ?? []) email(e.email, e.tipo, 'enriquecido', e.pessoa ?? '', e.validado !== false)
  if (empresa?.email) email(empresa.email, empresa.email_tipo, 'cadastral')
  return saida
}

// ===== Site e redes (só do enriquecimento) =====

export interface LinkExterno {
  rede: string
  rotulo: string
  url: string
}

const ROTULO_REDE: Record<string, string> = {
  site: 'Site',
  instagram: 'Instagram',
  linkedin: 'LinkedIn',
  facebook: 'Facebook',
  youtube: 'YouTube',
  x: 'X',
  tiktok: 'TikTok'
}

const BASE_REDE: Record<string, string> = {
  instagram: 'https://instagram.com/',
  linkedin: 'https://www.linkedin.com/company/',
  facebook: 'https://facebook.com/',
  youtube: 'https://youtube.com/',
  x: 'https://x.com/',
  tiktok: 'https://tiktok.com/@'
}

export function urlSite(site: string | null | undefined): string {
  const s = (site ?? '').trim()
  if (!s) return ''
  return /^https?:\/\//i.test(s) ? s : `https://${s}`
}

/** Site sem protocolo nem barra final: "acme.com.br". */
export function siteCurto(site: string | null | undefined): string {
  return (site ?? '').trim().replace(/^https?:\/\//i, '').replace(/\/$/, '')
}

/** Site e redes sociais informados pelo enriquecimento. */
export function linksDoPerfil(perfil: PerfilContato | null | undefined): LinkExterno[] {
  if (!perfil) return []
  const links: LinkExterno[] = []
  const site = urlSite(perfil.site)
  if (site) links.push({ rede: 'site', rotulo: 'Site', url: site })
  for (const [rede, valor] of Object.entries(perfil.redes ?? {})) {
    const v = (valor ?? '').trim()
    if (!v) continue
    const url = /^https?:\/\//i.test(v) ? v : (BASE_REDE[rede] ?? 'https://') + v.replace(/^@/, '')
    links.push({ rede, rotulo: ROTULO_REDE[rede] ?? rede, url })
  }
  return links
}

// ===== Regime e dívidas =====

/** Rótulo do regime: código conhecido vira o rótulo da tela; texto da Receita vira "Lucro Presumido". */
export function rotuloRegime(regime: string | null | undefined): string {
  const r = (regime ?? '').trim()
  if (!r) return ''
  const conhecido = (regimeEmpresaLabels as Record<string, string>)[r.toLowerCase()]
  if (conhecido) return conhecido
  const minusculas = new Set(['de', 'da', 'do', 'das', 'dos', 'e'])
  return r
    .toLowerCase()
    .replace(/_/g, ' ')
    .split(/\s+/)
    .map((p, i) => (i > 0 && minusculas.has(p) ? p : p.charAt(0).toUpperCase() + p.slice(1)))
    .join(' ')
}

/** Anos em ordem crescente, um por ano (o último informado vence). */
export function regimesPorAno(historico: RegimeAno[] | null | undefined): RegimeAno[] {
  const porAno = new Map<number, RegimeAno>()
  for (const r of historico ?? []) if (r && Number.isFinite(r.ano)) porAno.set(r.ano, r)
  return [...porAno.values()].sort((a, b) => a.ano - b.ano)
}

/** "2026-T3" → "3º tri/2026"; outro formato volta como veio. */
export function rotuloTrimestre(referencia: string): string {
  const m = /^(\d{4})-?T(\d)$/i.exec(referencia ?? '')
  return m ? `${m[2]}º tri/${m[1]}` : referencia
}

/** Trimestres do mais recente para o mais antigo. */
export function dividasPorTrimestre(historico: DividaTrimestre[] | null | undefined): DividaTrimestre[] {
  return [...(historico ?? [])].sort((a, b) => b.referencia.localeCompare(a.referencia))
}

/** Nenhum dos trimestres carregados tem dívida (ou não há trimestre carregado). */
export function semDividaNoHistorico(historico: DividaTrimestre[] | null | undefined): boolean {
  return !(historico ?? []).some((d) => (d.total ?? 0) > 0)
}

// ===== Números da base =====

export type Direcao = 'sobe' | 'desce' | 'igual'

export interface Variacao {
  texto: string
  direcao: Direcao
}

/** +1,53% / −0,40% / 0%; `null` quando a variação é desconhecida. */
export function formatVariacao(v: number | null | undefined): Variacao | null {
  if (typeof v !== 'number' || !Number.isFinite(v)) return null
  const abs = Math.abs(v).toLocaleString('pt-BR', { minimumFractionDigits: 0, maximumFractionDigits: 2 })
  if (Math.abs(v) < 0.005) return { texto: '0%', direcao: 'igual' }
  return v > 0 ? { texto: `+${abs}%`, direcao: 'sobe' } : { texto: `−${abs}%`, direcao: 'desce' }
}

const MESES = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro']

/**
 * "2026-11" → "novembro de 2026"; "2026-T3" → "3º trimestre de 2026";
 * "2026-05-14.1a2b3c4d" (publicação dos regimes: data + hash) → "14/05/2026";
 * "2025" → "2025".
 */
export function rotuloReferencia(ref: string | null | undefined): string {
  const r = (ref ?? '').trim()
  let m = /^(\d{4})-(\d{2})-(\d{2})(?:\.[0-9a-f]+)?$/i.exec(r)
  if (m) return r.startsWith('0000') ? '' : `${m[3]}/${m[2]}/${m[1]}`
  m = /^(\d{4})-(\d{2})$/.exec(r)
  if (m && Number(m[2]) >= 1 && Number(m[2]) <= 12) return `${MESES[Number(m[2]) - 1]} de ${m[1]}`
  m = /^(\d{4})-?T(\d)$/i.exec(r)
  if (m) return `${m[2]}º trimestre de ${m[1]}`
  return r
}

export interface EventoBase {
  chave: string
  /** RFC 3339 ou AAAA-MM-DD, quando conhecida. */
  data: string | null
  titulo: string
  texto: string
}

/**
 * Linha do tempo "Atualizações da base", montada só com as datas de
 * referência que o serviço informa (nada de novidade inventada).
 */
export function linhaDoTempo(e: EstatisticasBase | null | undefined): EventoBase[] {
  if (!e) return []
  const eventos: EventoBase[] = []
  if (e.atualizada_em) {
    eventos.push({
      chave: 'base',
      data: e.atualizada_em,
      titulo: 'Base atualizada',
      texto: `${formatNumber(e.empresas_ativas)} empresas ativas e ${formatNumber(e.socios)} sócios disponíveis para pesquisa.`
    })
  }
  if (e.referencia_cnpj) {
    eventos.push({
      chave: 'cnpj',
      data: null,
      titulo: 'Cadastro de empresas (Receita Federal)',
      texto: `Dados abertos do CNPJ com referência de ${rotuloReferencia(e.referencia_cnpj)}.`
    })
  }
  if (e.referencia_pgfn) {
    eventos.push({
      chave: 'pgfn',
      data: null,
      titulo: 'Dívida ativa da União (PGFN)',
      texto: `${formatNumber(e.empresas_com_divida)} empresas com dívida ativa, referência do ${rotuloReferencia(e.referencia_pgfn)}.`
    })
  }
  if (e.referencia_regimes) {
    // A referência dos regimes é a data da publicação da Receita (com um
    // hash); valores sem data (base de demonstração) saem sem referência.
    const pub = /^\d{2}\/\d{2}\/\d{4}$/.test(rotuloReferencia(e.referencia_regimes)) ? rotuloReferencia(e.referencia_regimes) : ''
    eventos.push({
      chave: 'regimes',
      data: null,
      titulo: 'Regimes tributários (Receita Federal)',
      texto: pub
        ? `Lucro real, presumido, arbitrado e imunes/isentas, publicação de ${pub}.`
        : 'Lucro real, presumido, arbitrado e imunes/isentas, pelos anos declarados à Receita.'
    })
  }
  return eventos
}
