// Início da prospecção, resultados em cartões, ficha da empresa e seções da
// base pública na aba Inteligência (referência: vídeo do concorrente, com
// visual e textos próprios).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '../src/stores/auth'
import ProspectingView from '../src/views/ProspectingView.vue'
import ProspectCompanyView from '../src/views/ProspectCompanyView.vue'
import BasePublicaSecoes from '../src/components/intel/BasePublicaSecoes.vue'
import CnaePicker from '../src/components/prospeccao/CnaePicker.vue'
import {
  contatosDaFicha,
  dividasPorTrimestre,
  formatVariacao,
  idadeEmAnos,
  linhaDoTempo,
  linksDoPerfil,
  mapaUrl,
  regimesPorAno,
  rotuloIdade,
  rotuloReferencia,
  rotuloRegime,
  rotuloTrimestre,
  semDividaNoHistorico,
  tipoDoEmail
} from '../src/components/prospeccao/ficha'
import {
  alternarCartao,
  buscaRapidaPronta,
  cartoesContato,
  chipsDoForm,
  formDaBuscaRapida,
  percentualDe,
  removerChip
} from '../src/components/prospeccao/resultados'
import { ehTodosDe, ordenarOpcoes, rotuloTodosDe } from '../src/components/prospeccao/cnae'
import { carregarPesquisas, juntarPesquisa, lerLocais, registrarPesquisa } from '../src/components/prospeccao/pesquisasRecentes'
import { deFiltros, formVazio, formatarCnae, nivelPeloCodigo, paraFiltros } from '../src/components/prospeccao/filtros'
import type { Contagem, Empresa, EstatisticasBase, FichaEmpresa, PerfilContato, ResumoPlataforma } from '../src/types-prospeccao'

const push = vi.fn()
const replace = vi.fn()
const back = vi.fn()
let params: Record<string, string> = {}
vi.mock('vue-router', () => ({
  useRouter: () => ({ push, replace, back }),
  useRoute: () => ({ params, query: {} })
}))

const stubs = { RouterLink: { props: ['to'], template: '<a class="router-link" :data-to="JSON.stringify(to)"><slot /></a>' } }

function resposta(body: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: { get: () => null },
    text: () => Promise.resolve(body === undefined ? '' : JSON.stringify(body))
  }
}

interface Chamada {
  metodo: string
  caminho: string
  corpo: any
}
let chamadas: Chamada[] = []
let responder: (metodo: string, caminho: string, corpo: any) => unknown = () => ({})

function instalarFetch() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init: RequestInit = {}) => {
      const caminho = String(url).replace(/^.*\/api\/v1/, '')
      const metodo = init.method ?? 'GET'
      const corpo = typeof init.body === 'string' ? JSON.parse(init.body) : undefined
      chamadas.push({ metodo, caminho, corpo })
      const r: any = await responder(metodo, caminho, corpo)
      if (r && typeof r === 'object' && '__status' in r) return resposta(r.body, r.__status)
      return resposta(r)
    })
  )
}

function login(permissoes: Record<string, boolean> = { 'prospecting.view': true, 'prospecting.manage': true }) {
  const auth = useAuthStore()
  auth.user = { id: 7, name: 'Ana', email: 'a@exemplo.com.br', role: 'manager', active: true, created_at: '', updated_at: '' } as any
  auth.permissions = permissoes
}

// ===== Dados =====

