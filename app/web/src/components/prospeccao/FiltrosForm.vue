<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '../../api'
import { separarCNPJs } from '../../cnpj'
import { formatNumber } from '../../format'
import {
  dividaFiltroLabels,
  emailTipoFiltroLabels,
  matrizLabels,
  ORDENS,
  ordemLabels,
  porteLabels,
  REGIMES,
  regimeLabels,
  simNaoLabels,
  type Catalogo,
  type CatalogoNatureza,
  type CatalogoUf,
  type EmailTipoFiltro,
  type MunicipioProximo,
  type Porte,
  type Regime
} from '../../types-prospeccao'
import ChipsOpcoes from './ChipsOpcoes.vue'
import ChipsTexto from './ChipsTexto.vue'
import CidadePicker from './CidadePicker.vue'
import CnaePicker from './CnaePicker.vue'
import FaixaNumerica from './FaixaNumerica.vue'
import ImportarCnaes from './ImportarCnaes.vue'
import NaturezaPicker from './NaturezaPicker.vue'
import SecaoRecolhivel from './SecaoRecolhivel.vue'
import UsarMeuLocal from './UsarMeuLocal.vue'
import {
  ATALHOS_ABERTURA,
  ATALHOS_ABERTURA_ANTIGA,
  ATALHOS_RAIO,
  cnpjsDoForm,
  dataAnosAtras,
  FAIXAS_HABITANTES,
  localFinoPermitido,
  MAX_CNPJS,
  RAIO_MAX_KM,
  RAIO_MIN_KM,
  raioAtivo,
  ufsSemCidade,
  usadosNaEmpresaEspecifica,
  usadosNaLocalizacaoEspecifica,
  usadosNasPreferencias,
  usadosNoPerfil,
  validarFormulario,
  avisosFormulario,
  type FormFiltros
} from './filtros'

/**
 * Formulário do gerador de listas em quatro blocos numerados, do macro ao
 * micro (como a "Pesquisa por filtros" do mercado): (1) segmento e empresa
 * específica, (2) localização, (3) perfil da empresa e (4) preferências de
 * contato, regime, dívida e ordem. Os dois últimos começam recolhidos e
 * mostram quantos filtros estão em uso.
 */
const form = defineModel<FormFiltros>({ required: true })
defineProps<{ disabled?: boolean }>()

/** Siglas na ordem em que o vendedor procura (regiões), para quando o catálogo não responde. */
const UFS_PADRAO = [
  'AC', 'AL', 'AM', 'AP', 'BA', 'CE', 'DF', 'ES', 'GO', 'MA', 'MG', 'MS', 'MT', 'PA',
  'PB', 'PE', 'PI', 'PR', 'RJ', 'RN', 'RO', 'RR', 'RS', 'SC', 'SE', 'SP', 'TO'
]
const OPCOES_PORTE: { valor: Porte; rotulo: string }[] = (['me', 'epp', 'demais', 'nao_informado'] as Porte[]).map((p) => ({
  valor: p,
  rotulo: porteLabels[p]
}))
const DICAS_REGIME: Record<Regime, string> = {
  simples: 'Optante do Simples Nacional hoje',
  excluido_simples: 'Já foi optante do Simples e foi excluída',
  fora_simples: 'Nunca optou pelo Simples Nacional',
  lucro_real: 'Declarou Lucro Real no ano mais recente (Receita)',
  lucro_presumido: 'Declarou Lucro Presumido no ano mais recente (Receita)',
  lucro_arbitrado: 'Declarou Lucro Arbitrado no ano mais recente (Receita)',
  imune_isenta: 'Imune ou isenta de IRPJ no ano mais recente (Receita)'
}
const OPCOES_REGIME = REGIMES.map((r) => ({ valor: r, rotulo: regimeLabels[r], dica: DICAS_REGIME[r] }))
const OPCOES_EMAIL: { valor: '' | EmailTipoFiltro; rotulo: string }[] = [
  { valor: '', rotulo: 'Qualquer' },
  { valor: 'corporativo', rotulo: emailTipoFiltroLabels.corporativo },
  { valor: 'pessoal', rotulo: emailTipoFiltroLabels.pessoal }
]

