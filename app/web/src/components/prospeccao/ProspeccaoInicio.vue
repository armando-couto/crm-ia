<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import { formatCompact, formatContagem, formatDateTime, formatNumber } from '../../format'
import { ordemLabels, type EstatisticasBase, type PesquisaRecente, type ResumoPlataforma } from '../../types-prospeccao'
import BuscaRapida from './BuscaRapida.vue'
import { dataBr, formatVariacao, linhaDoTempo, rotuloReferencia, type EventoBase } from './ficha'
import { resumoFiltros, type FormFiltros } from './filtros'

/**
 * Início da prospecção: busca rápida, os números da base com a variação
 * desde a versão anterior, as últimas pesquisas do usuário e a linha do tempo
 * das atualizações da base (só com as datas de referência informadas).
 */
const props = defineProps<{
  resumo: ResumoPlataforma
  bloqueado?: boolean
  pesquisas: PesquisaRecente[]
}>()

const emit = defineEmits<{
  pesquisar: [form: FormFiltros]
  filtros: [form: FormFiltros]
  repetir: [pesquisa: PesquisaRecente]
  editar: [pesquisa: PesquisaRecente]
}>()

const estatisticas = ref<EstatisticasBase | null>(null)
const carregandoNumeros = ref(true)

onMounted(async () => {
  try {
    const r = await api.get<EstatisticasBase>('/prospeccao/estatisticas')
    estatisticas.value = r && typeof r.empresas_ativas === 'number' ? r : null
  } catch {
    estatisticas.value = null
  } finally {
    carregandoNumeros.value = false
  }
})

interface Numero {
  chave: string
  rotulo: string
  valor: string
  variacao: ReturnType<typeof formatVariacao>
  titulo?: string
}

const numeros = computed<Numero[]>(() => {
  const e = estatisticas.value
  if (!e) {
    // Sem as estatísticas, o resumo da plataforma ainda dá o total de ativas.
    const total = props.resumo.base?.empresas
    return total ? [{ chave: 'empresas_ativas', rotulo: 'Empresas ativas', valor: formatNumber(total), variacao: null }] : []
  }
  return [
    { chave: 'empresas_ativas', rotulo: 'Empresas ativas', valor: formatNumber(e.empresas_ativas), variacao: formatVariacao(e.variacao?.empresas_ativas) },
    { chave: 'socios', rotulo: 'Sócios', valor: formatNumber(e.socios), variacao: formatVariacao(e.variacao?.socios) },
    {
      chave: 'empresas_com_divida',
      rotulo: 'Com dívida ativa',
      valor: formatNumber(e.empresas_com_divida),
      variacao: formatVariacao(e.variacao?.empresas_com_divida)
    },
    {
      chave: 'divida_total',
      rotulo: 'Dívida ativa somada',
      valor: `R$ ${formatCompact(e.divida_total)}`,
      variacao: null,
      titulo: e.divida_total.toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' })
    }
  ]
})

const eventos = computed<EventoBase[]>(() => {
  if (estatisticas.value) return linhaDoTempo(estatisticas.value)
  const b = props.resumo.base
  const lista: EventoBase[] = []
  if (b?.referencia_cnpj)
    lista.push({ chave: 'cnpj', data: null, titulo: 'Cadastro de empresas (Receita Federal)', texto: `Referência de ${rotuloReferencia(b.referencia_cnpj)}.` })
  if (b?.referencia_pgfn)
    lista.push({ chave: 'pgfn', data: null, titulo: 'Dívida ativa da União (PGFN)', texto: `Referência do ${rotuloReferencia(b.referencia_pgfn)}.` })
  return lista
})

const ultima = computed(() => props.pesquisas[0] ?? null)
const anteriores = computed(() => props.pesquisas.slice(1, 6))

function totalDe(p: PesquisaRecente): string {
  if (p.total === null) return '—'
  return formatContagem({ total: p.total, total_modo: p.total_modo ?? 'exato' })
}

function dataEvento(ev: EventoBase): string {
  if (!ev.data) return ''
  return ev.data.length > 10 ? formatDateTime(ev.data) : dataBr(ev.data)
}
</script>