function empresa(parcial: Partial<Empresa> = {}): Empresa {
  return {
    cnpj: '11222333000181',
    matriz: true,
    razao_social: 'PADARIA EXEMPLO LTDA',
    nome_fantasia: 'Pão Bom',
    natureza: { codigo: 2062, descricao: 'Sociedade Empresária Limitada' },
    pessoa_fisica: false,
    porte: 'me',
    capital: 150000,
    abertura: '2018-04-23',
    situacao: 'ATIVA',
    situacao_desde: '2018-04-23',
    simples: false,
    mei: false,
    cnae: { codigo: 1091102, descricao: 'Fabricação de produtos de padaria' },
    cnaes_secundarios: [{ codigo: 4721102, descricao: 'Padaria e confeitaria com predominância de revenda' }],
    endereco: {
      tipo_logradouro: 'RUA',
      logradouro: 'DAS FLORES',
      numero: '12',
      complemento: 'LOJA 1',
      bairro: 'CENTRO',
      cep: '60000000',
      municipio: 'FORTALEZA',
      municipio_codigo: 1389,
      uf: 'CE'
    },
    telefones: [
      { numero: '8533334444', tipo: 'fixo', origem: 'receita' },
      { numero: '85999990001', tipo: 'celular', origem: 'receita' }
    ],
    email: 'contato@paobom.com.br',
    email_tipo: 'corporativo',
    socios: [{ nome: 'MARIA SOUZA', qualificacao: 'Sócio-Administrador', desde: '2018-04-23', tipo: 'pf', documento: '***123456**', faixa_etaria: '41 a 50 anos' }],
    divida: null,
    regime: 'lucro_presumido',
    qualidade: 70,
    referencia: '2026-11',
    simples_opcao: '2018-05-01',
    simples_exclusao: '2021-01-01',
    mei_opcao: null,
    mei_exclusao: null,
    regimes_historico: [
      { ano: 2022, regime: 'LUCRO PRESUMIDO' },
      { ano: 2021, regime: 'lucro_real' }
    ],
    dividas_historico: [
      { referencia: '2026-T2', total: 0, inscricoes: 0 },
      { referencia: '2026-T3', total: 0, inscricoes: 0 }
    ],
    filiais: [
      { cnpj: '11222333000181', nome_fantasia: 'Pão Bom', abertura: '2018-04-23', municipio: 'FORTALEZA', uf: 'CE', matriz: true, situacao: 'ativa', divida_total: null },
      { cnpj: '11222333000262', nome_fantasia: null, abertura: '2022-10-18', municipio: 'CAUCAIA', uf: 'CE', matriz: false, situacao: 'ativa', divida_total: 8448.4 }
    ],
    filiais_total: 2,
    ...parcial
  }
}

function perfil(parcial: Partial<PerfilContato> = {}): PerfilContato {
  return {
    provedor: 'wholead',
    demo: false,
    consultado_em: '2026-12-01T10:00:00Z',
    telefones: [{ numero: '85988887777', tipo: 'celular', whatsapp: true, principal: true }],
    emails: [{ email: 'maria@gmail.com', tipo: '' }],
    pessoas: [],
    funcionarios_faixa: '10 a 49',
    faturamento_faixa: 'R$ 360 mil a R$ 4,8 milhões',
    site: 'paobom.com.br',
    observacao: '',
    redes: { instagram: '@paobom' },
    ...parcial
  }
}

function fichaResposta(parcial: Partial<FichaEmpresa> = {}): FichaEmpresa {
  return { empresa: empresa(), crm: { company_id: null, lead_id: null, listas: [] }, enriquecimento: null, ...parcial }
}

function resumo(): ResumoPlataforma {
  return {
    habilitada: true,
    motivo: '',
    cota: { mes: '2026-12', limite: 5000, usado: 100, restante: 4900 },
    base: {
      pronta: true,
      amostra: false,
      referencia_cnpj: '2026-11',
      referencia_pgfn: '2026-T3',
      versao: 'v2',
      empresas: 28654378,
      carga: { estado: 'ociosa', percentual: 0, etapa: '', erro: '' }
    }
  }
}

const estatisticas: EstatisticasBase = {
  empresas_ativas: 28654378,
  socios: 28671796,
  empresas_com_divida: 5356673,
  divida_total: 2.8e12,
  referencia_cnpj: '2026-11',
  referencia_pgfn: '2026-T3',
  referencia_regimes: '2025',
  atualizada_em: '2026-11-15T03:00:00Z',
  variacao: { empresas_ativas: 1.53, socios: -0.4, empresas_com_divida: null }
}

// ===== Funções puras =====