const ufsCatalogo = ref<CatalogoUf[]>([])
const naturezas = ref<CatalogoNatureza[]>([])
let naturezasPedidas = false

const abertoEspecifica = ref(false)
const abertoLocalFino = ref(false)
const abertoPerfil = ref(false)
const abertoPreferencias = ref(false)

const ufs = computed<CatalogoUf[]>(() => {
  if (ufsCatalogo.value.length) return [...ufsCatalogo.value].sort((a, b) => a.uf.localeCompare(b.uf))
  return UFS_PADRAO.map((uf) => ({ uf, nome: uf, empresas: 0 }))
})

onMounted(async () => {
  // Segmento carregado: abre o que está em uso.
  const f = form.value
  if (usadosNaEmpresaEspecifica(f) > 0) abertoEspecifica.value = true
  if (usadosNaLocalizacaoEspecifica(f) > 0) abertoLocalFino.value = true
  if (usadosNoPerfil(f) > 0) abrirPerfil()
  // "Ocultar contador" vem ligado por padrão: só ele não abre o bloco.
  if (usadosNasPreferencias(f) - (f.ocultar_contador ? 1 : 0) > 0) abertoPreferencias.value = true
  try {
    ufsCatalogo.value = (await api.get<Catalogo<CatalogoUf>>('/prospeccao/catalogos/ufs'))?.itens ?? []
  } catch {
    /* segue com as siglas fixas */
  }
})

async function carregarNaturezas() {
  if (naturezasPedidas) return
  naturezasPedidas = true
  try {
    naturezas.value = (await api.get<Catalogo<CatalogoNatureza>>('/prospeccao/catalogos/naturezas'))?.itens ?? []
  } catch {
    naturezasPedidas = false
  }
}

function abrirPerfil() {
  abertoPerfil.value = true
  void carregarNaturezas()
}

function alternarPerfil() {
  if (abertoPerfil.value) abertoPerfil.value = false
  else abrirPerfil()
}

watch(
  () => form.value.naturezas.length,
  (n) => {
    if (n) void carregarNaturezas()
  },
  { immediate: true }
)

// ===== Localização =====

function alternarUf(uf: string) {
  const f = form.value
  if (f.ufs.includes(uf)) {
    f.ufs = f.ufs.filter((u) => u !== uf)
    // Cidades do estado desmarcado saem junto.
    f.municipios = f.municipios.filter((m) => m.uf !== uf)
  } else {
    f.ufs = [...f.ufs, uf]
  }
}

/** "Usar meu local": marca a UF e a cidade mais próxima. */
function usarLocal(m: MunicipioProximo) {
  const f = form.value
  if (m.uf && !f.ufs.includes(m.uf)) f.ufs = [...f.ufs, m.uf]
  if (!f.municipios.some((x) => x.codigo === m.codigo)) {
    f.municipios = [...f.municipios, { codigo: m.codigo, nome: m.nome, uf: m.uf, empresas: 0 }]
  }
}

// Cidades novas trazem a UF para os chips de estado.
watch(
  () => form.value.municipios.map((m) => m.uf).join(','),
  () => {
    const f = form.value
    const faltam = [...new Set(f.municipios.map((m) => m.uf).filter((uf) => uf && !f.ufs.includes(uf)))]
    if (faltam.length) f.ufs = [...f.ufs, ...faltam]
  }
)

const ufsIgnoradas = computed(() => (raioAtivo(form.value) ? [] : ufsSemCidade(form.value)))
const podeLocalFino = computed(() => localFinoPermitido(form.value))
const centroRaio = computed(() => (form.value.municipios.length === 1 ? form.value.municipios[0] : null))
const comRaio = computed(() => raioAtivo(form.value))
/** O raio fica editável com uma cidade, ou com valor (para poder apagar). */
const raioHabilitado = computed(() => !!centroRaio.value || form.value.raio_km !== null)

