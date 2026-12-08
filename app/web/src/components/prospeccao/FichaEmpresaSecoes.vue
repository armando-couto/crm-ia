<script setup lang="ts">
import { computed } from 'vue'
import { formatMoney, formatNumber, mascaraCNPJ } from '../../format'
import { porteLabels, regimeEmpresaLabels, tipoDividaLabels, tipoSocioLabels, type Empresa, type PerfilContato } from '../../types-prospeccao'
import ContatoCopiavel from './ContatoCopiavel.vue'
import { formatarCnae } from './filtros'
import {
  contatosDaFicha,
  dataBr,
  dividasPorTrimestre,
  enderecoTexto,
  formatarCep,
  idadeEmAnos,
  linhaRua,
  linksDoPerfil,
  mapaUrl,
  regimesPorAno,
  rotuloIdade,
  rotuloRegime,
  rotuloTrimestre,
  semDividaNoHistorico,
  siteCurto,
  urlSite
} from './ficha'

/**
 * Seções da ficha da empresa, usadas na página da empresa da prospecção e na
 * aba Inteligência da empresa do CRM: destaques, dados verificados (só com
 * enriquecimento), contato, localização, resumo cadastral, fiscal, financeiro,
 * CNAEs, sócios, regimes por ano, dívidas por trimestre e filiais.
 *
 * Faturamento, funcionários, importação/exportação, site e redes não são
 * dados públicos: só aparecem quando o enriquecimento trouxe.
 */
const props = withDefaults(
  defineProps<{
    empresa: Empresa
    enriquecimento?: PerfilContato | null
    /** Esconde os destaques do topo (a aba Inteligência já tem cabeçalho). */
    semDestaques?: boolean
  }>(),
  { enriquecimento: null, semDestaques: false }
)

const e = computed(() => props.empresa)
const perfil = computed(() => props.enriquecimento ?? null)

const contatos = computed(() => contatosDaFicha(e.value, perfil.value))
const telefones = computed(() => contatos.value.filter((c) => c.canal === 'telefone'))
const emails = computed(() => contatos.value.filter((c) => c.canal === 'email'))
const verificados = computed(() => contatos.value.filter((c) => c.origem === 'enriquecido'))
const links = computed(() => linksDoPerfil(perfil.value))
const site = computed(() => urlSite(perfil.value?.site))

const telefonePrincipal = computed(() => telefones.value.find((t) => t.recomendado && !t.invalido) ?? telefones.value.find((t) => !t.invalido) ?? null)
const emailPrincipal = computed(() => emails.value.find((x) => x.tipoEmail === 'empresa') ?? emails.value[0] ?? null)

const idade = computed(() => idadeEmAnos(e.value.abertura))
const endereco = computed(() => enderecoTexto(e.value.endereco))
const mapa = computed(() => mapaUrl(e.value.endereco))

const regimeAtual = computed(() => {
  if (e.value.regime) return regimeEmpresaLabels[e.value.regime] ?? rotuloRegime(e.value.regime)
  return e.value.simples ? 'Simples Nacional' : ''
})
const regimes = computed(() => regimesPorAno(e.value.regimes_historico))
const dividas = computed(() => dividasPorTrimestre(e.value.dividas_historico))
const semDividas = computed(() => semDividaNoHistorico(e.value.dividas_historico))
const filiais = computed(() => e.value.filiais ?? [])
const filiaisTotal = computed(() => Math.max(e.value.filiais_total ?? 0, filiais.value.length))

function simNao(v: boolean | null | undefined): string {
  return v ? 'Sim' : 'Não'
}

const DISPONIVEL_APOS = 'Disponível após enriquecer'
</script>

