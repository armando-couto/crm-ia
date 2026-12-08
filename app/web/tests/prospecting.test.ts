// Gerador de listas (10.1): filtros, contagem ao vivo, prévia, segmentos,
// gerar lista, colar CNPJs e os estados da plataforma.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '../src/stores/auth'
import ProspectingView from '../src/views/ProspectingView.vue'
import {
  avisosFormulario,
  dataAnosAtras,
  deFiltros,
  formVazio,
  lerCodigosCnae,
  mesclarCnaes,
  paraFiltros,
  resumoFiltros,
  sugerirNome,
  temErros,
  tetoQuantidade,
  usadosNaLocalizacaoEspecifica,
  usadosNasPreferencias,
  usadosNoPerfil,
  validarFormulario
} from '../src/components/prospeccao/filtros'
import { ORDENS, ordemLabels, temFiltroObrigatorio, type Contagem, type ResumoPlataforma } from '../src/types-prospeccao'

const push = vi.fn()
const replace = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push, replace }),
  useRoute: () => ({ params: {}, query: {} })
}))

const stubs = { RouterLink: { props: ['to'], template: '<a><slot /></a>' } }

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
type Responder = (metodo: string, caminho: string, corpo: any) => unknown
let chamadas: Chamada[] = []
let responder: Responder = () => ({})

/** Resposta de erro com status. */
function erro(status: number, body: unknown) {
  return { __status: status, body }
}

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

function loginGestor(permissoes: Record<string, boolean> = { 'prospecting.view': true, 'prospecting.manage': true }) {
  const auth = useAuthStore()
  auth.user = { id: 1, name: 'Ana Silva', email: 'a@exemplo.com.br', role: 'manager', active: true, created_at: '', updated_at: '' } as any
  auth.permissions = permissoes
}

function resumo(parcial: Partial<ResumoPlataforma> = {}, base: Partial<ResumoPlataforma['base']> = {}): ResumoPlataforma {
  return {
    habilitada: true,
    motivo: '',
    cota: { mes: '2026-11', limite: 5000, usado: 1240, restante: 3760 },
    base: {
      pronta: true,
      amostra: false,
      referencia_cnpj: '2026-11',
      referencia_pgfn: '2026-T3',
      versao: 'v1',
      empresas: 28700000,
      carga: { estado: 'ociosa', percentual: 0, etapa: '', erro: '' },
      ...base
    },
    ...parcial
  }
}

const contagemCE: Contagem = { total: 12480, total_modo: 'exato', parciais: { com_celular: 7910, com_email: 4120, com_divida: null } }

function respostasPadrao(r: ResumoPlataforma, extra: Responder = () => undefined): Responder {
  return (metodo, caminho, corpo) => {
    const e = extra(metodo, caminho, corpo)
    if (e !== undefined) return e
    if (caminho === '/prospeccao') return r
    if (caminho.startsWith('/prospeccao/catalogos/ufs')) return { itens: [{ uf: 'CE', nome: 'Ceará', empresas: 400000 }, { uf: 'SP', nome: 'São Paulo', empresas: 6000000 }] }
    if (caminho.startsWith('/prospeccao/catalogos/')) return { itens: [] }
    if (caminho === '/prospeccao/contagem') return contagemCE
    if (caminho.startsWith('/prospeccao/segmentos')) return []
    if (caminho.startsWith('/prospeccao/listas')) return { data: [], pagination: { page: 1, per_page: 25, total: 0 } }
    return {}
  }
}

function botaoUf(wrapper: ReturnType<typeof mount>, uf: string) {
  return wrapper.findAll('button.chip.uf').find((b) => b.text() === uf)!
}

/** Botão do gerador (fora da busca rápida do início, que também tem "Gerar lista"). */
function botao(wrapper: ReturnType<typeof mount>, texto: string) {
  return wrapper.findAll('button').find((b) => b.text().trim() === texto && !b.element.closest('.busca-rapida'))!
}

/** Cabeçalho de um trecho recolhível ("Localização específica"). */
function secao(wrapper: ReturnType<typeof mount>, titulo: string) {
  return wrapper.findAll('button.secao-head').find((b) => b.find('.titulo').text() === titulo)!
}

function noBody<T extends Element = HTMLElement>(seletor: string): T | null {
  return document.body.querySelector<T>(seletor)
}

function botaoNoBody(texto: string): HTMLButtonElement | undefined {
  return [...document.body.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent?.trim() === texto)
}

