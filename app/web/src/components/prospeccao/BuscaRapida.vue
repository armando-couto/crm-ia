<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '../../api'
import type { Catalogo, CatalogoUf } from '../../types-prospeccao'
import CidadePicker from './CidadePicker.vue'
import CnaePicker from './CnaePicker.vue'
import { buscaRapidaPronta, formDaBuscaRapida, type BuscaRapidaValor } from './resultados'
import type { FormFiltros } from './filtros'

/**
 * Busca rápida do início: segmento (CNAE), estado e cidades. "Gerar lista"
 * mostra as empresas (prévia gratuita e contagem) antes de gastar cota;
 * "Todos os filtros" leva o que já foi escolhido para o formulário completo.
 */
defineProps<{ disabled?: boolean }>()
const emit = defineEmits<{ pesquisar: [form: FormFiltros]; filtros: [form: FormFiltros] }>()

const SIGLAS = 'AC AL AM AP BA CE DF ES GO MA MG MS MT PA PB PE PI PR RJ RN RO RR RS SC SE SP TO'.split(' ')

const valor = ref<BuscaRapidaValor>({ cnaes: [], uf: '', municipios: [] })
const ufsCatalogo = ref<CatalogoUf[]>([])
const ufs = computed(() =>
  ufsCatalogo.value.length ? [...ufsCatalogo.value].sort((a, b) => a.uf.localeCompare(b.uf)) : SIGLAS.map((uf) => ({ uf, nome: uf, empresas: 0 }))
)
const ufsDaCidade = computed(() => (valor.value.uf ? [valor.value.uf] : []))
const pronta = computed(() => buscaRapidaPronta(valor.value))

// Trocar o estado tira as cidades de outros estados.
watch(
  () => valor.value.uf,
  (uf) => {
    if (uf) valor.value.municipios = valor.value.municipios.filter((m) => !m.uf || m.uf === uf)
  }
)

onMounted(async () => {
  try {
    ufsCatalogo.value = (await api.get<Catalogo<CatalogoUf>>('/prospeccao/catalogos/ufs'))?.itens ?? []
  } catch {
    /* siglas fixas */
  }
})

function pesquisar() {
  if (!pronta.value) return
  emit('pesquisar', formDaBuscaRapida(valor.value))
}
</script>

<template>
  <form class="busca-rapida" @submit.prevent="pesquisar">
    <div class="campo segmento">
      <label class="rotulo">Segmento</label>
      <CnaePicker v-model="valor.cnaes" :disabled="disabled" />
    </div>
    <div class="campo uf">
      <label class="rotulo" for="br-uf">Estado</label>
      <select id="br-uf" v-model="valor.uf" :disabled="disabled">
        <option value="">Todos</option>
        <option v-for="u in ufs" :key="u.uf" :value="u.uf">{{ u.nome && u.nome !== u.uf ? `${u.uf} · ${u.nome}` : u.uf }}</option>
      </select>
    </div>
    <div class="campo cidades">
      <label class="rotulo">Cidades</label>
      <CidadePicker v-model="valor.municipios" :ufs="ufsDaCidade" :disabled="disabled" />
    </div>
    <div class="acoes">
      <button type="submit" class="btn btn-primary" :disabled="disabled || !pronta">Gerar lista</button>
      <button type="button" class="btn btn-outline" :disabled="disabled" @click="emit('filtros', formDaBuscaRapida(valor))">Todos os filtros</button>
      <span v-if="!pronta" class="muted dica">Escolha um segmento ou um lugar.</span>
      <span v-else class="muted dica">Você vê as empresas antes de gastar a cota.</span>
    </div>
  </form>
</template>

<style scoped>
.busca-rapida {
  display: grid;
  grid-template-columns: minmax(0, 1.8fr) minmax(130px, 0.5fr) minmax(0, 1.2fr);
  gap: 12px;
  align-items: start;
  text-align: left;
}
.campo {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.rotulo {
  font-size: 12px;
  font-weight: 600;
  color: var(--ci-text-2);
}
select {
  padding: 9px 10px;
  border-radius: 8px;
  border: 1px solid var(--ci-border);
  background: var(--ci-surface);
  font: inherit;
  font-size: 14px;
}
.acoes {
  grid-column: 1 / -1;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.dica {
  font-size: 12.5px;
}
@media (max-width: 860px) {
  .busca-rapida {
    grid-template-columns: 1fr;
  }
  .acoes .btn {
    flex: 1 1 auto;
  }
  .dica {
    width: 100%;
  }
}
</style>
