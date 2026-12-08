<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { api, foiAbortado } from '../../api'
import { formatContagem, formatNumber } from '../../format'
import { ORDENS, ordemLabels, type Contagem, type EmpresaPrevia, type Filtros, type Ordem, type PreviaResposta } from '../../types-prospeccao'
import ConsultandoBase from './ConsultandoBase.vue'
import EmpresaResultado from './EmpresaResultado.vue'
import type { FormFiltros } from './filtros'
import { alternarCartao, cartoesContato, chipsDoForm, formatPercentual, removerChip, type TipoCartaoContato } from './resultados'

/**
 * Resultado da pesquisa: total da contagem, filtros aplicados (removíveis),
 * ordenação, "Contatos desta pesquisa" (clicar filtra) e as empresas da
 * prévia em cartões. A prévia é gratuita; gerar a lista (com todas ou com as
 * escolhidas) é o que gasta cota e libera exportar e enviar ao CRM.
 */
const props = defineProps<{
  form: FormFiltros
  filtros: Filtros
  ordem: Ordem
  contagem: Contagem | null
  contando?: boolean
  podeGerar?: boolean
  semCota?: boolean
}>()

const emit = defineEmits<{
  voltar: []
  'update:form': [form: FormFiltros]
  gerar: []
  'gerar-cnpjs': [cnpjs: string[]]
  /** A prévia carregou (para guardar a pesquisa recente). */
  carregada: [quantidade: number]
}>()

const itens = ref<EmpresaPrevia[]>([])
const carregando = ref(false)
const erro = ref('')
const ordemIgnorada = ref(false)
const selecionadas = ref<string[]>([])
let controle: AbortController | null = null

const chave = computed(() => `${props.ordem}|${JSON.stringify(props.filtros)}`)

async function carregar() {
  controle?.abort()
  const atual = new AbortController()
  controle = atual
  carregando.value = true
  erro.value = ''
  ordemIgnorada.value = false
  try {
    const r = await api.post<PreviaResposta>('/prospeccao/previa', { filtros: props.filtros, ordem: props.ordem }, { signal: atual.signal })
    itens.value = r?.itens ?? []
    ordemIgnorada.value = !!r?.ordem_aplicada && r.ordem_aplicada !== props.ordem
    emit('carregada', itens.value.length)
  } catch (e: any) {
    if (foiAbortado(e)) return
    erro.value = e?.message || 'não foi possível consultar a base'
    itens.value = []
  } finally {
    if (controle === atual) carregando.value = false
  }
}

watch(chave, () => void carregar(), { immediate: true })
onBeforeUnmount(() => controle?.abort())

function cancelar() {
  controle?.abort()
  carregando.value = false
  if (!itens.value.length) emit('voltar')
}

// ===== Filtros aplicados e contatos =====

const chips = computed(() => chipsDoForm(props.form))
const cartoes = computed(() => cartoesContato(props.contagem, props.form))

function remover(chaveChip: string) {
  emit('update:form', removerChip(props.form, chaveChip))
}

function clicarCartao(tipo: TipoCartaoContato) {
  emit('update:form', alternarCartao(props.form, tipo))
}

function mudarOrdem(evento: Event) {
  const ordem = (evento.target as HTMLSelectElement).value as Ordem
  emit('update:form', { ...props.form, ordem })
}

const total = computed(() => props.contagem?.total ?? null)
const plural = computed(() => (props.contagem && props.contagem.total_modo === 'exato' && props.contagem.total === 1 ? 'resultado' : 'resultados'))

// ===== Seleção para a lista =====

function alternar(cnpj: string) {
  selecionadas.value = selecionadas.value.includes(cnpj) ? selecionadas.value.filter((c) => c !== cnpj) : [...selecionadas.value, cnpj]
}

// Filtro novo, empresas novas: a seleção antiga deixa de valer.
watch(chave, () => {
  selecionadas.value = []
})
</script>

