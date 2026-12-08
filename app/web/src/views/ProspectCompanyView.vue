<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, foiAbortado } from '../api'
import { formatDateTime, mascaraCNPJ } from '../format'
import { useAuthStore } from '../stores/auth'
import { useToastStore } from '../stores/toast'
import { regimeEmpresaLabels, type Cota, type CriarListaResposta, type FichaEmpresa, type ResumoPlataforma } from '../types-prospeccao'
import FichaEmpresaSecoes from '../components/prospeccao/FichaEmpresaSecoes.vue'
import GerarListaDialog from '../components/prospeccao/GerarListaDialog.vue'
import { copiarTexto } from '../components/leads/util'
import { dataBr, regimesPorAno, rotuloReferencia, rotuloRegime } from '../components/prospeccao/ficha'

/**
 * Ficha da empresa na base pública (/prospeccao/empresas/:cnpj): tudo o que a
 * base sabe do CNPJ, o que o CRM já tem dele (empresa, lead, listas) e o
 * último enriquecimento guardado. Imprimível.
 */
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()

const podeGerenciar = computed(() => auth.can('prospecting.manage'))

const cnpj = computed(() => String(route?.params?.cnpj ?? '').replace(/[^0-9A-Za-z]/g, '').toUpperCase())

const ficha = ref<FichaEmpresa | null>(null)
const carregando = ref(false)
const erro = ref('')
const naoEncontrada = ref(false)
const consultadaEm = ref<Date | null>(null)
let controle: AbortController | null = null

async function carregar() {
  if (!cnpj.value) return
  controle?.abort()
  controle = new AbortController()
  carregando.value = true
  erro.value = ''
  naoEncontrada.value = false
  try {
    ficha.value = await api.get<FichaEmpresa>(`/prospeccao/empresas/${encodeURIComponent(cnpj.value)}`, { signal: controle.signal })
    consultadaEm.value = new Date()
  } catch (e: any) {
    if (foiAbortado(e)) return
    ficha.value = null
    if (e?.status === 404) naoEncontrada.value = true
    else erro.value = e?.message || 'não foi possível abrir a ficha'
  } finally {
    carregando.value = false
  }
}

// Filial aberta pela tabela usa a mesma rota: recarrega a cada CNPJ.
watch(cnpj, () => void carregar(), { immediate: true })

const empresa = computed(() => ficha.value?.empresa ?? null)
const crm = computed(() => {
  const c = ficha.value?.crm
  return { company_id: c?.company_id ?? null, lead_id: c?.lead_id ?? null, listas: c?.listas ?? [] }
})
const enriquecimento = computed(() => ficha.value?.enriquecimento ?? null)

const titulo = computed(() => empresa.value?.razao_social || mascaraCNPJ(cnpj.value))
const regime = computed(() => {
  const e = empresa.value
  if (!e) return ''
  if (e.regime) return regimeEmpresaLabels[e.regime] ?? rotuloRegime(e.regime)
  return e.simples ? 'Simples Nacional' : ''
})
const temDivida = computed(() => (empresa.value?.divida?.total ?? 0) > 0)

const copiado = ref(false)
async function copiarCnpj() {
  if (await copiarTexto(cnpj.value)) {
    copiado.value = true
    setTimeout(() => (copiado.value = false), 1600)
  }
}

function imprimir() {
  window.print()
}

function voltar() {
  if (typeof window !== 'undefined' && window.history.length > 1) router?.back()
  else void router?.push({ name: 'prospecting' })
}

// ===== Fontes =====

const fontes = computed(() => {
  const e = empresa.value
  if (!e) return [] as { nome: string; referencia: string }[]
  const lista: { nome: string; referencia: string }[] = []
  if (e.referencia) lista.push({ nome: 'Receita Federal (dados abertos do CNPJ)', referencia: rotuloReferencia(e.referencia) })
  const pgfn = e.divida?.referencia || [...(e.dividas_historico ?? [])].sort((a, b) => b.referencia.localeCompare(a.referencia))[0]?.referencia
  if (pgfn) lista.push({ nome: 'PGFN (dívida ativa da União)', referencia: rotuloReferencia(pgfn) })
  const anos = regimesPorAno(e.regimes_historico)
  if (anos.length) lista.push({ nome: 'Receita Federal (regimes tributários)', referencia: `até ${anos[anos.length - 1].ano}` })
  if (enriquecimento.value) {
    lista.push({
      nome: enriquecimento.value.provedor === 'wholead' ? 'Who Lead (enriquecimento)' : `${enriquecimento.value.provedor} (enriquecimento)`,
      referencia: dataBr(enriquecimento.value.consultado_em?.slice(0, 10))
    })
  }
  return lista
})