<template>
  <div class="ficha-secoes">
    <!-- Destaques -->
    <div v-if="!semDestaques" class="destaques">
      <div class="destaque">
        <span class="rotulo">Telefone</span>
        <strong>{{ telefonePrincipal?.exibicao || 'Não informado' }}</strong>
      </div>
      <div class="destaque">
        <span class="rotulo">E-mail</span>
        <strong class="quebra">{{ emailPrincipal?.exibicao || 'Não informado' }}</strong>
      </div>
      <div class="destaque">
        <span class="rotulo">Site</span>
        <a v-if="site" :href="site" target="_blank" rel="noopener noreferrer" class="quebra">{{ siteCurto(site) }}</a>
        <strong v-else class="muted">{{ perfil ? 'Não encontrado' : DISPONIVEL_APOS }}</strong>
      </div>
      <div class="destaque">
        <span class="rotulo">Abertura</span>
        <strong>{{ dataBr(e.abertura) }}</strong>
        <span v-if="idade !== null" class="muted pequeno">{{ rotuloIdade(idade) }}</span>
      </div>
    </div>

    <!-- Dados verificados (enriquecimento) -->
    <section v-if="perfil" class="card verificados" data-secao="verificados">
      <header>
        <h3><span class="check" aria-hidden="true">✓</span> Dados verificados</h3>
        <span class="muted pequeno">
          Enriquecido em {{ dataBr(perfil.consultado_em?.slice(0, 10)) }}
          <span v-if="perfil.demo" class="badge amber">demonstração</span>
        </span>
      </header>
      <div v-if="verificados.length" class="contatos-grade">
        <ContatoCopiavel v-for="c in verificados" :key="c.canal + c.valor" :contato="c" compacto />
      </div>
      <p v-else class="muted pequeno">O enriquecimento não encontrou telefone nem e-mail novo.</p>
      <div v-if="links.length" class="links">
        <a v-for="l in links" :key="l.rede" class="link-externo" :href="l.url" target="_blank" rel="noopener noreferrer">
          {{ l.rotulo }} <span aria-hidden="true">✓</span>
        </a>
      </div>
    </section>
    <section v-else class="card convite" data-secao="convite-enriquecer">
      <div>
        <strong>Contatos validados, faturamento e presença digital</strong>
        <p class="muted pequeno">Telefones e e-mails verificados, site, redes, faturamento e funcionários estimados vêm do enriquecimento.</p>
      </div>
      <slot name="enriquecer" />
    </section>

    <!-- Cartões -->
    <div class="cartoes">
      <section class="card cartao" data-secao="contato">
        <h3>Contato</h3>
        <div v-if="telefones.length || emails.length" class="lista-contatos">
          <ContatoCopiavel v-for="c in [...telefones, ...emails]" :key="c.canal + c.valor" :contato="c" compacto />
        </div>
        <p v-else class="muted">Sem telefone nem e-mail na base.</p>
        <dl v-if="site">
          <dt>Site</dt>
          <dd><a :href="site" target="_blank" rel="noopener noreferrer">{{ siteCurto(site) }}</a></dd>
        </dl>
      </section>

      <section class="card cartao" data-secao="localizacao">
        <h3>Localização</h3>
        <dl>
          <dt>Endereço</dt>
          <dd>{{ linhaRua(e.endereco) || 'Não informado' }}</dd>
          <template v-if="e.endereco?.bairro">
            <dt>Bairro</dt>
            <dd>{{ e.endereco.bairro }}</dd>
          </template>
          <dt>Cidade/UF</dt>
          <dd>{{ e.endereco?.municipio }}/{{ e.endereco?.uf }}</dd>
          <template v-if="e.endereco?.cep">
            <dt>CEP</dt>
            <dd>{{ formatarCep(e.endereco.cep) }}</dd>
          </template>
        </dl>
        <a v-if="endereco" class="btn btn-outline btn-sm abrir-mapa" :href="mapa" target="_blank" rel="noopener noreferrer">Abrir no mapa ↗</a>
      </section>

      <section class="card cartao" data-secao="cadastro">
        <h3>Resumo cadastral</h3>
        <dl>
          <dt>Nome fantasia</dt>
          <dd>{{ e.nome_fantasia || 'Não informado' }}</dd>
          <dt>Situação</dt>
          <dd>
            <span class="badge green">Ativa</span>
            <span v-if="e.situacao_desde" class="muted"> desde {{ dataBr(e.situacao_desde) }}</span>
          </dd>
          <dt>Natureza jurídica</dt>
          <dd>{{ e.natureza?.descricao || '—' }}</dd>
          <dt>Estabelecimento</dt>
          <dd>{{ e.matriz ? 'Matriz' : 'Filial' }}</dd>
        </dl>
      </section>

      <section class="card cartao" data-secao="fiscal">
        <h3>Fiscal e tributário</h3>
        <dl>
          <dt>Regime tributário</dt>
          <dd>{{ regimeAtual || 'Não informado' }}</dd>
          <dt>Porte</dt>
          <dd>{{ porteLabels[e.porte] ?? e.porte }}</dd>
          <dt>Optante pelo MEI</dt>
          <dd>
            {{ simNao(e.mei) }}
            <span v-if="e.mei_opcao" class="muted"> · {{ e.mei_exclusao ? 'entrou em' : 'desde' }} {{ dataBr(e.mei_opcao) }}</span>
            <span v-if="e.mei_exclusao" class="muted"> · saiu em {{ dataBr(e.mei_exclusao) }}</span>
          </dd>
          <dt>Simples Nacional</dt>
          <dd>
            {{ simNao(e.simples) }}
            <span v-if="e.simples_opcao" class="muted"> · entrou em {{ dataBr(e.simples_opcao) }}</span>
            <span v-if="e.simples_exclusao" class="muted"> · excluído em {{ dataBr(e.simples_exclusao) }}</span>
          </dd>
        </dl>
      </section>

      <section class="card cartao" data-secao="financeiro">
        <h3>Financeiro</h3>
        <dl>
          <dt>Capital social</dt>
          <dd>{{ e.capital !== null && e.capital !== undefined ? formatMoney(e.capital) : 'Não informado' }}</dd>
          <dt>Faturamento estimado</dt>
          <dd :class="{ muted: !perfil?.faturamento_faixa }">{{ perfil?.faturamento_faixa || (perfil ? 'Não informado pelo provedor' : DISPONIVEL_APOS) }}</dd>
          <dt>Funcionários estimados</dt>
          <dd :class="{ muted: !perfil?.funcionarios_faixa }">{{ perfil?.funcionarios_faixa || (perfil ? 'Não informado pelo provedor' : DISPONIVEL_APOS) }}</dd>
          <dt>Importação/exportação</dt>
          <dd :class="{ muted: perfil?.importa_exporta == null }">
            {{ perfil?.importa_exporta != null ? simNao(perfil.importa_exporta) : perfil ? 'Não informado pelo provedor' : DISPONIVEL_APOS }}
          </dd>
        </dl>
      </section>
    </div>

    <!-- CNAE -->
    <section class="card bloco" data-secao="cnae">
      <h3>Atividade econômica (CNAE)</h3>
      <p class="cnae-principal">
        <span class="mono">{{ formatarCnae(e.cnae.codigo) }}</span> {{ e.cnae.descricao }}
        <span class="badge">principal</span>
      </p>
      <div v-if="e.cnaes_secundarios?.length" class="chips-cnae">
        <span v-for="c in e.cnaes_secundarios" :key="c.codigo" class="chip-cnae">
          <span class="mono">{{ formatarCnae(c.codigo) }}</span> {{ c.descricao }}
        </span>
      </div>
      <p v-else class="muted pequeno">Sem CNAE secundário.</p>
    </section>

    <!-- Sócios -->
    <section class="card bloco" data-secao="socios">
      <h3>Sócios e responsáveis <span v-if="e.socios?.length" class="muted">({{ e.socios.length }})</span></h3>
      <div v-if="e.socios?.length" class="socios">
        <div v-for="(s, i) in e.socios" :key="i" class="socio">
          <strong>{{ s.nome }}</strong>
          <span v-if="s.tipo !== 'pf'" class="badge gray">{{ tipoSocioLabels[s.tipo] }}</span>
          <dl>
            <template v-if="s.documento">
              <dt>Documento</dt>
              <dd class="mono">{{ s.documento }}</dd>
            </template>
            <dt>Qualificação</dt>
            <dd>{{ s.qualificacao || '—' }}</dd>
            <template v-if="s.desde">
              <dt>Entrada</dt>
              <dd>{{ dataBr(s.desde) }}</dd>
            </template>
            <template v-if="s.faixa_etaria">
              <dt>Faixa etária</dt>
              <dd>{{ s.faixa_etaria }}</dd>
            </template>
            <template v-if="s.representante">
              <dt>Representante</dt>
              <dd>{{ s.representante }}</dd>
            </template>
          </dl>
        </div>
      </div>
      <p v-else class="muted">Sem sócios informados na Receita (comum em empresário individual).</p>
    </section>

    <!-- Regimes por ano -->
    <section class="card bloco" data-secao="regimes">
      <h3>Histórico de regime tributário</h3>
      <div v-if="regimes.length" class="anos">
        <div v-for="r in regimes" :key="r.ano" class="ano">
          <span class="muted pequeno">{{ r.ano }}</span>
          <strong>{{ rotuloRegime(r.regime) }}</strong>
        </div>
      </div>
      <p v-else class="muted">
        A empresa não aparece nos Regimes Tributários da Receita (lucro real, presumido, arbitrado ou imune/isenta)<span v-if="e.simples">; hoje é do Simples Nacional</span>.
      </p>
    </section>

    <!-- Dívidas por trimestre -->
    <section class="card bloco" data-secao="dividas">
      <h3>Dívida ativa por trimestre (PGFN)</h3>
      <div v-if="e.divida && e.divida.total > 0" class="divida-atual">
        <strong>{{ formatMoney(e.divida.total) }}</strong> hoje em {{ formatNumber(e.divida.inscricoes) }} inscriç{{ e.divida.inscricoes === 1 ? 'ão' : 'ões' }}
        <span v-if="e.divida.tipos?.length" class="muted"> · {{ e.divida.tipos.map((t) => tipoDividaLabels[t]).join(', ') }}</span>
        <span v-if="e.divida.ajuizada" class="badge red">ajuizada</span>
      </div>
      <p v-if="semDividas && !(e.divida && e.divida.total > 0)" class="sem-dividas">
        <template v-if="dividas.length">Nenhuma dívida ativa nos {{ dividas.length }} trimestre{{ dividas.length > 1 ? 's' : '' }} consultado{{ dividas.length > 1 ? 's' : '' }}.</template>
        <template v-else>Nenhuma dívida ativa na referência atual da PGFN.</template>
      </p>
      <div v-if="dividas.length && !semDividas" class="table-wrap">
        <table class="data mini">
          <thead>
            <tr>
              <th>Trimestre</th>
              <th class="num">Total</th>
              <th class="num">Inscrições</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="d in dividas" :key="d.referencia">
              <td>{{ rotuloTrimestre(d.referencia) }}</td>
              <td class="num">{{ d.total > 0 ? formatMoney(d.total) : 'Sem dívida' }}</td>
              <td class="num">{{ formatNumber(d.inscricoes) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- Filiais -->
    <section class="card bloco" data-secao="filiais">
      <h3>
        Filiais e unidades do grupo
        <span v-if="filiaisTotal" class="muted">({{ formatNumber(filiaisTotal) }} ativa{{ filiaisTotal > 1 ? 's' : '' }})</span>
      </h3>
      <div v-if="filiais.length" class="table-wrap">
        <table class="data mini">
          <thead>
            <tr>
              <th>CNPJ</th>
              <th>Nome fantasia</th>
              <th>Abertura</th>
              <th>Cidade/UF</th>
              <th class="num">Dívida atual</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="f in filiais" :key="f.cnpj" :class="{ atual: f.cnpj === e.cnpj }">
              <td>
                <span v-if="f.cnpj === e.cnpj" class="mono">{{ mascaraCNPJ(f.cnpj) }}</span>
                <RouterLink v-else class="mono" :to="{ name: 'prospect-company', params: { cnpj: f.cnpj } }">{{ mascaraCNPJ(f.cnpj) }}</RouterLink>
                <span v-if="f.matriz" class="badge matriz" title="Sede (matriz)">matriz</span>
                <span v-if="f.cnpj === e.cnpj" class="muted pequeno"> · esta</span>
              </td>
              <td>{{ f.nome_fantasia || '—' }}</td>
              <td>{{ dataBr(f.abertura) }}</td>
              <td>{{ f.municipio }}/{{ f.uf }}</td>
              <td class="num">{{ f.divida_total && f.divida_total > 0 ? formatMoney(f.divida_total) : 'Não possui' }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="filiaisTotal > filiais.length" class="muted pequeno">Mostrando {{ filiais.length }} de {{ formatNumber(filiaisTotal) }} estabelecimentos ativos.</p>
      </div>
      <p v-else class="muted">Sem outros estabelecimentos ativos com a mesma raiz de CNPJ.</p>
    </section>
  </div>
</template>

<style scoped>
.ficha-secoes {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.pequeno {
  font-size: 12px;
}
.mono {
  font-variant-numeric: tabular-nums;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12.5px;
}
.quebra {
  overflow-wrap: anywhere;
}
h3 {
  margin: 0 0 10px;
  font-size: 15px;
}
.destaques {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.destaque {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--ci-surface);
  border: 1px solid var(--ci-border);
  min-width: 0;
}
.destaque .rotulo {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ci-text-3);
}
.verificados {
  padding: 14px 16px;
  border-left: 4px solid var(--ci-green);
}
.verificados header {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 8px;
  flex-wrap: wrap;
}
.check {
  color: var(--ci-green);
}
.contatos-grade {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 6px;
}
.links {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}
.link-externo {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--ci-border);
  font-size: 12.5px;
  text-decoration: none;
  color: var(--ci-text-2);
}
.link-externo span {
  color: var(--ci-green);
}
.convite {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 14px 16px;
  background: var(--ci-purple-tint);
  border-color: transparent;
}
.convite p {
  margin: 2px 0 0;
}
.cartoes {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
  gap: 12px;
}
.cartao,
.bloco {
  padding: 14px 16px;
  min-width: 0;
}
.lista-contatos {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
dl {
  margin: 0;
  display: grid;
  grid-template-columns: 1fr;
  gap: 2px;
}
dt {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ci-text-3);
  margin-top: 8px;
}
dt:first-child {
  margin-top: 0;
}
dd {
  margin: 0;
  font-size: 13.5px;
  overflow-wrap: anywhere;
}
.abrir-mapa {
  margin-top: 12px;
}
.cnae-principal {
  margin: 0 0 10px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: baseline;
}
.chips-cnae {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip-cnae {
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--ci-bg);
  border: 1px solid var(--ci-border);
  color: var(--ci-text-2);
}
.socios {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}
.socio {
  padding: 10px 12px;
  border: 1px solid var(--ci-border);
  border-radius: 10px;
}
.socio dl {
  margin-top: 6px;
  grid-template-columns: auto 1fr;
  column-gap: 10px;
}
.socio dt {
  margin-top: 0;
  align-self: center;
}
.anos {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 8px;
}
.ano {
  display: flex;
  flex-direction: column;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--ci-border);
  font-size: 13px;
}
.divida-atual {
  margin-bottom: 10px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: baseline;
}
.sem-dividas {
  margin: 0;
  padding: 12px;
  border-radius: 8px;
  background: var(--ci-green-tint);
  color: var(--ci-green);
  font-weight: 500;
  text-align: center;
}
table.mini {
  font-size: 13px;
}
.num {
  text-align: right;
  white-space: nowrap;
}
tr.atual {
  background: var(--ci-purple-tint);
}
.badge.matriz {
  margin-left: 6px;
  font-size: 11px;
  padding: 1px 7px;
}
@media (min-width: 1100px) {
  .cartao[data-secao='contato'] {
    grid-column: span 2;
  }
}
@media (max-width: 900px) {
  .destaques {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 360px) {
  .destaques {
    grid-template-columns: 1fr;
  }
}
@media print {
  .ficha-secoes {
    gap: 8px;
  }
  .card {
    box-shadow: none !important;
    break-inside: avoid;
  }
  .convite,
  .abrir-mapa {
    display: none !important;
  }
  .cartoes {
    grid-template-columns: repeat(3, 1fr);
  }
}
</style>