describe('ficha: endereço, idade, contatos, regimes e dívidas', () => {
  it('monta a URL de busca do Google Maps a partir do endereço', () => {
    const url = mapaUrl(empresa().endereco)
    expect(url.startsWith('https://www.google.com/maps/search/?api=1&query=')).toBe(true)
    expect(decodeURIComponent(url.split('query=')[1])).toBe('RUA DAS FLORES, 12, CENTRO, FORTALEZA - CE, 60000-000')
    expect(decodeURIComponent(mapaUrl('FORTALEZA - CE', 'Pão Bom').split('query=')[1])).toBe('Pão Bom, FORTALEZA - CE')
  })

  it('calcula a idade da empresa em anos completos', () => {
    const hoje = new Date(2026, 11, 8)
    expect(idadeEmAnos('2018-04-23', hoje)).toBe(8)
    expect(idadeEmAnos('2018-12-09', hoje)).toBe(7)
    expect(idadeEmAnos('2026-01-07', hoje)).toBe(0)
    expect(idadeEmAnos(null, hoje)).toBeNull()
    expect(rotuloIdade(0)).toBe('menos de 1 ano')
    expect(rotuloIdade(1)).toBe('1 ano')
  })

  it('junta contatos da base e do enriquecimento sem repetir, com origem e tipo de e-mail', () => {
    const e = empresa({ telefones: [...empresa().telefones, { numero: '85988887777', tipo: 'celular', origem: 'receita' }] })
    const c = contatosDaFicha(e, perfil())
    const tels = c.filter((x) => x.canal === 'telefone')
    expect(tels.map((t) => t.valor)).toEqual(['85988887777', '8533334444', '85999990001'])
    expect(tels[0]).toMatchObject({ origem: 'enriquecido', recomendado: true, whatsapp: true, rotulo: 'WhatsApp', exibicao: '(85) 98888-7777' })
    expect(tels[1]).toMatchObject({ origem: 'cadastral', rotulo: 'Fixo', exibicao: '(85) 3333-4444' })
    const emails = c.filter((x) => x.canal === 'email')
    expect(emails).toHaveLength(2)
    expect(emails[0]).toMatchObject({ valor: 'maria@gmail.com', origem: 'enriquecido', tipoEmail: 'pessoal' })
    expect(emails[1]).toMatchObject({ valor: 'contato@paobom.com.br', origem: 'cadastral', tipoEmail: 'empresa' })
    expect(tipoDoEmail('x@escritorio.com.br', 'contabilidade')).toBe('contabilidade')
  })

  it('só traz site e redes que o enriquecimento informou', () => {
    expect(linksDoPerfil(null)).toEqual([])
    expect(linksDoPerfil(perfil())).toEqual([
      { rede: 'site', rotulo: 'Site', url: 'https://paobom.com.br' },
      { rede: 'instagram', rotulo: 'Instagram', url: 'https://instagram.com/paobom' }
    ])
  })

  it('ordena regimes por ano e dívidas do trimestre mais recente', () => {
    expect(regimesPorAno(empresa().regimes_historico).map((r) => r.ano)).toEqual([2021, 2022])
    expect(rotuloRegime('LUCRO PRESUMIDO')).toBe('Lucro Presumido')
    expect(rotuloRegime('lucro_real')).toBe('Lucro Real')
    expect(rotuloRegime('IMUNE DE IRPJ')).toBe('Imune de Irpj')
    expect(rotuloTrimestre('2026-T3')).toBe('3º tri/2026')
    expect(dividasPorTrimestre(empresa().dividas_historico).map((d) => d.referencia)).toEqual(['2026-T3', '2026-T2'])
    expect(semDividaNoHistorico(empresa().dividas_historico)).toBe(true)
    expect(semDividaNoHistorico([{ referencia: '2026-T3', total: 10, inscricoes: 1 }])).toBe(false)
  })

  it('formata a variação e monta a linha do tempo só com as referências informadas', () => {
    expect(formatVariacao(1.53)).toEqual({ texto: '+1,53%', direcao: 'sobe' })
    expect(formatVariacao(-0.4)).toEqual({ texto: '−0,4%', direcao: 'desce' })
    expect(formatVariacao(0)).toEqual({ texto: '0%', direcao: 'igual' })
    expect(formatVariacao(null)).toBeNull()
    expect(rotuloReferencia('2026-11')).toBe('novembro de 2026')
    expect(rotuloReferencia('2026-T3')).toBe('3º trimestre de 2026')
    const eventos = linhaDoTempo(estatisticas)
    expect(eventos.map((e) => e.chave)).toEqual(['base', 'cnpj', 'pgfn', 'regimes'])
    expect(eventos[1].texto).toContain('novembro de 2026')
    expect(linhaDoTempo({ ...estatisticas, atualizada_em: null, referencia_regimes: null }).map((e) => e.chave)).toEqual(['cnpj', 'pgfn'])
    // Regimes: o serviço de dados usa "AAAA-MM-DD.hash"; sem data (amostra), sem referência.
    expect(rotuloReferencia('2026-05-14.1a2b3c4d')).toBe('14/05/2026')
    expect(linhaDoTempo({ ...estatisticas, referencia_regimes: '2026-05-14.1a2b3c4d' })[3].texto).toContain('publicação de 14/05/2026')
    const amostra = linhaDoTempo({ ...estatisticas, referencia_regimes: 'amostra' })[3].texto
    expect(amostra).not.toContain('amostra')
  })
})