// ===== Gerar lista com esta empresa (para enriquecer e enviar ao CRM) =====

const gerarAberto = ref(false)
const cota = ref<Cota>({ mes: '', limite: 0, usado: 0, restante: 0 })

async function abrirGerar() {
  try {
    const r = await api.get<ResumoPlataforma>('/prospeccao')
    if (r?.cota) cota.value = r.cota
  } catch {
    /* o diálogo mostra a cota zerada e o servidor decide */
  }
  gerarAberto.value = true
}

function listaCriada(r: CriarListaResposta) {
  gerarAberto.value = false
  toast.push(`Lista "${r.lista.nome}" criada; gerando…`)
  void router?.push({ name: 'prospect-list', params: { id: String(r.lista.id) } })
}
</script>

<template>
  <div class="page ficha-empresa">
    <div class="topo nao-imprimir">
      <button type="button" class="btn btn-outline btn-sm" @click="voltar">← Voltar</button>
      <div class="acoes">
        <button type="button" class="btn btn-outline btn-sm" :disabled="!empresa" @click="imprimir">Imprimir</button>
      </div>
    </div>

    <div v-if="carregando && !ficha" class="card carregando" role="status">
      <span class="girando" aria-hidden="true"></span>
      Consultando a base atualizada…
    </div>

    <div v-else-if="naoEncontrada" class="card empty-state">
      <strong>Empresa não encontrada</strong>
      O CNPJ {{ mascaraCNPJ(cnpj) }} não está entre as empresas ativas da base pública.
    </div>

    <div v-else-if="erro" class="card empty-state">
      <strong>Não foi possível abrir a ficha</strong>
      {{ erro }}
      <div class="tentar"><button type="button" class="btn btn-outline btn-sm" @click="carregar">Tentar de novo</button></div>
    </div>

    <template v-else-if="empresa">
      <header class="card cabecalho">
        <div class="identidade">
          <h1>{{ titulo }}</h1>
          <p v-if="empresa.nome_fantasia" class="fantasia">{{ empresa.nome_fantasia }}</p>
          <div class="linha-cnpj">
            <button type="button" class="cnpj" :title="'Copiar CNPJ'" @click="copiarCnpj">
              {{ mascaraCNPJ(empresa.cnpj) }}
              <span class="copiar">{{ copiado ? 'Copiado' : 'Copiar' }}</span>
            </button>
            <span class="badge green">Ativa</span>
            <span class="badge gray">{{ empresa.matriz ? 'Matriz' : 'Filial' }}</span>
            <span v-if="temDivida" class="badge amber">Com dívida ativa</span>
            <span v-else class="badge green">Sem dívida ativa</span>
            <span v-if="regime" class="badge blue">{{ regime }}</span>
            <span v-if="empresa.pessoa_fisica" class="badge amber" title="MEI ou empresário individual: a LGPD se aplica ao contato">Pessoa física</span>
          </div>
        </div>
        <div class="crm" data-secao="crm">
          <span class="crm-titulo">No seu CRM</span>
          <template v-if="crm.company_id || crm.lead_id || crm.listas.length">
            <RouterLink v-if="crm.company_id" class="badge green" :to="`/empresas/${crm.company_id}`">Já é empresa do CRM</RouterLink>
            <RouterLink v-if="crm.lead_id" class="badge blue" :to="{ path: '/leads', query: { lead: String(crm.lead_id) } }">Lead de prospecção</RouterLink>
            <RouterLink
              v-for="l in crm.listas"
              :key="l.id"
              class="badge gray"
              :to="{ name: 'prospect-list', params: { id: String(l.id) } }"
            >
              Lista: {{ l.nome }}
            </RouterLink>
          </template>
          <span v-else class="muted pequeno">Ainda não está no CRM nem em listas.</span>
        </div>
      </header>

      <div v-if="empresa.pessoa_fisica" class="faixa amber aviso-pf">
        Pessoa física (MEI ou empresário individual): use o contato só para a oferta à empresa e respeite pedidos de não contato.
      </div>

      <FichaEmpresaSecoes :empresa="empresa" :enriquecimento="enriquecimento">
        <template #enriquecer>
          <div class="cta-enriquecer nao-imprimir">
            <RouterLink v-if="crm.listas.length" class="btn btn-primary btn-sm" :to="{ name: 'prospect-list', params: { id: String(crm.listas[0].id) } }">
              Enriquecer pela lista
            </RouterLink>
            <RouterLink v-else-if="crm.company_id" class="btn btn-primary btn-sm" :to="`/empresas/${crm.company_id}`">Enriquecer na empresa do CRM</RouterLink>
            <button v-else-if="podeGerenciar" type="button" class="btn btn-primary btn-sm" @click="abrirGerar">Gerar lista para enriquecer</button>
            <span v-else class="muted pequeno">Peça a quem gerencia a prospecção para enriquecer esta empresa.</span>
          </div>
        </template>
      </FichaEmpresaSecoes>

      <footer class="rodape">
        <div class="fontes">
          <span class="muted">Fontes:</span>
          <span v-for="f in fontes" :key="f.nome" class="fonte">
            {{ f.nome }} <span class="muted">({{ f.referencia }})</span>
          </span>
        </div>
        <div class="consulta">
          <span class="muted">Consultado em {{ formatDateTime(consultadaEm?.toISOString()) }}</span>
          <button type="button" class="btn btn-outline btn-sm nao-imprimir" @click="imprimir">Imprimir</button>
        </div>
      </footer>

      <GerarListaDialog
        :open="gerarAberto"
        :filtros="{ cnpjs: [empresa.cnpj] }"
        ordem="relevancia"
        :nome-sugerido="empresa.nome_fantasia || empresa.razao_social"
        :contagem="null"
        :cota="cota"
        @close="gerarAberto = false"
        @criada="listaCriada"
        @cota="(c) => (cota = c)"
      />
    </template>
  </div>