function escolherRaio(km: number | null) {
  form.value.raio_km = km
}

function lerRaio(v: string) {
  const n = Number(v)
  form.value.raio_km = v.trim() === '' || !Number.isFinite(n) ? null : n
}

function faixaHabitantesAtiva(fx: { min: number | null; max: number | null }): boolean {
  return form.value.habitantes_min === fx.min && form.value.habitantes_max === fx.max
}

function escolherFaixaHabitantes(fx: { min: number | null; max: number | null }) {
  const f = form.value
  if (faixaHabitantesAtiva(fx)) {
    f.habitantes_min = null
    f.habitantes_max = null
  } else {
    f.habitantes_min = fx.min
    f.habitantes_max = fx.max
  }
}

// ===== Perfil =====

function escolherAbertura(dias: number | null) {
  const f = form.value
  if (dias === null) {
    f.abertura_modo = ''
    f.abertura_ultimos_dias = null
  } else {
    f.abertura_modo = 'dias'
    f.abertura_ultimos_dias = dias
  }
}

function aberturaAntigaAtiva(anos: number): boolean {
  const f = form.value
  return f.abertura_modo === 'intervalo' && !f.abertura_de && f.abertura_ate === dataAnosAtras(anos)
}

function escolherAberturaAntiga(anos: number) {
  const f = form.value
  f.abertura_modo = 'intervalo'
  f.abertura_de = ''
  f.abertura_ate = dataAnosAtras(anos)
}

const intervaloLivre = computed(
  () => form.value.abertura_modo === 'intervalo' && !ATALHOS_ABERTURA_ANTIGA.some((a) => aberturaAntigaAtiva(a.anos))
)

// ===== Preferências =====

// MEI = sim só existe com pessoa física incluída (o serviço responde 422 sem isso).
watch(
  () => form.value.mei,
  (mei) => {
    if (mei === 'sim') form.value.incluir_pf = true
  }
)
watch(
  () => form.value.incluir_pf,
  (pf) => {
    if (!pf && form.value.mei === 'sim') form.value.mei = 'todos'
  }
)

// ===== Resumos e validação =====

const erros = computed(() => validarFormulario(form.value))
const avisos = computed(() => avisosFormulario(form.value))
const colados = computed(() => (form.value.cnpjs_texto.trim() ? separarCNPJs(form.value.cnpjs_texto) : null))
const modoCnpjs = computed(() => cnpjsDoForm(form.value).length > 0)
const nEspecifica = computed(() => usadosNaEmpresaEspecifica(form.value))
const nLocalFino = computed(() => usadosNaLocalizacaoEspecifica(form.value))
const nPerfil = computed(() => usadosNoPerfil(form.value))
const nPreferencias = computed(() => usadosNasPreferencias(form.value))

function normalizarBairro(v: string): string | null {
  const s = v
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toUpperCase()
    .replace(/\s+/g, ' ')
    .trim()
  return s.length >= 2 ? s : null
}

function normalizarCep(v: string): string | null {
  const d = v.replace(/\D/g, '')
  return d.length >= 3 && d.length <= 8 ? d : null
}
</script>