describe('resultados: filtros aplicados, contatos da pesquisa e busca rápida', () => {
  it('lista os filtros em chips e remove cada um', () => {
    const form = formVazio()
    form.cnaes = [
      { codigo: 'G', descricao: 'Comércio; reparação de veículos automotores e motocicletas', nivel: 'secao' },
      { codigo: '1091102', descricao: 'Padaria', nivel: 'subclasse' }
    ]
    form.ufs = ['CE']
    form.com_celular = true
    form.email_tipo = 'corporativo'
    const chips = chipsDoForm(form)
    expect(chips.map((c) => c.rotulo)).toEqual([
      'Todos de comércio; reparação de veículos automotores e motocicletas',
      '1091-1/02 Padaria',
      'CE',
      'Com celular',
      'E-mail corporativo'
    ])
    const sem = removerChip(form, 'cnae:G')
    expect(sem.cnaes.map((c) => c.codigo)).toEqual(['1091102'])
    expect(removerChip(form, 'email_tipo').email_tipo).toBe('')
    expect(removerChip(form, 'com_celular').com_celular).toBe(false)
    expect(removerChip(form, 'uf:CE').ufs).toEqual([])
    // O original não muda.
    expect(form.cnaes).toHaveLength(2)
  })

  it('monta os cartões de contato com percentual e liga o filtro ao clicar', () => {
    const contagem: Contagem = {
      total: 323,
      total_modo: 'exato',
      parciais: { com_celular: 50, com_email: 120, com_divida: 9, com_fixo: 200, com_email_corporativo: 111, com_email_pessoal: 9 }
    }
    const form = formVazio()
    const cartoes = cartoesContato(contagem, form)
    expect(cartoes.map((c) => c.tipo)).toEqual(['celular', 'fixo', 'email_corporativo', 'email_pessoal', 'divida'])
    expect(cartoes[0].percentual).toBe(15.5)
    expect(alternarCartao(form, 'celular').com_celular).toBe(true)
    expect(alternarCartao(form, 'email_pessoal').email_tipo).toBe('pessoal')
    expect(alternarCartao({ ...form, divida: 'com' }, 'divida').divida).toBe('todos')
    // Serviço antigo (sem tipos de e-mail) e total em teto: cartão de e-mail geral, sem percentual.
    const antigos = cartoesContato({ total: 10000, total_modo: 'teto', parciais: { com_celular: 10, com_email: 20, com_divida: null } }, form)
    expect(antigos.map((c) => c.tipo)).toEqual(['celular', 'email'])
    expect(antigos[0].percentual).toBeNull()
    expect(percentualDe(1, 0)).toBeNull()
  })

  it('a busca rápida vira formulário com segmento, estado e cidades', () => {
    expect(buscaRapidaPronta({ cnaes: [], uf: '', municipios: [] })).toBe(false)
    const form = formDaBuscaRapida({
      cnaes: [{ codigo: '45', descricao: 'Comércio de veículos', nivel: 'divisao' }],
      uf: 'CE',
      municipios: [
        { codigo: 1389, nome: 'Fortaleza', uf: 'CE', empresas: 1 },
        { codigo: 7107, nome: 'São Paulo', uf: 'SP', empresas: 1 }
      ]
    })
    expect(paraFiltros(form)).toEqual({ cnae_prefixos: ['45'], municipios: [1389], ocultar_contador: true })
  })
})

describe('CNAE: seções e divisões como "Todos de …"', () => {
  it('usa o prefixo do catálogo, põe seção e divisão primeiro e manda em cnae_prefixos', () => {
    const opcoes = ordenarOpcoes([
      { codigo: '4530701', descricao: 'Comércio por atacado de peças', nivel: 'subclasse' },
      { codigo: '45', descricao: 'Comércio e reparação de veículos', nivel: 'divisao', prefixo: '45' },
      { codigo: 'secao-g', descricao: 'Seção de comércio; reparação de veículos', nivel: 'secao', prefixo: 'g' }
    ])
    expect(opcoes.map((o) => o.codigo)).toEqual(['G', '45', '4530701'])
    expect(ehTodosDe(opcoes[0])).toBe(true)
    expect(rotuloTodosDe(opcoes[0])).toBe('Todos de comércio; reparação de veículos')
    const form = formVazio()
    form.cnaes = opcoes.slice(0, 2)
    expect(paraFiltros(form).cnae_prefixos).toEqual(['G', '45'])
    expect(nivelPeloCodigo('G')).toBe('secao')
    expect(formatarCnae('G')).toBe('Seção G')
    expect(deFiltros({ cnae_prefixos: ['G'] }).cnaes[0]).toMatchObject({ codigo: 'G', nivel: 'secao' })
  })

  it('o seletor mostra "Todos de …" para seção e divisão', async () => {
    setActivePinia(createPinia())
    chamadas = []
    instalarFetch()
    vi.useFakeTimers()
    responder = (_m, caminho) =>
      caminho.startsWith('/prospeccao/catalogos/cnaes')
        ? {
            itens: [
              { codigo: 'G', descricao: 'Comércio; reparação de veículos', nivel: 'secao', prefixo: 'G' },
              { codigo: '47', descricao: 'Comércio varejista', nivel: 'divisao', prefixo: '47' }
            ]
          }
        : {}
    const wrapper = mount(CnaePicker, { props: { modelValue: [] } })
    const input = wrapper.find('input')
    await input.setValue('comércio')
    await input.trigger('focus')
    await vi.advanceTimersByTimeAsync(300)
    await flushPromises()
    expect(wrapper.text()).toContain('Todos de comércio varejista')
    expect(wrapper.text()).toContain('Seção G')
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })
})