<template>
  <div class="resultados">
    <div class="topo">
      <section class="card resumo" aria-live="polite">
        <div class="total-linha">
          <h2 class="total">
            <template v-if="contagem">
              <strong>{{ formatContagem(contagem) }}</strong> {{ plural }}
            </template>
            <template v-else-if="contando">Contando…</template>
            <template v-else>Resultados</template>
          </h2>
          <span v-if="contando && contagem" class="girando" aria-label="Atualizando a contagem"></span>
        </div>
        <div v-if="chips.length" class="chips-aplicados" aria-label="Filtros aplicados">
          <span v-for="c in chips" :key="c.chave" class="chip active chip-filtro">
            {{ c.rotulo }}
            <button type="button" class="chip-x" :aria-label="`Remover ${c.rotulo}`" @click="remover(c.chave)">×</button>
          </span>
        </div>
        <div class="controles">
          <label class="ordem">
            <span class="muted">Ordenar por</span>
            <select id="rp-ordem" :value="ordem" @change="mudarOrdem">
              <option v-for="o in ORDENS" :key="o" :value="o">{{ ordemLabels[o] }}</option>
            </select>
          </label>
          <div class="botoes">
            <button type="button" class="btn btn-outline btn-sm" @click="emit('voltar')">← Filtros</button>
            <button
              v-if="podeGerar"
              type="button"
              class="btn btn-outline btn-sm"
              :disabled="semCota || !total"
              title="A exportação em CSV sai da lista gerada"
              @click="emit('gerar')"
            >
              Exportar
            </button>
            <button v-if="podeGerar" type="button" class="btn btn-primary btn-sm" :disabled="semCota || !total" @click="emit('gerar')">
              {{ semCota ? 'Cota esgotada' : 'Gerar lista com todas' }}
            </button>
          </div>
        </div>
      </section>

      <section v-if="cartoes.length" class="card contatos-pesquisa" aria-label="Contatos desta pesquisa">
        <header>
          <h3>Contatos desta pesquisa</h3>
          <span class="muted pequeno">Clique num cartão para ver só essas empresas.</span>
        </header>
        <div class="cartoes">
          <button
            v-for="c in cartoes"
            :key="c.tipo"
            type="button"
            class="cartao-contato"
            :class="[c.tipo, { ativo: c.ativo }]"
            :aria-pressed="c.ativo"
            :data-cartao="c.tipo"
            @click="clicarCartao(c.tipo)"
          >
            <span class="rotulo">{{ c.rotulo }}</span>
            <strong class="valor">{{ formatNumber(c.valor) }}</strong>
            <span class="descricao">{{ c.descricao }}</span>
            <span v-if="c.percentual !== null" class="barra" aria-hidden="true"><span :style="{ width: `${Math.min(100, c.percentual)}%` }"></span></span>
            <span v-if="c.percentual !== null" class="pct">{{ formatPercentual(c.percentual) }} da pesquisa</span>
            <span v-if="c.ativo" class="ativo-tag">filtrando · clique para tirar</span>
          </button>
        </div>
      </section>
    </div>

    <div v-if="selecionadas.length && podeGerar" class="barra-selecao card" role="region" aria-label="Empresas escolhidas">
      <span><strong>{{ selecionadas.length }}</strong> empresa{{ selecionadas.length > 1 ? 's' : '' }} escolhida{{ selecionadas.length > 1 ? 's' : '' }}</span>
      <div class="botoes">
        <button type="button" class="btn btn-outline btn-sm" @click="selecionadas = []">Limpar</button>
        <button type="button" class="btn btn-primary btn-sm" :disabled="semCota" @click="emit('gerar-cnpjs', [...selecionadas])">Gerar lista com as escolhidas</button>
      </div>
    </div>

    <div v-if="ordemIgnorada" class="faixa amber aviso">Muitas empresas para esta ordenação; mostrando os melhores contatos.</div>

    <p v-if="erro" class="error-text" role="alert">
      {{ erro }}
      <button type="button" class="btn btn-outline btn-sm" @click="carregar">Tentar de novo</button>
    </p>
    <div v-else-if="!carregando && !itens.length" class="card empty-state">
      <strong>Nenhuma empresa</strong>
      Nenhuma empresa ativa casa com estes filtros. Tire um filtro acima ou volte aos filtros.
    </div>

    <template v-if="itens.length">
      <div class="cabecalho-lista muted">
        <span>Empresa e dados cadastrais</span>
        <span>Contatos</span>
      </div>
      <div class="lista" :class="{ atualizando: carregando }">
        <EmpresaResultado
          v-for="e in itens"
          :key="e.cnpj"
          :empresa="e"
          :pode-selecionar="podeGerar && !semCota"
          :selecionada="selecionadas.includes(e.cnpj)"
          @alternar="alternar"
        />
      </div>
      <p class="muted rodape-lista">
        Mostrando {{ itens.length }} empresa{{ itens.length > 1 ? 's' : '' }} de amostra<template v-if="contagem"> de {{ formatContagem(contagem) }}</template>.
        A lista gerada traz todas, com telefones, e-mails e sócios.
      </p>
    </template>

    <ConsultandoBase :aberto="carregando" @cancelar="cancelar" />
  </div>