<template>
  <div class="inicio">
    <section class="card heroi">
      <h2>Que empresas você quer encontrar hoje?</h2>
      <p class="muted sub">Escolha o segmento e o lugar. A contagem e a prévia são grátis; só a lista gerada usa a cota.</p>
      <BuscaRapida :disabled="bloqueado" @pesquisar="(f) => emit('pesquisar', f)" @filtros="(f) => emit('filtros', f)" />
    </section>

    <section class="numeros" aria-label="Números da base">
      <div v-if="carregandoNumeros && !numeros.length" class="card numero carregando muted">Carregando os números da base…</div>
      <div v-for="n in numeros" :key="n.chave" class="card numero" :data-numero="n.chave" :title="n.titulo">
        <span v-if="n.variacao" class="variacao" :class="n.variacao.direcao">
          <span aria-hidden="true">{{ n.variacao.direcao === 'sobe' ? '▲' : n.variacao.direcao === 'desce' ? '▼' : '■' }}</span>
          {{ n.variacao.texto }}
          <span class="sr-only">em relação à versão anterior da base</span>
        </span>
        <strong class="valor">{{ n.valor }}</strong>
        <span class="rotulo">{{ n.rotulo }}</span>
      </div>
    </section>

    <div class="colunas">
      <section class="card pesquisas" aria-label="Suas últimas pesquisas">
        <h3>Sua última pesquisa</h3>
        <template v-if="ultima">
          <div class="ultima" data-pesquisa="ultima">
            <div class="ultima-texto">
              <strong>{{ ultima.resumo || resumoFiltros(ultima.filtros) || 'Pesquisa sem título' }}</strong>
              <span class="muted pequeno">{{ resumoFiltros(ultima.filtros) }}</span>
              <dl>
                <dt>Quando</dt>
                <dd>{{ formatDateTime(ultima.criada_em) }}</dd>
                <dt>Resultado</dt>
                <dd>{{ totalDe(ultima) }} empresas</dd>
                <dt>Ordem</dt>
                <dd>{{ ordemLabels[ultima.ordem] ?? ultima.ordem }}</dd>
              </dl>
            </div>
            <div class="ultima-acoes">
              <button type="button" class="btn btn-primary btn-sm" :disabled="bloqueado" @click="emit('repetir', ultima)">Ver resultados</button>
              <button type="button" class="btn btn-outline btn-sm" :disabled="bloqueado" @click="emit('editar', ultima)">Editar filtros</button>
            </div>
          </div>
          <ul v-if="anteriores.length" class="anteriores">
            <li v-for="p in anteriores" :key="p.id">
              <button type="button" class="anterior" :disabled="bloqueado" @click="emit('repetir', p)">
                <span class="nome">{{ p.resumo || resumoFiltros(p.filtros) }}</span>
                <span class="muted pequeno">{{ totalDe(p) }} · {{ formatDateTime(p.criada_em) }}</span>
              </button>
            </li>
          </ul>
        </template>
        <p v-else class="muted vazio">Suas pesquisas aparecem aqui para você repetir com um clique.</p>
      </section>

      <section class="card linha-tempo" aria-label="Atualizações da base">
        <h3>Atualizações da base</h3>
        <ol v-if="eventos.length">
          <li v-for="ev in eventos" :key="ev.chave" :data-evento="ev.chave">
            <span class="ponto" aria-hidden="true"></span>
            <div>
              <strong>{{ ev.titulo }}</strong>
              <span v-if="dataEvento(ev)" class="muted pequeno"> · {{ dataEvento(ev) }}</span>
              <p class="muted">{{ ev.texto }}</p>
            </div>
          </li>
        </ol>
        <p v-else class="muted vazio">As datas de referência aparecem aqui depois da primeira carga.</p>
      </section>
    </div>
  </div>
</template>

<style scoped>
.inicio {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.heroi {
  padding: 24px;
  text-align: center;
  background: linear-gradient(160deg, var(--ci-purple-tint), var(--ci-surface) 70%);
}
.heroi h2 {
  margin: 0;
  font-size: 22px;
}
.sub {
  margin: 6px auto 18px;
  max-width: 560px;
  font-size: 13.5px;
}
.numeros {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 10px;
}
.numero {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 14px 12px;
  text-align: center;
}
.numero.carregando {
  grid-column: 1 / -1;
}
.numero .valor {
  font-size: 20px;
  font-variant-numeric: tabular-nums;
}
.numero .rotulo {
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ci-text-3);
}
.variacao {
  font-size: 12px;
  font-weight: 600;
  display: inline-flex;
  gap: 3px;
  align-items: center;
}
.variacao.sobe {
  color: var(--ci-green);
}
.variacao.desce {
  color: var(--ci-red);
}
.variacao.igual {
  color: var(--ci-text-3);
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
}
.colunas {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}
h3 {
  margin: 0 0 12px;
  font-size: 15px;
}
.pesquisas,
.linha-tempo {
  padding: 16px 18px;
}
.ultima {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 12px;
  border-radius: 10px;
  border: 1px solid var(--ci-border);
}
.ultima-texto {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1 1 240px;
}
.ultima dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 2px 10px;
  margin: 8px 0 0;
  font-size: 13px;
}
.ultima dt {
  color: var(--ci-text-3);
}
.ultima dd {
  margin: 0;
}
.ultima-acoes {
  display: flex;
  flex-direction: column;
  gap: 6px;
  justify-content: center;
}
.anteriores {
  list-style: none;
  margin: 10px 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.anterior {
  width: 100%;
  display: flex;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding: 8px 10px;
  border: none;
  border-radius: 8px;
  background: var(--ci-bg);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}
.anterior:hover:not(:disabled) {
  background: var(--ci-purple-tint);
}
.anterior .nome {
  font-weight: 500;
  min-width: 0;
  overflow-wrap: anywhere;
}
.pequeno {
  font-size: 12px;
}
.vazio {
  margin: 0;
  font-size: 13px;
}
.linha-tempo ol {
  list-style: none;
  margin: 0;
  padding: 0 0 0 6px;
  border-left: 2px solid var(--ci-border);
}
.linha-tempo li {
  position: relative;
  display: flex;
  gap: 10px;
  padding: 0 0 14px 14px;
}
.linha-tempo li:last-child {
  padding-bottom: 0;
}
.ponto {
  position: absolute;
  left: -8px;
  top: 4px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--ci-purple);
  border: 2px solid var(--ci-surface);
}
.linha-tempo p {
  margin: 2px 0 0;
  font-size: 13px;
}
@media (max-width: 900px) {
  .colunas {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 640px) {
  .heroi {
    padding: 16px;
  }
  .heroi h2 {
    font-size: 19px;
  }
  .ultima-acoes {
    flex-direction: row;
    width: 100%;
  }
  .ultima-acoes .btn {
    flex: 1;
  }
}
</style>