describe('pesquisas recentes', () => {
  beforeEach(() => {
    localStorage.clear()
    chamadas = []
    instalarFetch()
  })
  afterEach(() => vi.unstubAllGlobals())

  it('guarda no navegador sem repetir e avisa o servidor', () => {
    responder = () => ({})
    const contagem: Contagem = { total: 771102, total_modo: 'exato', parciais: null }
    registrarPesquisa(7, { filtros: { ufs: ['CE'] }, ordem: 'relevancia', resumo: 'CE', contagem, acao: 'previa' }, new Date('2026-12-08T09:00:00Z'))
    registrarPesquisa(7, { filtros: { ufs: ['SP'] }, ordem: 'relevancia', resumo: 'SP', contagem: null, acao: 'previa' }, new Date('2026-12-08T09:05:00Z'))
    registrarPesquisa(7, { filtros: { ufs: ['CE'] }, ordem: 'relevancia', resumo: 'CE', contagem, acao: 'lista' }, new Date('2026-12-08T09:10:00Z'))
    const lista = lerLocais(7)
    expect(lista.map((p) => p.resumo)).toEqual(['CE', 'SP'])
    expect(lista[0]).toMatchObject({ total: 771102, acao: 'lista' })
    expect(lerLocais(8)).toEqual([])
    expect(chamadas.filter((c) => c.metodo === 'POST' && c.caminho === '/prospeccao/pesquisas-recentes')).toHaveLength(3)
    expect(juntarPesquisa(lista, lista[1]).map((p) => p.resumo)).toEqual(['SP', 'CE'])
  })

  it('usa as do servidor quando existem e as do navegador quando a rota falha', async () => {
    registrarPesquisa(7, { filtros: { ufs: ['CE'] }, ordem: 'relevancia', resumo: 'CE', contagem: null, acao: 'previa' }, new Date('2026-12-01T09:00:00Z'))
    responder = () => ({ __status: 404, body: { error: 'não encontrado' } })
    expect((await carregarPesquisas(7)).map((p) => p.resumo)).toEqual(['CE'])
    responder = () => ({ itens: [{ id: 3, criado_em: '2026-12-05T10:00:00Z', filtros: { ufs: ['RJ'] }, ordem: 'recentes', resumo: 'RJ', total: 50 }] })
    expect((await carregarPesquisas(7)).map((p) => p.resumo)).toEqual(['RJ', 'CE'])
  })
})

// ===== Telas =====

