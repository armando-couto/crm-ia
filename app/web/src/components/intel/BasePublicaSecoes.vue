<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, foiAbortado } from '../../api'
import { useAuthStore } from '../../stores/auth'
import type { FichaEmpresa } from '../../types-prospeccao'
import FichaEmpresaSecoes from '../prospeccao/FichaEmpresaSecoes.vue'
import { rotuloReferencia } from '../prospeccao/ficha'

/**
 * Na aba Inteligência de uma empresa do CRM com CNPJ: as mesmas seções da
 * ficha da prospecção (regimes por ano, dívidas por trimestre, filiais,
 * sócios com faixa etária...), vindas da base pública. Só para quem vê a
 * prospecção; se a base estiver fora do ar ou o CNPJ não estiver nela, a
 * seção simplesmente não aparece (ou explica, no caso do CNPJ).
 */
const props = defineProps<{ cnpj: string }>()

const auth = useAuthStore()
const pode = computed(() => auth.can('prospecting.view'))
const digitos = computed(() => (props.cnpj ?? '').replace(/[^0-9A-Za-z]/g, '').toUpperCase())

const ficha = ref<FichaEmpresa | null>(null)
const naoEncontrada = ref(false)
let controle: AbortController | null = null

async function carregar() {
  controle?.abort()
  ficha.value = null
  naoEncontrada.value = false
  if (!pode.value || digitos.value.length !== 14) return
  controle = new AbortController()
  try {
    const r = await api.get<FichaEmpresa>(`/prospeccao/empresas/${encodeURIComponent(digitos.value)}`, { signal: controle.signal })
    ficha.value = r?.empresa ? r : null
  } catch (e: any) {
    if (foiAbortado(e)) return
    naoEncontrada.value = e?.status === 404
  }
}

watch([digitos, pode], () => void carregar(), { immediate: true })
</script>

<template>
  <section v-if="ficha" class="base-publica" data-secao="base-publica">
    <header class="cabeca">
      <div>
        <h3>Base pública de empresas</h3>
        <p class="muted pequeno">
          Receita Federal<span v-if="ficha.empresa.referencia"> ({{ rotuloReferencia(ficha.empresa.referencia) }})</span> e PGFN. Gratuito, sem
          gravar nada na empresa.
        </p>
      </div>
      <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'prospect-company', params: { cnpj: digitos } }">Abrir ficha completa</RouterLink>
    </header>
    <FichaEmpresaSecoes :empresa="ficha.empresa" :enriquecimento="ficha.enriquecimento" sem-destaques>
      <template #enriquecer>
        <span class="muted pequeno">Use “Enriquecer” acima para buscar contatos validados.</span>
      </template>
    </FichaEmpresaSecoes>
  </section>
  <p v-else-if="naoEncontrada" class="muted pequeno base-ausente">Este CNPJ não está entre as empresas ativas da base pública.</p>
</template>

<style scoped>
.base-publica {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.cabeca {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  flex-wrap: wrap;
}
h3 {
  margin: 0;
  font-size: 16px;
}
.pequeno {
  font-size: 12.5px;
}
.cabeca p {
  margin: 2px 0 0;
}
.base-ausente {
  margin: 0;
}
</style>