</template>

<style scoped>
.resultados {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.topo {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr);
  gap: 14px;
  align-items: start;
}
.topo > :only-child {
  grid-column: 1 / -1;
}
.resumo {
  padding: 16px 18px;
  border-left: 4px solid var(--ci-purple);
}
.total-linha {
  display: flex;
  align-items: center;
  gap: 8px;
}
.total {
  margin: 0;
  font-size: 18px;
  font-weight: 500;
}
.total strong {
  font-variant-numeric: tabular-nums;
}
.chips-aplicados {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 10px 0 0;
}
.chip-filtro {
  white-space: normal;
  cursor: default;
}
.controles {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  margin-top: 12px;
}
.ordem {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 8px;
  font-size: 13px;
}
.ordem select {
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid var(--ci-border);
  background: var(--ci-surface);
  font: inherit;
}
.botoes {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.contatos-pesquisa {
  padding: 14px 16px;
}
.contatos-pesquisa header {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px;
  margin-bottom: 10px;
}
.contatos-pesquisa h3 {
  margin: 0;
  font-size: 15px;
}
.pequeno {
  font-size: 12px;
}
.cartoes {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(112px, 1fr));
  gap: 8px;
}
.cartao-contato {
  --cor: var(--ci-purple);
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--ci-border);
  background: var(--ci-surface);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.12s,
    background 0.12s;
}
.cartao-contato.celular {
  --cor: var(--ci-green);
}
.cartao-contato.fixo,
.cartao-contato.email_corporativo,
.cartao-contato.email {
  --cor: var(--ci-blue);
}
.cartao-contato.divida {
  --cor: var(--ci-amber);
}
.cartao-contato:hover,
.cartao-contato:focus-visible {
  border-color: var(--cor);
}
.cartao-contato.ativo {
  border-color: var(--cor);
  box-shadow: 0 0 0 1px var(--cor);
}
.cartao-contato .rotulo {
  font-size: 12px;
  font-weight: 600;
  color: var(--ci-text-2);
}
.cartao-contato .valor {
  font-size: 20px;
  font-variant-numeric: tabular-nums;
}
.cartao-contato .descricao,
.cartao-contato .pct,
.cartao-contato .ativo-tag {
  font-size: 11.5px;
  color: var(--ci-text-3);
}
.cartao-contato .ativo-tag {
  color: var(--cor);
}
.barra {
  width: 100%;
  height: 4px;
  border-radius: 999px;
  background: var(--ci-bg);
  overflow: hidden;
  margin-top: 4px;
}
.barra span {
  display: block;
  height: 100%;
  background: var(--cor);
}
.barra-selecao {
  position: sticky;
  top: 8px;
  z-index: 15;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  background: var(--ci-purple-tint);
  border-color: var(--ci-purple);
}
.aviso {
  margin: 0;
}
.cabecalho-lista {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr);
  gap: 18px;
  padding: 0 18px;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.lista {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.lista.atualizando {
  opacity: 0.55;
}
.rodape-lista {
  font-size: 12.5px;
  text-align: center;
  margin: 4px 0 0;
}
.girando {
  display: inline-block;
  width: 12px;
  height: 12px;
  border: 2px solid var(--ci-border);
  border-top-color: var(--ci-purple);
  border-radius: 50%;
  animation: gira 0.7s linear infinite;
}
@keyframes gira {
  to {
    transform: rotate(360deg);
  }
}
@media (max-width: 1000px) {
  .topo {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 760px) {
  .cabecalho-lista {
    display: none;
  }
  .cartoes {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .cartao-contato {
    padding: 8px 10px;
  }
  .cartao-contato .descricao {
    display: none;
  }
  .cartao-contato .valor {
    font-size: 17px;
  }
  .controles,
  .botoes {
    width: 100%;
  }
  .botoes .btn {
    flex: 1 1 auto;
  }
}
</style>