describe('início e resultados da prospecção', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    login()
    localStorage.clear()
    chamadas = []
    push.mockReset()
    instalarFetch()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  function padrao(extra: (m: string, c: string, corpo: any) => unknown = () => undefined) {
    return (metodo: string, caminho: string, corpo: any) => {
      const e = extra(metodo, caminho, corpo)
      if (e !== undefined) return e
      if (caminho === '/prospeccao') return resumo()
      if (caminho === '/prospeccao/estatisticas') return estatisticas
      if (caminho.startsWith('/prospeccao/catalogos/ufs')) return { itens: [{ uf: 'CE', nome: 'Ceará', empresas: 1 }] }
      if (caminho.startsWith('/prospeccao/catalogos/')) return { itens: [] }
      if (caminho === '/prospeccao/contagem') {
        const f = corpo.filtros
        return {
          total: f.com_celular ? 50 : 323,
          total_modo: 'exato',
          parciais: { com_celular: 50, com_email: 120, com_divida: 9, com_fixo: 200, com_email_corporativo: 111, com_email_pessoal: 9 }
        }
      }
      if (caminho === '/prospeccao/previa') {
        return {
          itens: [
            {
              cnpj: '11222333000181',
              razao_social: 'PADARIA EXEMPLO LTDA',
              nome_fantasia: 'Pão Bom',
              cnae: { codigo: 1091102, descricao: 'Padaria' },
              porte: 'me',
              abertura: '2020-01-10',
              capital: 10000,
              municipio: 'FORTALEZA',
              uf: 'CE',
              pessoa_fisica: false,
              mei: false,
              tem_celular: true,
              tem_telefone: true,
              tem_email: false,
              tem_divida: false,
              socios_qtd: 2,
              qualidade: 60,
              regime: 'lucro_real'
            }
          ]
        }
      }
      if (caminho === '/prospeccao/pesquisas-recentes') return metodo === 'GET' ? { itens: [] } : {}
      return {}
    }
  }

  it('o início mostra os números da base com a variação e a linha do tempo', async () => {
    responder = padrao()
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    const texto = wrapper.text()
    expect(texto).toContain('Que empresas você quer encontrar hoje?')
    expect(wrapper.find('[data-numero="empresas_ativas"]').text()).toContain('28.654.378')
    expect(wrapper.find('[data-numero="empresas_ativas"]').text()).toContain('+1,53%')
    expect(wrapper.find('[data-numero="socios"] .variacao').classes()).toContain('desce')
    expect(wrapper.find('[data-numero="empresas_com_divida"] .variacao').exists()).toBe(false)
    expect(wrapper.find('[data-evento="cnpj"]').text()).toContain('novembro de 2026')
    expect(wrapper.find('[data-evento="pgfn"]').text()).toContain('3º trimestre de 2026')
    expect(texto).toContain('Suas pesquisas aparecem aqui')
  })

  it('sem as estatísticas, cai no total do resumo e nas referências da base', async () => {
    responder = padrao((_m, c) => (c === '/prospeccao/estatisticas' ? { __status: 404, body: { error: 'x' } } : undefined))
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    expect(wrapper.find('[data-numero="empresas_ativas"]').text()).toContain('28.654.378')
    expect(wrapper.find('[data-numero="socios"]').exists()).toBe(false)
    expect(wrapper.find('[data-evento="cnpj"]').exists()).toBe(true)
  })

  it('pesquisa pela busca rápida, mostra os cartões, filtra pelos contatos e guarda a pesquisa', async () => {
    vi.useFakeTimers()
    responder = padrao()
    const wrapper = mount(ProspectingView, { global: { stubs }, attachTo: document.body })
    await flushPromises()

    await wrapper.find('#br-uf').setValue('CE')
    await wrapper.find('.busca-rapida').trigger('submit')
    await flushPromises()
    // A prévia sai na hora; a busca mostra o aviso de consulta só se demorar.
    expect(chamadas.some((c) => c.caminho === '/prospeccao/previa' && c.corpo.filtros.ufs?.[0] === 'CE')).toBe(true)
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()

    const texto = wrapper.text()
    expect(texto).toContain('323 resultados')
    expect(texto).toContain('PADARIA EXEMPLO LTDA')
    expect(texto).toContain('11.222.333/0001-81')
    expect(texto).toContain('Lucro Real')
    expect(texto).toContain('Sem dívida ativa')
    expect(texto).toContain('Contatos desta pesquisa')
    const ficha = wrapper.findAll('a.router-link').find((a) => a.text() === 'Ver ficha')!
    expect(JSON.parse(ficha.attributes('data-to')!)).toEqual({ name: 'prospect-company', params: { cnpj: '11222333000181' } })
    const mapa = wrapper.findAll('a').find((a) => a.text().startsWith('Mapa'))!
    expect(decodeURIComponent(mapa.attributes('href')!)).toContain('Pão Bom, FORTALEZA - CE')

    // Pesquisa guardada depois que a contagem dos mesmos filtros chegou.
    const salvar = chamadas.filter((c) => c.metodo === 'POST' && c.caminho === '/prospeccao/pesquisas-recentes')
    expect(salvar).toHaveLength(1)
    expect(salvar[0].corpo).toMatchObject({ filtros: { ufs: ['CE'] }, total: 323, acao: 'previa' })

    // Cartão "Celular" (15,5% da pesquisa) liga o filtro.
    const celular = wrapper.find('[data-cartao="celular"]')
    expect(celular.text()).toContain('15,5%')
    await celular.trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.filtros).toMatchObject({ ufs: ['CE'], com_celular: true })
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/previa').pop()!.corpo.filtros.com_celular).toBe(true)
    expect(wrapper.text()).toContain('50 resultados')
    expect(wrapper.text()).toContain('Com celular')

    // Tirar o chip desfaz o filtro.
    await wrapper.find('button[aria-label="Remover Com celular"]').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.filtros.com_celular).toBeUndefined()

    // Ordenação refaz a prévia.
    await wrapper.find('#rp-ordem').setValue('recentes')
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/previa').pop()!.corpo.ordem).toBe('recentes')

    // Escolher uma empresa e gerar a lista só com ela.
    await wrapper.findAll('button').find((b) => b.text() === '+ Adicionar à lista')!.trigger('click')
    await wrapper.findAll('button').find((b) => b.text() === 'Gerar lista com as escolhidas')!.trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('1 empresa escolhida')

    // A última pesquisa aparece no início.
    wrapper.unmount()
  })

  it('"Todos os filtros" leva a busca rápida para o formulário completo', async () => {
    responder = padrao()
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    await wrapper.find('#br-uf').setValue('CE')
    await wrapper.findAll('button').find((b) => b.text() === 'Todos os filtros')!.trigger('click')
    await flushPromises()
    const aba = wrapper.findAll('button[role="tab"]').find((b) => b.text() === 'Nova lista')!
    expect(aba.attributes('aria-selected')).toBe('true')
    const ce = wrapper.findAll('button.chip.uf').find((b) => b.text() === 'CE')!
    expect(ce.classes()).toContain('active')
  })

  it('repete a última pesquisa guardada', async () => {
    registrarPesquisa(7, { filtros: { ufs: ['CE'] }, ordem: 'antigas', resumo: 'Ceará antigo', contagem: { total: 771102, total_modo: 'exato', parciais: null }, acao: 'previa' })
    chamadas = []
    responder = padrao()
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    const ultima = wrapper.find('[data-pesquisa="ultima"]')
    expect(ultima.text()).toContain('Ceará antigo')
    expect(ultima.text()).toContain('771.102')
    await ultima.findAll('button').find((b) => b.text() === 'Ver resultados')!.trigger('click')
    await flushPromises()
    const previa = chamadas.filter((c) => c.caminho === '/prospeccao/previa').pop()!
    expect(previa.corpo).toEqual({ filtros: { ufs: ['CE'] }, ordem: 'antigas' })
  })
})