</template>

<style scoped>
.topo {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  gap: 8px;
}
.acoes {
  display: flex;
  gap: 8px;
}
.carregando {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 28px;
  justify-content: center;
  color: var(--ci-text-2);
}
.girando {
  display: inline-block;
  width: 16px;
  height: 16px;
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
.tentar {
  margin-top: 12px;
}
.cabecalho {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding: 18px 20px;
  margin-bottom: 14px;
}
.identidade {
  min-width: 0;
  flex: 1 1 420px;
}
h1 {
  margin: 0;
  font-size: 21px;
  line-height: 1.25;
  overflow-wrap: anywhere;
}
.fantasia {
  margin: 2px 0 0;
  color: var(--ci-text-2);
}
.linha-cnpj {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  margin-top: 10px;
}
.cnpj {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid var(--ci-purple);
  background: var(--ci-purple-tint);
  color: var(--ci-purple-dark);
  font: inherit;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
}
.copiar {
  font-size: 11px;
  font-weight: 500;
  opacity: 0.8;
}
.crm {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  min-width: 200px;
}
.crm-titulo {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ci-text-3);
}
.crm a {
  text-decoration: none;
}
.pequeno {
  font-size: 12px;
}
.aviso-pf {
  margin-bottom: 14px;
}
.cta-enriquecer {
  display: flex;
  align-items: center;
  gap: 8px;
}
.rodape {
  margin-top: 16px;
  padding: 12px 4px;
  border-top: 1px solid var(--ci-border);
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 10px;
  font-size: 12.5px;
}
.fontes {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 14px;
}
.consulta {
  display: flex;
  align-items: center;
  gap: 10px;
}
@media print {
  .cabecalho {
    box-shadow: none !important;
    border: none;
    padding: 0 0 8px;
  }
  .cnpj {
    border: none;
    background: none;
    padding: 0;
  }
  .copiar {
    display: none;
  }
}
</style>