describe('filtros do formulário', () => {
  it('converte o formulário em Filtros só com o que filtra', () => {
    const form = formVazio()
    expect(paraFiltros(form)).toEqual({ ocultar_contador: true })

    form.cnaes = [
      { codigo: '5611201', descricao: 'Restaurantes', nivel: 'subclasse' },
      { codigo: '47', descricao: 'Comércio varejista', nivel: 'divisao' }
    ]
    form.ufs = ['CE', 'SP']
    form.municipios = [{ codigo: 1389, nome: 'Fortaleza', uf: 'CE', empresas: 1 }]
    form.bairros = ['ALDEOTA']
    form.mei = 'sim' // sem incluir_pf não vai (422 no serviço)
    form.nome = 'ab' // menos de 3 letras não vai
    form.capital_min = 0
    const f = paraFiltros(form)
    expect(f.cnaes).toEqual([5611201])
    expect(f.cnae_prefixos).toEqual(['47'])
    // Com cidade, a busca vale só para ela.
    expect(f.municipios).toEqual([1389])
    expect(f.ufs).toBeUndefined()
    expect(f.bairros).toEqual(['ALDEOTA'])
    expect(f.mei).toBeUndefined()
    expect(f.nome).toBeUndefined()
    expect(f.capital_min).toBeUndefined()

    form.incluir_pf = true
    expect(paraFiltros(form)).toMatchObject({ mei: 'sim', incluir_pf: true })
  })

  it('bairro e CEP só valem com cidade ou CNAE', () => {
    const form = formVazio()
    form.ufs = ['CE']
    form.ceps = ['60160']
    expect(paraFiltros(form).ceps).toBeUndefined()
    form.cnaes = [{ codigo: '56', descricao: '', nivel: 'divisao' }]
    expect(paraFiltros(form).ceps).toEqual(['60160'])
  })

  it('reconstrói o formulário de um segmento salvo com os rótulos do catálogo', () => {
    const form = deFiltros(
      { cnaes: [5611201], cnae_prefixos: ['47'], municipios: [1389, 7107], abertura_ultimos_dias: 90, portes: ['me'] },
      'recentes',
      { cnaes: [{ codigo: '5611201', descricao: 'Restaurantes', nivel: 'subclasse' }], municipios: [{ codigo: 1389, nome: 'Fortaleza', uf: 'CE', empresas: 10 }] }
    )
    expect(form.ordem).toBe('recentes')
    expect(form.cnaes.map((c) => [c.codigo, c.nivel, c.descricao])).toEqual([
      ['47', 'divisao', ''],
      ['5611201', 'subclasse', 'Restaurantes']
    ])
    expect(form.municipios[0].nome).toBe('Fortaleza')
    // Sem rótulo, o chip fica com o código.
    expect(form.municipios[1].nome).toBe('Cidade 7107')
    expect(form.ufs).toEqual(['CE'])
    expect(form.abertura_modo).toBe('dias')
    expect(usadosNoPerfil(form)).toBe(2)
    expect(paraFiltros(form)).toMatchObject({ cnaes: [5611201], cnae_prefixos: ['47'], municipios: [1389, 7107], abertura_ultimos_dias: 90 })
  })

  it('limita a quantidade ao total exato e à cota; sem total exato avisa que pode sair menor', () => {
    const cota = { mes: '2026-11', limite: 5000, usado: 1240, restante: 3760 }
    expect(tetoQuantidade({ total: 800, total_modo: 'exato', parciais: null }, cota)).toEqual({ maximo: 800, podeSairMenor: false })
    expect(tetoQuantidade({ total: 10000, total_modo: 'teto', parciais: null }, cota)).toEqual({ maximo: 3760, podeSairMenor: true })
    expect(tetoQuantidade({ total: 90000, total_modo: 'exato', parciais: null }, { ...cota, restante: 50000 }).maximo).toBe(20000)
    expect(tetoQuantidade(contagemCE, { ...cota, restante: 0 }).maximo).toBe(0)
  })

  it('sugere nome e resume os filtros', () => {
    const form = formVazio()
    form.cnaes = [{ codigo: '5611201', descricao: 'Restaurantes', nivel: 'subclasse' }]
    form.municipios = [{ codigo: 1389, nome: 'Fortaleza', uf: 'CE', empresas: 1 }]
    expect(sugerirNome(form)).toBe('Restaurantes · Fortaleza/CE')
    expect(resumoFiltros({ ufs: ['CE'], cnaes: [5611201], com_celular: true })).toBe('CNAE 5611-2/01 · CE · com celular')
    expect(resumoFiltros({ raio_km: 50, raio_municipio: 1389, regimes: ['lucro_real', 'lucro_presumido'], socio_nome: 'MARIA', email_tipo: 'corporativo' })).toBe(
      'raio de 50 km · Lucro Real ou Lucro Presumido · sócio "MARIA" · e-mail corporativo'
    )
    form.raio_km = 50
    expect(sugerirNome(form)).toBe('Restaurantes · Fortaleza/CE + 50 km')
  })
})