describe('ficha da empresa', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    login()
    chamadas = []
    push.mockReset()
    params = { cnpj: '11222333000181' }
    instalarFetch()
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  it('mostra destaques, cartões, sócios, regimes, dívidas, filiais e fontes; sem enriquecimento, convida a enriquecer', async () => {
    responder = (_m, caminho) => (caminho === '/prospeccao/empresas/11222333000181' ? fichaResposta() : {})
    const wrapper = mount(ProspectCompanyView, { global: { stubs } })
    await flushPromises()
    const texto = wrapper.text()

    expect(texto).toContain('PADARIA EXEMPLO LTDA')
    expect(texto).toContain('11.222.333/0001-81')
    expect(texto).toContain('Ainda não está no CRM nem em listas.')
    expect(wrapper.find('[data-secao="verificados"]').exists()).toBe(false)
    expect(wrapper.find('[data-secao="convite-enriquecer"]').text()).toContain('Gerar lista para enriquecer')

    expect(wrapper.find('[data-secao="contato"]').text()).toContain('(85) 3333-4444')
    expect(wrapper.find('[data-secao="contato"]').text()).toContain('Cadastral')
    expect(wrapper.find('[data-secao="localizacao"]').text()).toContain('60000-000')
    const mapa = wrapper.find('[data-secao="localizacao"] a')
    expect(mapa.attributes('href')).toContain('https://www.google.com/maps/search/?api=1&query=')
    expect(wrapper.find('[data-secao="fiscal"]').text()).toContain('Lucro Presumido')
    expect(wrapper.find('[data-secao="fiscal"]').text()).toContain('excluído em 01/01/2021')
    const financeiro = wrapper.find('[data-secao="financeiro"]').text()
    expect(financeiro).toContain('R$')
    expect(financeiro).toContain('Disponível após enriquecer')
    expect(wrapper.find('[data-secao="socios"]').text()).toContain('41 a 50 anos')
    expect(wrapper.find('[data-secao="socios"]').text()).toContain('***123456**')
    expect(wrapper.find('[data-secao="regimes"]').text()).toContain('2021')
    expect(wrapper.find('[data-secao="regimes"]').text()).toContain('Lucro Presumido')
    expect(wrapper.find('[data-secao="dividas"]').text()).toContain('Nenhuma dívida ativa nos 2 trimestres consultados')
    const filiais = wrapper.find('[data-secao="filiais"]')
    expect(filiais.text()).toContain('matriz')
    expect(filiais.text().replace(/\u00a0/g, ' ')).toContain('R$ 8.448,40')
    const link = filiais.findAll('a.router-link')[0]
    expect(JSON.parse(link.attributes('data-to')!)).toEqual({ name: 'prospect-company', params: { cnpj: '11222333000262' } })
    expect(texto).toContain('Receita Federal (dados abertos do CNPJ)')
    expect(texto).toContain('Consultado em')
  })

  it('com enriquecimento mostra os dados verificados, faturamento e redes; e o que o CRM já tem', async () => {
    responder = (_m, caminho) =>
      caminho.startsWith('/prospeccao/empresas/')
        ? fichaResposta({ enriquecimento: perfil(), crm: { company_id: 9, lead_id: 4, listas: [{ id: 3, nome: 'Padarias CE' }] } })
        : {}
    const wrapper = mount(ProspectCompanyView, { global: { stubs } })
    await flushPromises()
    const verificados = wrapper.find('[data-secao="verificados"]').text()
    expect(verificados).toContain('(85) 98888-7777')
    expect(verificados).toContain('Recomendado')
    expect(verificados).toContain('Instagram')
    expect(wrapper.find('[data-secao="financeiro"]').text()).toContain('R$ 360 mil a R$ 4,8 milhões')
    expect(wrapper.find('[data-secao="financeiro"]').text()).not.toContain('Disponível após enriquecer')
    const crm = wrapper.find('[data-secao="crm"]').text()
    expect(crm).toContain('Já é empresa do CRM')
    expect(crm).toContain('Lead de prospecção')
    expect(crm).toContain('Lista: Padarias CE')
    expect(wrapper.text()).toContain('Who Lead (enriquecimento)')
  })

  it('dívida no histórico vira tabela por trimestre', async () => {
    responder = () =>
      fichaResposta({
        empresa: empresa({
          divida: { total: 84484, inscricoes: 2, em_cobranca: 84484, regular: 0, tipos: ['geral'], ajuizada: false, mais_antiga: null, referencia: '2026-T3' },
          dividas_historico: [
            { referencia: '2026-T2', total: 80000, inscricoes: 2 },
            { referencia: '2026-T3', total: 84484, inscricoes: 2 }
          ]
        })
      })
    const wrapper = mount(ProspectCompanyView, { global: { stubs } })
    await flushPromises()
    const dividas = wrapper.find('[data-secao="dividas"]')
    expect(dividas.text().replace(/\u00a0/g, ' ')).toContain('R$ 84.484,00')
    expect(dividas.findAll('tbody tr').map((r) => r.text())[0]).toContain('3º tri/2026')
    expect(wrapper.text()).toContain('Com dívida ativa')
  })

  it('CNPJ fora da base mostra "não encontrada"', async () => {
    responder = () => ({ __status: 404, body: { error: 'empresa não encontrada' } })
    const wrapper = mount(ProspectCompanyView, { global: { stubs } })
    await flushPromises()
    expect(wrapper.text()).toContain('Empresa não encontrada')
  })

  it('a aba Inteligência mostra as mesmas seções para quem vê a prospecção', async () => {
    responder = (_m, caminho) => (caminho === '/prospeccao/empresas/11222333000181' ? fichaResposta() : {})
    const wrapper = mount(BasePublicaSecoes, { props: { cnpj: '11.222.333/0001-81' }, global: { stubs } })
    await flushPromises()
    expect(wrapper.text()).toContain('Base pública de empresas')
    expect(wrapper.find('[data-secao="regimes"]').exists()).toBe(true)
    expect(wrapper.find('[data-secao="filiais"]').exists()).toBe(true)

    setActivePinia(createPinia())
    login({ 'companies.view': true })
    chamadas = []
    const sem = mount(BasePublicaSecoes, { props: { cnpj: '11.222.333/0001-81' }, global: { stubs } })
    await flushPromises()
    expect(sem.html()).not.toContain('Base pública')
    expect(chamadas).toHaveLength(0)
  })
})