<template>
  <fieldset class="filtros" :disabled="disabled">
    <div v-if="modoCnpjs" class="faixa amber aviso-cnpjs" role="status">
      Busca por CNPJs: com CNPJs informados, os demais filtros não se aplicam (só a inclusão de pessoa física).
    </div>

    <!-- 1. Segmento -->
    <section class="bloco card">
      <header class="bloco-head">
        <span class="numero">1</span>
        <div>
          <h2>Segmento</h2>
          <p class="muted">Atividade econômica (CNAE). Escolha uma ou várias; um código curto (ex.: 56) traz a divisão inteira.</p>
        </div>
      </header>
      <CnaePicker v-model="form.cnaes" :disabled="disabled" />
      <ImportarCnaes v-model="form.cnaes" :disabled="disabled" />
      <label class="chave">
        <input v-model="form.cnae_secundario" type="checkbox" :disabled="disabled || !form.cnaes.length" />
        Incluir CNAE secundário
        <span class="muted">(também quem tem a atividade como secundária: alcança mais empresas, com menos precisão)</span>
      </label>

      <SecaoRecolhivel v-model:aberta="abertoEspecifica" titulo="Pesquisar empresa específica" :em-uso="nEspecifica" dica="por nome, CNPJ ou sócio">
        <div class="field">
          <label for="ff-nome">Nome da empresa contém</label>
          <input id="ff-nome" v-model="form.nome" type="text" maxlength="80" placeholder="Na razão social ou no nome fantasia" />
          <span v-if="erros.nome" class="error-text dica-campo" role="alert">{{ erros.nome }}</span>
          <span v-else-if="avisos.nome" class="muted dica-campo">{{ avisos.nome }}</span>
        </div>
        <div class="field">
          <label for="ff-cnpjs">CNPJs</label>
          <textarea
            id="ff-cnpjs"
            v-model="form.cnpjs_texto"
            rows="3"
            placeholder="Um por linha ou separados por vírgula: 11.222.333/0001-81, 11222333000181…"
          ></textarea>
          <span v-if="colados" class="muted dica-campo">
            {{ formatNumber(colados.validos.length) }} válidos<template v-if="colados.invalidos.length">, {{ formatNumber(colados.invalidos.length) }} inválidos</template><template v-if="colados.repetidos">, {{ formatNumber(colados.repetidos) }} repetidos</template>.
            Até {{ formatNumber(MAX_CNPJS) }}; com CNPJs, os outros filtros não se aplicam.
          </span>
          <span v-if="erros.cnpjs" class="error-text dica-campo" role="alert">{{ erros.cnpjs }}</span>
        </div>
        <div class="field">
          <label for="ff-socio">Nome do sócio contém</label>
          <input id="ff-socio" v-model="form.socio_nome" type="text" maxlength="150" placeholder="Parte do nome, sem acento se preferir" />
          <span v-if="erros.socio_nome" class="error-text dica-campo" role="alert">{{ erros.socio_nome }}</span>
          <span v-else-if="avisos.socio_nome" class="muted dica-campo">{{ avisos.socio_nome }}</span>
          <span v-else class="muted dica-campo">Dado público da Receita. A busca por sócio fica registrada na auditoria.</span>
        </div>
      </SecaoRecolhivel>
    </section>

    <!-- 2. Localização -->
    <section class="bloco card">
      <header class="bloco-head">
        <span class="numero">2</span>
        <div>
          <h2>Localização</h2>
          <p class="muted">Estados e, se quiser, cidades. Sem estado nem cidade a busca vale para o Brasil todo (exige CNAE).</p>
        </div>
      </header>
      <div class="linha-uf">
        <span class="rotulo">Estados</span>
        <UsarMeuLocal :disabled="disabled" @escolher="usarLocal" />
      </div>
      <div class="ufs" role="group" aria-label="Estados">
        <button
          v-for="u in ufs"
          :key="u.uf"
          type="button"
          class="chip uf"
          :class="{ active: form.ufs.includes(u.uf) }"
          :aria-pressed="form.ufs.includes(u.uf)"
          :title="u.empresas ? `${u.nome}: ${formatNumber(u.empresas)} empresas ativas` : u.nome"
          :disabled="disabled"
          @click="alternarUf(u.uf)"
        >
          {{ u.uf }}
        </button>
      </div>
      <div class="field cidades">
        <label>Cidades</label>
        <CidadePicker v-model="form.municipios" :ufs="form.ufs" :disabled="disabled" />
        <span v-if="ufsIgnoradas.length" class="muted aviso-uf">
          Com cidades escolhidas, a busca vale só para elas: {{ ufsIgnoradas.join(', ') }} sem cidade fica{{ ufsIgnoradas.length > 1 ? 'm' : '' }} de fora.
        </span>
        <span v-if="comRaio && centroRaio" class="muted aviso-uf">
          Raio de {{ formatNumber(form.raio_km) }} km em volta de {{ centroRaio.nome }}<template v-if="centroRaio.uf">/{{ centroRaio.uf }}</template>, inclusive em outros estados.
        </span>
      </div>

      <SecaoRecolhivel
        v-model:aberta="abertoLocalFino"
        titulo="Localização específica"
        :em-uso="nLocalFino"
        dica="bairro, rua, CEP, tamanho da cidade e raio"
      >
        <p v-if="!podeLocalFino" class="muted dica-campo">
          Bairro, CEP e rua precisam de uma cidade (ou raio) ou de um CNAE.
        </p>
        <div class="form-row">
          <div class="field">
            <label>Bairros</label>
            <ChipsTexto
              v-model="form.bairros"
              nome="Bairros"
              placeholder="Aldeota, Meireles…"
              :disabled="disabled || !podeLocalFino"
              :normalizar="normalizarBairro"
              invalido="Bairro muito curto"
            />
          </div>
          <div class="field">
            <label>CEP (inteiro ou começo, mínimo 3 dígitos)</label>
            <ChipsTexto
              v-model="form.ceps"
              nome="CEP"
              placeholder="60160, 60150-160…"
              :disabled="disabled || !podeLocalFino"
              :normalizar="normalizarCep"
              invalido="CEP inválido"
            />
          </div>
        </div>
        <div class="form-row rua">
          <div class="field">
            <label for="ff-logradouro">Rua</label>
            <input id="ff-logradouro" v-model="form.logradouro" type="text" maxlength="150" placeholder="Av. Santos Dumont, Rua Barão…" />
            <span v-if="erros.logradouro" class="error-text dica-campo" role="alert">{{ erros.logradouro }}</span>
            <span v-else-if="avisos.logradouro" class="muted dica-campo">{{ avisos.logradouro }}</span>
          </div>
          <div class="field">
            <label for="ff-numero">Número</label>
            <input
              id="ff-numero"
              v-model="form.numero"
              type="text"
              inputmode="numeric"
              maxlength="20"
              placeholder="Exato"
              :disabled="disabled || (!form.logradouro.trim() && !form.numero)"
            />
            <span v-if="erros.numero" class="error-text dica-campo" role="alert">{{ erros.numero }}</span>
          </div>
        </div>

        <div class="field">
          <span class="rotulo">Tamanho da cidade (habitantes, IBGE)</span>
          <div class="opcoes">
            <button
              v-for="fx in FAIXAS_HABITANTES"
              :key="fx.rotulo"
              type="button"
              class="chip"
              :class="{ active: faixaHabitantesAtiva(fx) }"
              :aria-pressed="faixaHabitantesAtiva(fx)"
              @click="escolherFaixaHabitantes(fx)"
            >
              {{ fx.rotulo }}
            </button>
          </div>
        </div>
        <FaixaNumerica
          id="ff-hab"
          v-model:min="form.habitantes_min"
          v-model:max="form.habitantes_max"
          rotulo="Habitantes"
          :passo="1000"
          :erro="erros.habitantes"
          :disabled="disabled"
        />

        <div class="field raio">
          <label for="ff-raio">Raio em km</label>
          <div class="raio-linha">
            <input
              id="ff-raio"
              type="number"
              inputmode="numeric"
              :min="RAIO_MIN_KM"
              :max="RAIO_MAX_KM"
              step="1"
              :value="form.raio_km ?? ''"
              placeholder="Sem raio"
              :disabled="disabled || !raioHabilitado"
              :aria-invalid="!!erros.raio"
              @input="lerRaio(($event.target as HTMLInputElement).value)"
            />
            <div class="opcoes">
              <button
                v-for="km in ATALHOS_RAIO"
                :key="km"
                type="button"
                class="chip"
                :class="{ active: form.raio_km === km }"
                :aria-pressed="form.raio_km === km"
                :disabled="disabled || !centroRaio"
                @click="escolherRaio(km)"
              >
                {{ km }} km
              </button>
              <button v-if="form.raio_km !== null" type="button" class="chip" @click="escolherRaio(null)">Sem raio</button>
            </div>
          </div>
          <span v-if="erros.raio" class="error-text dica-campo" role="alert">{{ erros.raio }}</span>
          <span v-else-if="centroRaio" class="muted dica-campo">
            Centro: {{ centroRaio.nome }}<template v-if="centroRaio.uf">/{{ centroRaio.uf }}</template>. Entram as cidades cujo centro fica dentro do raio.
          </span>
          <span v-else class="muted dica-campo">Escolha exatamente uma cidade acima: ela vira o centro do raio.</span>
        </div>
      </SecaoRecolhivel>
    </section>

    <!-- 3. Perfil da empresa -->
    <section class="bloco card" :class="{ recolhido: !abertoPerfil }">
      <button type="button" class="bloco-head clicavel" :aria-expanded="abertoPerfil" @click="alternarPerfil">
        <span class="numero">3</span>
        <div>
          <h2>
            Perfil da empresa <span class="opcional">opcional</span>
            <span v-if="nPerfil" class="badge blue">{{ nPerfil }} em uso</span>
          </h2>
          <p class="muted">Matriz ou filial, natureza jurídica, abertura, porte e capital social.</p>
        </div>
        <span class="seta grande" :class="{ aberta: abertoPerfil }" aria-hidden="true">›</span>
      </button>

      <div v-if="abertoPerfil" class="bloco-corpo">
        <div class="form-row">
          <div class="field">
            <label for="ff-matriz">Matriz ou filial</label>
            <select id="ff-matriz" v-model="form.matriz">
              <option v-for="(r, v) in matrizLabels" :key="v" :value="v">{{ r }}</option>
            </select>
          </div>
          <div class="field">
            <span class="rotulo">Porte</span>
            <ChipsOpcoes v-model="form.portes" :opcoes="OPCOES_PORTE" nome="Porte" :disabled="disabled" />
          </div>
        </div>

        <div class="field">
          <label>Natureza jurídica</label>
          <NaturezaPicker v-model="form.naturezas" :catalogo="naturezas" :disabled="disabled" />
        </div>

        <div class="field">
          <span class="rotulo">Data de abertura</span>
          <div class="opcoes">
            <button type="button" class="chip" :class="{ active: form.abertura_modo === '' }" @click="escolherAbertura(null)">Qualquer data</button>
            <button
              v-for="a in ATALHOS_ABERTURA"
              :key="a.dias"
              type="button"
              class="chip"
              :class="{ active: form.abertura_modo === 'dias' && form.abertura_ultimos_dias === a.dias }"
              @click="escolherAbertura(a.dias)"
            >
              Últimos {{ a.rotulo }}
            </button>
            <button
              v-for="a in ATALHOS_ABERTURA_ANTIGA"
              :key="`antiga-${a.anos}`"
              type="button"
              class="chip"
              :class="{ active: aberturaAntigaAtiva(a.anos) }"
              @click="escolherAberturaAntiga(a.anos)"
            >
              Há mais de {{ a.rotulo }}
            </button>
            <button type="button" class="chip" :class="{ active: intervaloLivre }" @click="form.abertura_modo = 'intervalo'">De… até…</button>
          </div>
          <div v-if="form.abertura_modo === 'intervalo'" class="form-row intervalo">
            <div class="field">
              <label for="ff-ab-de">De</label>
              <input id="ff-ab-de" v-model="form.abertura_de" type="date" />
            </div>
            <div class="field">
              <label for="ff-ab-ate">Até</label>
              <input id="ff-ab-ate" v-model="form.abertura_ate" type="date" />
            </div>
          </div>
          <span v-if="erros.abertura" class="error-text dica-campo" role="alert">{{ erros.abertura }}</span>
        </div>

        <FaixaNumerica
          id="ff-cap"
          v-model:min="form.capital_min"
          v-model:max="form.capital_max"
          rotulo="Capital social"
          prefixo="R$"
          :passo="1000"
          :erro="erros.capital"
          :disabled="disabled"
        />

        <div class="indisponivel" aria-disabled="true">
          <div>
            <strong>Faturamento e equipe</strong>
            <span class="badge gray">após o enriquecimento</span>
          </div>
          <p class="muted">
            Não fazem parte dos dados públicos da Receita, então não servem de filtro aqui. Aparecem na ficha da empresa depois
            que a lista é enriquecida.
          </p>
        </div>
      </div>
    </section>

    <!-- 4. Preferências -->
    <section class="bloco card" :class="{ recolhido: !abertoPreferencias }">
      <button type="button" class="bloco-head clicavel" :aria-expanded="abertoPreferencias" @click="abertoPreferencias = !abertoPreferencias">
        <span class="numero">4</span>
        <div>
          <h2>
            Preferências <span class="opcional">opcional</span>
            <span v-if="nPreferencias" class="badge blue">{{ nPreferencias }} em uso</span>
          </h2>
          <p class="muted">Qualidade do contato, regime tributário, MEI, dívidas federais e como ordenar.</p>
        </div>
        <span class="seta grande" :class="{ aberta: abertoPreferencias }" aria-hidden="true">›</span>
      </button>

      <div v-if="abertoPreferencias" class="bloco-corpo">
        <div class="grupo">
          <span class="rotulo">Qualidade do contato: só empresas com</span>
          <div class="contatos">
            <label class="chave"><input v-model="form.com_telefone" type="checkbox" /> Telefone <span class="muted">(qualquer)</span></label>
            <label class="chave"><input v-model="form.com_celular" type="checkbox" /> Celular</label>
            <label class="chave"><input v-model="form.com_fixo" type="checkbox" /> Telefone fixo</label>
            <label class="chave"><input v-model="form.com_email" type="checkbox" /> E-mail</label>
          </div>
        </div>
        <div class="field">
          <span class="rotulo">Tipo de e-mail</span>
          <div class="opcoes" role="group" aria-label="Tipo de e-mail">
            <button
              v-for="o in OPCOES_EMAIL"
              :key="o.valor"
              type="button"
              class="chip"
              :class="{ active: form.email_tipo === o.valor }"
              :aria-pressed="form.email_tipo === o.valor"
              @click="form.email_tipo = o.valor"
            >
              {{ o.rotulo }}
            </button>
          </div>
        </div>
        <label class="chave">
          <input v-model="form.ocultar_contador" type="checkbox" />
          Ocultar contato de contador
          <span class="muted">(telefone ou e-mail repetido em muitas empresas, ou de contabilidade)</span>
        </label>

        <div class="field regime">
          <span class="rotulo">Regime tributário</span>
          <ChipsOpcoes v-model="form.regimes" :opcoes="OPCOES_REGIME" nome="Regime tributário" :disabled="disabled" />
          <span class="muted dica-campo">Marque um ou mais. Lucro Real, Presumido, Arbitrado e Imunes vêm da declaração mais recente à Receita.</span>
        </div>

        <div class="form-row">
          <div class="field">
            <label for="ff-mei">MEI</label>
            <select id="ff-mei" v-model="form.mei">
              <option v-for="(r, v) in simNaoLabels" :key="v" :value="v">{{ r }}</option>
            </select>
          </div>
          <div class="field">
            <label for="ff-divida">Dívidas federais (PGFN)</label>
            <select id="ff-divida" v-model="form.divida">
              <option v-for="(r, v) in dividaFiltroLabels" :key="v" :value="v">{{ r }}</option>
            </select>
          </div>
        </div>
        <FaixaNumerica
          v-if="form.divida !== 'sem'"
          id="ff-div"
          v-model:min="form.divida_min"
          v-model:max="form.divida_max"
          rotulo="Faixa da dívida"
          prefixo="R$"
          :passo="1000"
          :erro="erros.divida"
          :disabled="disabled"
        />

        <label class="chave pf" :class="{ ligada: form.incluir_pf }">
          <input v-model="form.incluir_pf" type="checkbox" />
          <span>
            <strong>Incluir MEI e empresário individual</strong>
            <span class="aviso-pf">São pessoas físicas: a LGPD se aplica ao contato. A escolha fica registrada na auditoria.</span>
          </span>
        </label>

        <div class="field ordem">
          <label for="ff-ordem">Como ordenar</label>
          <select id="ff-ordem" v-model="form.ordem">
            <option v-for="o in ORDENS" :key="o" :value="o">{{ ordemLabels[o] }}</option>
          </select>
        </div>
      </div>
    </section>
  </fieldset>