describe('filtros novos (pesquisa por filtros)', () => {
  const fortaleza = { codigo: 1389, nome: 'Fortaleza', uf: 'CE', empresas: 1 }
  const caucaia = { codigo: 1373, nome: 'Caucaia', uf: 'CE', empresas: 1 }

  it('manda regime, rua, número, habitantes, fixo, tipo de e-mail e sócio só quando filtram', () => {
    const form = formVazio()
    form.ufs = ['CE']
    form.regimes = ['lucro_real', 'simples']
    form.logradouro = '  Av. Santos Dumont '
    form.numero = '1500'
    form.habitantes_min = 100000
    form.habitantes_max = 0
    form.com_fixo = true
    form.email_tipo = 'pessoal'
    form.socio_nome = ' Maria '
    const f = paraFiltros(form)
    // Regimes na ordem do contrato.
    expect(f.regimes).toEqual(['simples', 'lucro_real'])
    expect(f.logradouro).toBe('Av. Santos Dumont')
    expect(f.numero).toBe('1500')
    expect(f.habitantes_min).toBe(100000)
    expect(f.habitantes_max).toBeUndefined()
    expect(f).toMatchObject({ com_fixo: true, email_tipo: 'pessoal', socio_nome: 'Maria' })

    // Número sem rua e sócio curto não vão.
    form.logradouro = ''
    form.socio_nome = 'Ma'
    const g = paraFiltros(form)
    expect(g.numero).toBeUndefined()
    expect(g.socio_nome).toBeUndefined()
  })

  it('raio com uma cidade vira centro e dispensa UF e cidades; com duas cidades não vale', () => {
    const form = formVazio()
    form.ufs = ['CE']
    form.municipios = [fortaleza]
    form.raio_km = 50
    form.bairros = ['ALDEOTA']
    const f = paraFiltros(form)
    expect(f).toMatchObject({ raio_km: 50, raio_municipio: 1389 })
    expect(f.municipios).toBeUndefined()
    expect(f.ufs).toBeUndefined()
    // O raio delimita o lugar: bairro (conferido na ficha) também vale.
    expect(f.bairros).toEqual(['ALDEOTA'])
    expect(temFiltroObrigatorio(f)).toBe(true)

    form.municipios = [fortaleza, caucaia]
    const g = paraFiltros(form)
    expect(g.raio_km).toBeUndefined()
    expect(g.municipios).toEqual([1389, 1373])
    expect(validarFormulario(form).raio).toContain('exatamente uma cidade')
  })

  it('CNPJs informados levam só a lista (e a inclusão de pessoa física)', () => {
    const form = formVazio()
    form.ufs = ['CE']
    form.regimes = ['simples']
    form.cnpjs_texto = '11.222.333/0001-81\nxx\n11222333000181'
    form.incluir_pf = true
    expect(paraFiltros(form)).toEqual({ cnpjs: ['11222333000181'], incluir_pf: true })
  })

  it('valida faixas, datas, raio e número como o contrato', () => {
    const form = formVazio()
    expect(validarFormulario(form)).toEqual({})
    form.capital_min = 50000
    form.capital_max = 1000
    form.divida_min = 10
    form.divida_max = 5
    form.habitantes_min = -1
    form.abertura_modo = 'intervalo'
    form.abertura_de = '2024-05-01'
    form.abertura_ate = '2020-01-01'
    form.raio_km = 301
    form.municipios = [fortaleza]
    form.numero = '10'
    const erros = validarFormulario(form)
    expect(erros.capital).toBe('O mínimo é maior que o máximo.')
    expect(erros.divida).toBe('O mínimo é maior que o máximo.')
    expect(erros.habitantes).toBe('Use valores positivos.')
    expect(erros.abertura).toBe('A data inicial é depois da final.')
    expect(erros.raio).toBe('O raio vai de 1 a 300 km.')
    expect(erros.numero).toBe('Informe a rua para filtrar pelo número.')
    expect(temErros(erros)).toBe(true)

    // Sem dívida, a faixa da dívida não importa.
    form.divida = 'sem'
    expect(validarFormulario(form).divida).toBeUndefined()

    // Nome e sócio curtos só avisam: não impedem a contagem.
    const curto = formVazio()
    curto.ufs = ['CE']
    curto.nome = 'ab'
    curto.socio_nome = 'x'
    expect(temErros(validarFormulario(curto))).toBe(false)
    const avisos = avisosFormulario(curto)
    expect(avisos.nome).toBeTruthy()
    expect(avisos.socio_nome).toBeTruthy()
    // Nome com só a UF: o serviço exige cidade ou CNAE (422).
    curto.nome = 'Padaria'
    expect(validarFormulario(curto).nome).toContain('escolha também uma cidade')
    curto.cnaes = [{ codigo: '1091102', descricao: 'Padaria', nivel: 'subclasse' }]
    expect(validarFormulario(curto).nome).toBeUndefined()

    // Sócio e rua seguem a mesma regra do nome (cidade, raio ou CNAE).
    const soUF = formVazio()
    soUF.ufs = ['CE']
    soUF.socio_nome = 'Maria'
    soUF.logradouro = 'Av. Beira Mar'
    const errosUF = validarFormulario(soUF)
    expect(errosUF.socio_nome).toContain('cidade')
    expect(errosUF.logradouro).toContain('cidade')
    soUF.municipios = [fortaleza]
    soUF.raio_km = 30
    expect(validarFormulario(soUF)).toEqual({})
    expect(paraFiltros(soUF)).toMatchObject({ raio_municipio: 1389, socio_nome: 'Maria', logradouro: 'Av. Beira Mar' })

    // Rua curta (como o serviço conta: sem espaços) só avisa e não vai.
    soUF.logradouro = 'r a'
    soUF.numero = '10'
    expect(avisosFormulario(soUF).logradouro).toBeTruthy()
    expect(paraFiltros(soUF).logradouro).toBeUndefined()
    expect(paraFiltros(soUF).numero).toBeUndefined()

    const muitos = formVazio()
    muitos.cnpjs_texto = Array.from({ length: 5001 }, (_, i) => String(i).padStart(12, '0')).join('\n')
    // Os gerados não têm dígito válido: nenhum conta, sem erro.
    expect(validarFormulario(muitos).cnpjs).toBeUndefined()
  })

  it('reconstrói os filtros novos e converte o "simples" de segmentos antigos', () => {
    const form = deFiltros(
      {
        raio_km: 25,
        raio_municipio: 1389,
        regimes: ['imune_isenta'],
        logradouro: 'RUA DAS FLORES',
        numero: '10',
        habitantes_min: 20000,
        habitantes_max: 100000,
        com_fixo: true,
        email_tipo: 'corporativo',
        socio_nome: 'MARIA',
        nome: 'PADARIA'
      },
      'capital_asc',
      { municipios: [fortaleza] }
    )
    expect(form.municipios).toEqual([fortaleza])
    expect(form.raio_km).toBe(25)
    expect(form.ordem).toBe('capital_asc')
    expect(usadosNaLocalizacaoEspecifica(form)).toBe(3)
    expect(paraFiltros(form)).toEqual({
      raio_km: 25,
      raio_municipio: 1389,
      regimes: ['imune_isenta'],
      logradouro: 'RUA DAS FLORES',
      numero: '10',
      habitantes_min: 20000,
      habitantes_max: 100000,
      com_fixo: true,
      email_tipo: 'corporativo',
      socio_nome: 'MARIA',
      nome: 'PADARIA'
    })

    expect(deFiltros({ ufs: ['CE'], simples: 'sim' }).regimes).toEqual(['simples'])
    expect(deFiltros({ ufs: ['CE'], simples: 'nao' }).regimes).toEqual(['excluido_simples', 'fora_simples'])
    expect(deFiltros({ cnpjs: ['11222333000181'] }).cnpjs_texto).toBe('11222333000181')
    // Fixo, tipo de e-mail, regime e ordem (o segmento não oculta contador).
    expect(usadosNasPreferencias(form)).toBe(4)
  })

  it('lê códigos de CNAE colados em qualquer formato e junta sem repetir', () => {
    const lidos = lerCodigosCnae('5611-2/01 - Restaurantes e similares\n56.11-2, 47; 4711302 111301 12345678 5611201')
    expect(lidos.codigos).toEqual(['5611201', '56112', '47', '4711302', '0111301'])
    expect(lidos.invalidos).toEqual(['12345678'])

    const atuais = [
      { codigo: '4711302', descricao: 'Supermercados', nivel: 'subclasse' as const },
      { codigo: '56', descricao: 'Alimentação', nivel: 'divisao' as const }
    ]
    const { lista, ignorados } = mesclarCnaes(atuais, [
      { codigo: '5611201', descricao: 'Restaurantes', nivel: 'subclasse' },
      { codigo: '47', descricao: 'Comércio varejista', nivel: 'divisao' },
      { codigo: '1091102', descricao: 'Padaria', nivel: 'subclasse' }
    ])
    // 5611201 já está em 56; 47 inteira dispensa o 4711302.
    expect(ignorados.map((c) => c.codigo)).toEqual(['5611201'])
    expect(lista.map((c) => c.codigo)).toEqual(['56', '47', '1091102'])
  })

  it('oferece todas as ordens com os rótulos da tela', () => {
    expect(ORDENS.map((o) => ordemLabels[o])).toEqual([
      'Melhores contatos',
      'Mais recentes',
      'Mais antigas',
      'Maior capital',
      'Menor capital',
      'Município',
      'Maiores dívidas',
      'Razão social A-Z',
      'Aleatória'
    ])
  })

  it('calcula a data de "há mais de N anos"', () => {
    expect(dataAnosAtras(5, new Date(2026, 11, 8))).toBe('2021-12-08')
  })
})

