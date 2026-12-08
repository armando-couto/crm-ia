<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatMoney, mascaraCNPJ } from '../../format'
import { porteLabels, regimeEmpresaLabels, type EmpresaPrevia } from '../../types-prospeccao'
import { copiarTexto } from '../leads/util'
import { formatarCnae } from './filtros'
import { dataBr, idadeEmAnos, mapaUrl, rotuloIdade } from './ficha'

/**
 * Cartão de uma empresa no resultado da pesquisa. À esquerda, a identidade
 * (razão social, CNPJ, selos, cidade, abertura, atividade, sócios); à
 * direita, que contatos a empresa tem, mapa e a ficha completa. A prévia é
 * gratuita e não traz os números nem os nomes: eles aparecem na ficha e na
 * lista gerada.
 */
const props = defineProps<{ empresa: EmpresaPrevia; selecionada?: boolean; podeSelecionar?: boolean }>()
const emit = defineEmits<{ alternar: [cnpj: string] }>()

const e = computed(() => props.empresa)
const idade = computed(() => idadeEmAnos(e.value.abertura))
const regime = computed(() => (e.value.regime ? (regimeEmpresaLabels[e.value.regime] ?? e.value.regime) : ''))
const mapa = computed(() => mapaUrl(`${e.value.municipio} - ${e.value.uf}`, e.value.nome_fantasia || e.value.razao_social))

const canais = computed(() => [
  { chave: 'celular', rotulo: 'Celular', tem: e.value.tem_celular },
  { chave: 'fixo', rotulo: 'Telefone', tem: e.value.tem_telefone && !e.value.tem_celular },
  { chave: 'email', rotulo: 'E-mail', tem: e.value.tem_email }
])
const semContato = computed(() => !e.value.tem_celular && !e.value.tem_telefone && !e.value.tem_email)

const copiado = ref(false)
async function copiarCnpj() {
  if (await copiarTexto(e.value.cnpj)) {
    copiado.value = true
    setTimeout(() => (copiado.value = false), 1600)
  }
}
</script>

<template>
  <article class="card empresa-resultado" :class="{ selecionada }" data-empresa>
    <div class="identidade">
      <h3 class="razao">{{ e.razao_social }}</h3>
      <p v-if="e.nome_fantasia" class="fantasia">{{ e.nome_fantasia }}</p>
      <div class="selos">
        <button type="button" class="cnpj" :title="'Copiar CNPJ'" @click="copiarCnpj">
          {{ mascaraCNPJ(e.cnpj) }}
          <span class="copiar">{{ copiado ? 'Copiado' : 'Copiar' }}</span>
        </button>
        <span class="badge green">Ativa</span>
        <span v-if="e.tem_divida" class="badge amber">Com dívida ativa</span>
        <span v-else class="badge green leve">Sem dívida ativa</span>
        <span v-if="regime" class="badge blue regime">{{ regime }}</span>
        <span v-if="e.mei" class="badge gray">MEI</span>
        <span v-if="e.pessoa_fisica" class="badge amber" title="MEI ou empresário individual: pessoa física">PF</span>
      </div>
      <ul class="fatos">
        <li><span class="ico" aria-hidden="true">⌖</span>{{ e.municipio }}/{{ e.uf }}</li>
        <li v-if="e.abertura">
          <span class="ico" aria-hidden="true">◷</span>Aberta em {{ dataBr(e.abertura) }}<span v-if="idade !== null" class="muted"> ({{ rotuloIdade(idade) }})</span>
        </li>
        <li><span class="ico" aria-hidden="true">▣</span>{{ porteLabels[e.porte] }}<span v-if="e.capital" class="muted"> · capital {{ formatMoney(e.capital) }}</span></li>
      </ul>
      <p class="cnae"><strong>CNAE {{ formatarCnae(e.cnae.codigo) }}</strong> {{ e.cnae.descricao }}</p>
      <p class="socios muted">
        {{ e.socios_qtd ? `${e.socios_qtd} sócio${e.socios_qtd > 1 ? 's' : ''} na Receita` : 'Sem sócios informados' }}
      </p>
      <div v-if="podeSelecionar" class="acao-lista">
        <button type="button" class="btn btn-sm" :class="selecionada ? 'btn-primary' : 'btn-outline'" :aria-pressed="!!selecionada" @click="emit('alternar', e.cnpj)">
          {{ selecionada ? '✓ Na sua lista' : '+ Adicionar à lista' }}
        </button>
      </div>
    </div>

    <div class="contatos">
      <span class="titulo-coluna">Contatos</span>
      <ul class="canais">
        <li v-for="c in canais.filter((x) => x.chave !== 'fixo' || x.tem)" :key="c.chave" :class="{ tem: c.tem }">
          <span class="marca" aria-hidden="true">{{ c.tem ? '✓' : '–' }}</span>
          {{ c.rotulo }}
          <span class="muted">{{ c.tem ? 'disponível' : 'não informado' }}</span>
        </li>
      </ul>
      <p class="muted dica">{{ semContato ? 'Sem contato na base; o enriquecimento pode encontrar.' : 'Os números e e-mails aparecem na ficha e na lista gerada.' }}</p>
      <div class="links">
        <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'prospect-company', params: { cnpj: e.cnpj } }">Ver ficha</RouterLink>
        <a class="btn btn-outline btn-sm" :href="mapa" target="_blank" rel="noopener noreferrer">Mapa ↗</a>
      </div>
    </div>
  </article>
</template>

<style scoped>
.empresa-resultado {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr);
  gap: 18px;
  padding: 16px 18px;
  transition: border-color 0.12s;
}
.empresa-resultado.selecionada {
  border-color: var(--ci-purple);
  box-shadow: 0 0 0 1px var(--ci-purple);
}
.razao {
  margin: 0;
  font-size: 15px;
  line-height: 1.3;
  overflow-wrap: anywhere;
}
.fantasia {
  margin: 2px 0 0;
  font-size: 13px;
  color: var(--ci-text-2);
}
.selos {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  margin: 8px 0;
}
.selos .badge {
  font-size: 11.5px;
}
.badge.leve {
  opacity: 0.85;
}
.cnpj {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: 7px;
  border: 1px solid var(--ci-purple);
  background: var(--ci-purple-tint);
  color: var(--ci-purple-dark);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
}
.copiar {
  font-size: 10.5px;
  font-weight: 500;
  opacity: 0.8;
}
.fatos {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
  font-size: 13px;
}
.ico {
  margin-right: 5px;
  color: var(--ci-text-3);
}
.cnae {
  margin: 8px 0 2px;
  font-size: 13px;
}
.socios {
  margin: 0;
  font-size: 12.5px;
}
.acao-lista {
  margin-top: 10px;
}
.contatos {
  border-left: 1px solid var(--ci-border);
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}
.titulo-coluna {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--ci-text-3);
}
.canais {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 13.5px;
}
.canais li {
  display: flex;
  gap: 6px;
  align-items: baseline;
  color: var(--ci-text-3);
}
.canais li.tem {
  color: var(--ci-text);
}
.marca {
  width: 14px;
  text-align: center;
}
.tem .marca {
  color: var(--ci-green);
  font-weight: 700;
}
.dica {
  margin: 0;
  font-size: 12px;
}
.links {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: auto;
}
@media (max-width: 760px) {
  .empresa-resultado {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  .contatos {
    border-left: none;
    border-top: 1px solid var(--ci-border);
    padding: 12px 0 0;
  }
}
</style>