</template>

<style scoped>
.filtros {
  border: none;
  padding: 0;
  margin: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.filtros:disabled {
  opacity: 0.6;
}
.aviso-cnpjs {
  font-size: 13.5px;
}
.bloco {
  padding: 18px 20px;
  margin: 0;
}
.bloco.recolhido {
  padding-bottom: 14px;
}
.bloco-head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 14px;
  width: 100%;
  text-align: left;
}
.bloco.recolhido .bloco-head {
  margin-bottom: 0;
}
.bloco-head.clicavel {
  border: none;
  background: none;
  padding: 0;
  font: inherit;
  color: inherit;
  cursor: pointer;
}
.bloco-head > div {
  flex: 1;
  min-width: 0;
}
.bloco-head h2 {
  font-size: 15.5px;
  margin: 1px 0 2px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.bloco-head p {
  margin: 0;
  font-size: 13px;
}
.numero {
  flex-shrink: 0;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  background: var(--ci-purple);
  color: #fff;
  font-weight: 700;
  font-size: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.opcional {
  font-size: 11.5px;
  font-weight: 400;
  color: var(--ci-text-3);
  text-transform: lowercase;
}
.seta {
  display: inline-block;
  transition: transform 0.15s;
}
.seta.aberta {
  transform: rotate(90deg);
}
.seta.grande {
  font-size: 22px;
  line-height: 1;
  color: var(--ci-text-3);
}
.bloco-corpo {
  margin-top: 16px;
}
.rotulo {
  font-size: 13px;
  font-weight: 500;
  color: var(--ci-text-2);
}
.dica-campo {
  font-size: 12.5px;
}
.chave {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 4px 0;
  margin-top: 8px;
  cursor: pointer;
  font-size: 13.5px;
  flex-wrap: wrap;
}
.chave .muted {
  font-size: 12.5px;
}
.grupo {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
}
.contatos {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 0 12px;
}
.contatos .chave {
  margin-top: 0;
}
.chave.pf {
  margin: 4px 0 14px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--ci-border);
  flex-wrap: nowrap;
}
.chave.pf.ligada {
  border-color: var(--ci-amber);
  background: var(--ci-amber-tint, #fff7e6);
}
.aviso-pf {
  display: block;
  font-size: 12.5px;
  color: var(--ci-text-2);
  margin-top: 2px;
}
.linha-uf {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.ufs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 14px;
}
.chip.uf {
  min-width: 44px;
  justify-content: center;
}
.cidades {
  margin-bottom: 4px;
}
.aviso-uf {
  font-size: 12.5px;
}
.opcoes {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.intervalo {
  margin-top: 10px;
}
.rua {
  grid-template-columns: 3fr 1fr;
}
.raio-linha {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.raio-linha input {
  width: 120px;
}
.regime {
  margin-top: 14px;
}
.indisponivel {
  margin-top: 4px;
  padding: 12px 14px;
  border: 1px dashed var(--ci-border);
  border-radius: 8px;
  background: var(--ci-bg);
  color: var(--ci-text-3);
  cursor: not-allowed;
}
.indisponivel > div {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.indisponivel p {
  margin: 4px 0 0;
  font-size: 12.5px;
}
.ordem {
  max-width: 320px;
  margin-top: 4px;
}
@media (max-width: 640px) {
  .bloco {
    padding: 14px;
  }
  .form-row,
  .rua {
    grid-template-columns: 1fr;
  }
  .ordem {
    max-width: none;
  }
  .chip.uf {
    min-width: 40px;
  }
}
</style>