describe('tela Gerar listas', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    loginGestor()
    chamadas = []
    push.mockReset()
    instalarFetch()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  it('mostra cota, referência da base e pede um filtro obrigatório antes de contar', async () => {
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    expect(wrapper.text()).toContain('1.240 de 5.000 leads usados em novembro')
    expect(wrapper.text()).toContain('Receita 2026-11 · PGFN 2026-T3')
    expect(wrapper.text()).toContain('Escolha um segmento (CNAE) ou um lugar (UF ou cidade)')
    expect(wrapper.text()).toContain('Nova lista')
    expect(wrapper.text()).toContain('Listas de prospecção')
    expect(wrapper.text()).toContain('Segmentos salvos')
    expect(chamadas.some((c) => c.caminho === '/prospeccao/contagem')).toBe(false)
    expect(botao(wrapper, 'Ver prévia').attributes('disabled')).toBeDefined()
    expect(botao(wrapper, 'Gerar lista').attributes('disabled')).toBeDefined()
    expect(botao(wrapper, 'Salvar segmento').attributes('disabled')).toBeDefined()
    // Blocos 3 e 4 começam recolhidos; bloco 4 tem "ocultar contador" ligado por padrão.
    expect(wrapper.text()).toContain('1 em uso')
    expect(wrapper.find('#ff-ordem').exists()).toBe(false)
  })

  it('conta ao vivo 400 ms depois da última alteração e mostra as parciais', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(399)
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem')).toHaveLength(0)
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()

    const contagens = chamadas.filter((c) => c.caminho === '/prospeccao/contagem')
    expect(contagens).toHaveLength(1)
    expect(contagens[0].corpo).toEqual({ filtros: { ufs: ['CE'], ocultar_contador: true } })
    const rodape = wrapper.find('.rodape-contagem').text()
    expect(rodape).toContain('12.480 empresas')
    expect(rodape).toContain('7.910 com celular')
    expect(rodape).toContain('4.120 com e-mail')
    // Parcial nula é omitida.
    expect(rodape).not.toContain('dívida')
    expect(botao(wrapper, 'Gerar lista').attributes('disabled')).toBeUndefined()
  })

  it('descarta a resposta atrasada da contagem', async () => {
    vi.useFakeTimers()
    const pendentes: { corpo: any; resolver: (v: unknown) => void }[] = []
    responder = respostasPadrao(resumo(), (_m, caminho, corpo) => {
      if (caminho === '/prospeccao/contagem') return new Promise((resolver) => pendentes.push({ corpo, resolver }))
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await botaoUf(wrapper, 'SP').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    expect(pendentes).toHaveLength(2)
    expect(pendentes[1].corpo.filtros.ufs).toEqual(['CE', 'SP'])

    pendentes[1].resolver({ total: 10000, total_modo: 'teto', total_limite_superior: 48200, parciais: null })
    await flushPromises()
    pendentes[0].resolver({ total: 900, total_modo: 'exato', parciais: null })
    await flushPromises()

    const rodape = wrapper.find('.rodape-contagem').text()
    expect(rodape).toContain('mais de 10.000, até 48.200 empresas')
    expect(rodape).not.toContain('900')
  })

  it('gera a lista com nome, quantidade limitada e exclusões, e abre o detalhe', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo(), (metodo, caminho) => {
      if (metodo === 'POST' && caminho === '/prospeccao/listas') return { lista: { id: 42, nome: 'CE' }, job: { id: 7, status: 'pendente' } }
      if (caminho === '/prospeccao/contagem') return { total: 800, total_modo: 'exato', parciais: null }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs }, attachTo: document.body })
    await flushPromises()
    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()

    await botao(wrapper, 'Gerar lista').trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('Esta lista usa')
    expect(document.body.textContent).toContain('dos seus')
    expect(document.body.textContent).toContain('3.760')
    const quantidade = noBody<HTMLInputElement>('#gl-quantidade')!
    expect(quantidade.max).toBe('800')
    quantidade.value = '300'
    quantidade.dispatchEvent(new Event('input'))
    const pularCrm = [...document.body.querySelectorAll<HTMLInputElement>('.exclusoes input')][1]
    pularCrm.checked = false
    pularCrm.dispatchEvent(new Event('change'))
    await flushPromises()
    noBody<HTMLFormElement>('#form-gerar-lista')!.dispatchEvent(new Event('submit'))
    await flushPromises()

    const criar = chamadas.find((c) => c.metodo === 'POST' && c.caminho === '/prospeccao/listas')!
    expect(criar.corpo).toMatchObject({
      nome: 'CE',
      origem: 'base',
      filtros: { ufs: ['CE'], ocultar_contador: true },
      ordem: 'relevancia',
      quantidade: 300,
      excluir_no_crm: true,
      excluir_em_listas: false
    })
    expect(push).toHaveBeenCalledWith({ name: 'prospect-list', params: { id: '42' } })
    wrapper.unmount()
  })

  it('mostra a prévia sem contatos e avisa quando a ordem pedida não foi aplicada', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo(), (_m, caminho) => {
      if (caminho === '/prospeccao/previa') {
        return {
          ordem_aplicada: 'relevancia',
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
              tem_divida: true,
              socios_qtd: 2,
              qualidade: 60,
              regime: 'lucro_presumido'
            }
          ]
        }
      }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs }, attachTo: document.body })
    await flushPromises()
    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()

    // Escolhe outra ordem no bloco 4 e abre a prévia.
    await wrapper.findAll('button.bloco-head')[1].trigger('click')
    await wrapper.find('#ff-ordem').setValue('recentes')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    await botao(wrapper, 'Ver prévia').trigger('click')
    await flushPromises()

    const previa = chamadas.find((c) => c.caminho === '/prospeccao/previa')!
    expect(previa.corpo.ordem).toBe('recentes')
    const texto = document.body.textContent ?? ''
    expect(texto).toContain('Pão Bom')
    expect(texto).toContain('11.222.333/0001-81')
    expect(texto).toContain('Muitas empresas para esta ordenação; mostrando os melhores contatos')
    expect(texto).toContain('Lucro Presumido')
    wrapper.unmount()
  })

  it('importa uma lista de CNAEs colada, conferindo no catálogo', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo(), (_m, caminho) => {
      if (caminho.startsWith('/prospeccao/catalogos/cnaes?codigos='))
        return { itens: [{ codigo: '5611201', descricao: 'Restaurantes e similares', nivel: 'subclasse' }, { codigo: '47', descricao: 'Comércio varejista', nivel: 'divisao' }] }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    await botao(wrapper, 'Importar lista de CNAEs').trigger('click')
    await wrapper.find('#ic-texto').setValue('5611-2/01\n47\n9999-9/99')
    expect(wrapper.text()).toContain('3 códigos')
    await botao(wrapper, 'Incluir atividades').trigger('click')
    await flushPromises()

    expect(chamadas.some((c) => c.caminho === '/prospeccao/catalogos/cnaes?codigos=5611201,47,9999999')).toBe(true)
    expect(wrapper.text()).toContain('Restaurantes e similares')
    expect(wrapper.text()).toContain('2 atividades incluídas')
    expect(wrapper.text()).toContain('não encontrado: 9999-9/99')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    const contagem = chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!
    expect(contagem.corpo.filtros).toMatchObject({ cnaes: [5611201], cnae_prefixos: ['47'] })
  })

  it('"usar meu local" marca a UF e a cidade mais próxima, e o raio usa a cidade como centro', async () => {
    vi.useFakeTimers()
    const getCurrentPosition = vi.fn((ok: PositionCallback) =>
      ok({ coords: { latitude: -3.731862, longitude: -38.526669 } } as GeolocationPosition)
    )
    Object.defineProperty(navigator, 'geolocation', { value: { getCurrentPosition }, configurable: true })
    responder = respostasPadrao(resumo(), (_m, caminho) => {
      if (caminho.startsWith('/prospeccao/municipios/proximo')) return { codigo: 1389, nome: 'Fortaleza', uf: 'CE', distancia_km: 3.2 }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    await botao(wrapper, '⌖ Usar meu local').trigger('click')
    await flushPromises()
    expect(chamadas.some((c) => c.caminho === '/prospeccao/municipios/proximo?lat=-3.732&lon=-38.527')).toBe(true)
    expect(wrapper.text()).toContain('Fortaleza/CE escolhida (a 3 km)')
    expect(botaoUf(wrapper, 'CE').classes()).toContain('active')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.filtros).toMatchObject({ municipios: [1389] })

    // Raio de 50 km em volta de Fortaleza.
    await secao(wrapper, 'Localização específica').trigger('click')
    expect(wrapper.text()).toContain('Centro: Fortaleza/CE')
    await botao(wrapper, '50 km').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    const corpo = chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo
    expect(corpo.filtros).toEqual({ raio_km: 50, raio_municipio: 1389, ocultar_contador: true })
    expect(wrapper.text()).toContain('Raio de 50 km em volta de Fortaleza/CE')
    delete (navigator as any).geolocation
  })

  it('sem permissão de localização explica o que fazer', async () => {
    const getCurrentPosition = vi.fn((_ok: PositionCallback, falha: PositionErrorCallback) => falha({ code: 1 } as GeolocationPositionError))
    Object.defineProperty(navigator, 'geolocation', { value: { getCurrentPosition }, configurable: true })
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    await botao(wrapper, '⌖ Usar meu local').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('não deu permissão de localização')
    expect(chamadas.some((c) => c.caminho.startsWith('/prospeccao/municipios/proximo'))).toBe(false)
    delete (navigator as any).geolocation
  })

  it('filtro inválido mostra o erro no campo e não conta', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    const antes = chamadas.filter((c) => c.caminho === '/prospeccao/contagem').length

    await wrapper.findAll('button.bloco-head')[0].trigger('click')
    expect(wrapper.text()).toContain('Faturamento e equipe')
    expect(wrapper.text()).toContain('após o enriquecimento')
    await wrapper.find('#ff-cap-min').setValue('50000')
    await wrapper.find('#ff-cap-max').setValue('1000')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(wrapper.text()).toContain('O mínimo é maior que o máximo.')
    expect(wrapper.find('.rodape-contagem').text()).toContain('Corrija os filtros destacados')
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem')).toHaveLength(antes)
    expect(botao(wrapper, 'Gerar lista').attributes('disabled')).toBeDefined()

    await wrapper.find('#ff-cap-max').setValue('')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.filtros).toMatchObject({ ufs: ['CE'], capital_min: 50000 })
  })

  it('preferências: regime, contato, tipo de e-mail e todas as ordens vão para a contagem', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    await botaoUf(wrapper, 'CE').trigger('click')
    await wrapper.findAll('button.bloco-head')[1].trigger('click')

    const regimes = wrapper.findAll('[aria-label="Regime tributário"] button').map((b) => b.text())
    expect(regimes).toEqual([
      'Simples Nacional',
      'Excluído do Simples',
      'Fora do Simples',
      'Lucro Real',
      'Lucro Presumido',
      'Lucro Arbitrado',
      'Imunes/Isentas'
    ])
    await botao(wrapper, 'Lucro Presumido').trigger('click')
    await botao(wrapper, 'Excluído do Simples').trigger('click')
    await botao(wrapper, 'Corporativo').trigger('click')
    const fixo = wrapper.findAll('.contatos input')[2]
    await fixo.setValue(true)
    const opcoes = wrapper.findAll('#ff-ordem option').map((o) => o.text())
    expect(opcoes).toContain('Menor capital')
    expect(opcoes).toContain('Razão social A-Z')
    expect(opcoes).toContain('Município')
    await wrapper.find('#ff-ordem').setValue('razao')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()

    const filtros = chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.filtros
    expect(filtros).toEqual({
      ufs: ['CE'],
      regimes: ['excluido_simples', 'lucro_presumido'],
      com_fixo: true,
      email_tipo: 'corporativo',
      ocultar_contador: true
    })
    // Regime, fixo, tipo de e-mail, ocultar contador (padrão) e ordem.
    expect(wrapper.text()).toContain('5 em uso')
  })

  it('CNPJs em "Pesquisar empresa específica" geram lista de origem cnpjs', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo(), (metodo, caminho) => {
      if (metodo === 'POST' && caminho === '/prospeccao/listas') return { lista: { id: 11, nome: 'Clientes' }, job: { id: 2 } }
      if (caminho === '/prospeccao/contagem') return { total: 1, total_modo: 'exato', parciais: null }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs }, attachTo: document.body })
    await flushPromises()
    await secao(wrapper, 'Pesquisar empresa específica').trigger('click')
    await wrapper.find('#ff-cnpjs').setValue('11.222.333/0001-81\n123')
    expect(wrapper.text()).toContain('1 válidos, 1 inválidos')
    expect(wrapper.text()).toContain('os demais filtros não se aplicam')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.filtros).toEqual({ cnpjs: ['11222333000181'] })

    await botao(wrapper, 'Gerar lista').trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('Lista com os 1 CNPJs informados')
    expect(noBody('#gl-quantidade')).toBeNull()
    noBody<HTMLFormElement>('#form-gerar-lista')!.dispatchEvent(new Event('submit'))
    await flushPromises()
    const criar = chamadas.find((c) => c.metodo === 'POST' && c.caminho === '/prospeccao/listas')!
    expect(criar.corpo).toMatchObject({ nome: '1 CNPJ informado', origem: 'cnpjs', filtros: { cnpjs: ['11222333000181'] }, quantidade: 1 })
    wrapper.unmount()
  })

  it('carrega um segmento salvo com os rótulos e conta com segmento_id', async () => {
    vi.useFakeTimers()
    const segmento = {
      id: 5,
      nome: 'Restaurantes de Fortaleza',
      filtros: { cnaes: [5611201], municipios: [1389] },
      ordem: 'relevancia',
      compartilhado: true,
      ultima_contagem: 1200,
      ultima_contagem_em: '2026-11-01T10:00:00Z',
      criado_por: 1,
      criado_por_nome: 'Ana Silva',
      criado_em: '',
      atualizado_em: ''
    }
    responder = respostasPadrao(resumo(), (_m, caminho) => {
      if (caminho === '/prospeccao/segmentos') return [segmento]
      if (caminho.startsWith('/prospeccao/catalogos/cnaes?codigos=')) return { itens: [{ codigo: '5611201', descricao: 'Restaurantes e similares', nivel: 'subclasse' }] }
      if (caminho.startsWith('/prospeccao/catalogos/municipios?codigos=')) return { itens: [{ codigo: 1389, nome: 'Fortaleza', uf: 'CE', empresas: 10 }] }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    await botao(wrapper, 'Segmentos salvos').trigger('click')
    expect(wrapper.text()).toContain('Restaurantes de Fortaleza')
    expect(wrapper.text()).toContain('1.200')
    await botao(wrapper, 'Usar').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()

    expect(chamadas.some((c) => c.caminho === '/prospeccao/catalogos/cnaes?codigos=5611201')).toBe(true)
    expect(wrapper.text()).toContain('Restaurantes e similares')
    expect(wrapper.text()).toContain('Fortaleza/CE')
    expect(wrapper.text()).toContain('Segmento: Restaurantes de Fortaleza')
    const contagem = chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!
    expect(contagem.corpo.segmento_id).toBe(5)
    expect(contagem.corpo.filtros).toMatchObject({ cnaes: [5611201], municipios: [1389] })

    // Mexer no filtro deixa de atualizar o segmento (desmarcar o CE tira Fortaleza).
    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao/contagem').pop()!.corpo.segmento_id).toBeUndefined()
    expect(wrapper.text()).toContain('(filtros alterados)')
  })

  it('MEI = sim liga a inclusão de pessoa física, com o aviso da LGPD', async () => {
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    // MEI e pessoa física ficam no bloco 4 (Preferências).
    await wrapper.findAll('button.bloco-head')[1].trigger('click')
    expect(wrapper.text()).toContain('a LGPD se aplica ao contato')
    await wrapper.find('#ff-mei').setValue('sim')
    await flushPromises()
    const pf = wrapper.find('.chave.pf input').element as HTMLInputElement
    expect(pf.checked).toBe(true)
  })

  it('cola CNPJs, mostra válidos, inválidos e repetidos e cria lista de origem cnpjs', async () => {
    responder = respostasPadrao(resumo(), (metodo, caminho) => {
      if (metodo === 'POST' && caminho === '/prospeccao/listas') return { lista: { id: 9, nome: 'Feira' }, job: { id: 1 } }
      return undefined
    })
    const wrapper = mount(ProspectingView, { global: { stubs }, attachTo: document.body })
    await flushPromises()
    await botao(wrapper, 'Colar CNPJs').trigger('click')
    await flushPromises()

    const texto = noBody<HTMLTextAreaElement>('#cc-texto')!
    texto.value = '11.222.333/0001-81\n11222333000181\n12345678000100'
    texto.dispatchEvent(new Event('input'))
    const nome = noBody<HTMLInputElement>('#cc-nome')!
    nome.value = 'Feira'
    nome.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(document.body.textContent).toContain('1 válidos, 1 inválidos, 1 repetidos')

    noBody<HTMLFormElement>('#form-colar-cnpjs')!.dispatchEvent(new Event('submit'))
    await flushPromises()
    const criar = chamadas.find((c) => c.metodo === 'POST' && c.caminho === '/prospeccao/listas')!
    expect(criar.corpo).toMatchObject({ nome: 'Feira', origem: 'cnpjs', filtros: { cnpjs: ['11222333000181'] }, quantidade: 1 })
    expect(push).toHaveBeenCalledWith({ name: 'prospect-list', params: { id: '9' } })
    wrapper.unmount()
  })

  it('com a plataforma desabilitada mostra só o motivo', async () => {
    responder = respostasPadrao(resumo({ habilitada: false, motivo: 'seu plano não inclui prospecção' }))
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    expect(wrapper.text()).toContain('seu plano não inclui prospecção')
    expect(wrapper.text()).not.toContain('Segmentos salvos')
    expect(wrapper.find('.filtros').exists()).toBe(false)
  })

  it('com a base em carga desabilita o formulário e confere de novo a cada 30 s', async () => {
    vi.useFakeTimers()
    let r = resumo({}, { pronta: false, carga: { estado: 'baixando', percentual: 37, etapa: 'Estabelecimentos3', erro: '' } })
    responder = (m, c, corpo) => respostasPadrao(r)(m, c, corpo)
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()

    expect(wrapper.text()).toContain('Base em carga, 37%')
    expect((wrapper.find('fieldset.filtros').element as HTMLFieldSetElement).disabled).toBe(true)
    expect(chamadas.filter((c) => c.caminho === '/prospeccao')).toHaveLength(1)

    r = resumo()
    await vi.advanceTimersByTimeAsync(30000)
    await flushPromises()
    expect(chamadas.filter((c) => c.caminho === '/prospeccao')).toHaveLength(2)
    expect(wrapper.text()).not.toContain('Base em carga')
    expect((wrapper.find('fieldset.filtros').element as HTMLFieldSetElement).disabled).toBe(false)
  })

  it('base pronta em atualização só avisa; base de demonstração mostra a faixa', async () => {
    responder = respostasPadrao(resumo({}, { amostra: true, carga: { estado: 'baixando', percentual: 12, etapa: '', erro: '' } }))
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    expect(wrapper.text()).toContain('Dados de demonstração')
    expect(wrapper.text()).toContain('Atualização em andamento')
    expect((wrapper.find('fieldset.filtros').element as HTMLFieldSetElement).disabled).toBe(false)
  })

  it('cota esgotada trava "Gerar lista" mas deixa contar', async () => {
    vi.useFakeTimers()
    responder = respostasPadrao(resumo({ cota: { mes: '2026-11', limite: 1000, usado: 1000, restante: 0 } }))
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    await botaoUf(wrapper, 'CE').trigger('click')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(wrapper.text()).toContain('Cota do mês esgotada')
    expect(wrapper.text()).toContain('12.480 empresas')
    const gerar = botao(wrapper, 'Cota esgotada')
    expect(gerar.attributes('disabled')).toBeDefined()
  })

  it('quem só vê não tem os botões de gerar, salvar e colar', async () => {
    loginGestor({ 'prospecting.view': true })
    responder = respostasPadrao(resumo())
    const wrapper = mount(ProspectingView, { global: { stubs } })
    await flushPromises()
    expect(botao(wrapper, 'Gerar lista')).toBeUndefined()
    expect(botao(wrapper, 'Salvar segmento')).toBeUndefined()
    expect(botao(wrapper, 'Colar CNPJs')).toBeUndefined()
    expect(botao(wrapper, 'Ver prévia')).toBeDefined()
  })
})
