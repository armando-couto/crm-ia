<script setup lang="ts">
import { computed, ref } from 'vue'
import { api } from '../../api'
import { formatNumber } from '../../format'
import type { Catalogo, CatalogoCnae } from '../../types-prospeccao'
import { formatarCnae, lerCodigosCnae, lotes, mesclarCnaes, nivelPeloCodigo } from './filtros'

/**
 * "Importar lista de CNAEs": cola códigos em qualquer formato (5611-2/01,
 * 5611201, 56.11-2, 47), confere no catálogo e junta aos já escolhidos.
 * Código que o catálogo não conhece fica de fora e aparece na mensagem.
 */
const props = defineProps<{ modelValue: CatalogoCnae[]; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [itens: CatalogoCnae[]] }>()

/** Teto de códigos por importação. */
const MAX_CODIGOS = 1000

const aberto = ref(false)
const texto = ref('')
const importando = ref(false)
const resultado = ref('')

const lidos = computed(() => lerCodigosCnae(texto.value))
const demais = computed(() => lidos.value.codigos.length > MAX_CODIGOS)

function abrir() {
  aberto.value = !aberto.value
  resultado.value = ''
}

async function importar() {
  const codigos = lidos.value.codigos
  if (!codigos.length || demais.value || importando.value) return
  importando.value = true
  resultado.value = ''
  let achados: CatalogoCnae[]
  let conferido = true
  try {
    const partes = await Promise.all(
      lotes(codigos).map((l) => api.get<Catalogo<CatalogoCnae>>(`/prospeccao/catalogos/cnaes?codigos=${l.join(',')}`))
    )
    const porCodigo = new Map(partes.flatMap((p) => p?.itens ?? []).map((c) => [String(c.codigo), { ...c, codigo: String(c.codigo) }]))
    achados = codigos.flatMap((c) => {
      const item = porCodigo.get(c)
      return item ? [item] : []
    })
  } catch {
    // Sem catálogo os códigos entram assim mesmo: o serviço confere ao contar.
    conferido = false
    achados = codigos.map((codigo) => ({ codigo, descricao: '', nivel: nivelPeloCodigo(codigo) }))
  } finally {
    importando.value = false
  }
  const naoEncontrados = codigos.filter((c) => !achados.some((a) => a.codigo === c))
  const { lista, ignorados } = mesclarCnaes(props.modelValue, achados)
  const incluidos = achados.length - ignorados.length
  emit('update:modelValue', lista)

  const partesMsg = [`${formatNumber(incluidos)} ${incluidos === 1 ? 'atividade incluída' : 'atividades incluídas'}`]
  if (ignorados.length) partesMsg.push(`${formatNumber(ignorados.length)} já escolhida${ignorados.length > 1 ? 's' : ''}`)
  if (naoEncontrados.length) {
    const amostra = naoEncontrados.slice(0, 5).map(formatarCnae).join(', ')
    partesMsg.push(`não encontrado${naoEncontrados.length > 1 ? 's' : ''}: ${amostra}${naoEncontrados.length > 5 ? '…' : ''}`)
  }
  if (!conferido) partesMsg.push('catálogo indisponível: códigos incluídos sem conferir')
  resultado.value = partesMsg.join(' · ')
  if (incluidos > 0 && !naoEncontrados.length) {
    texto.value = ''
    aberto.value = false
  }
}
</script>

<template>
  <div class="importar">
    <button type="button" class="link" :aria-expanded="aberto" :disabled="disabled" @click="abrir">
      {{ aberto ? 'Fechar importação' : 'Importar lista de CNAEs' }}
    </button>
    <span v-if="resultado && !aberto" class="muted resultado" role="status">{{ resultado }}</span>
    <div v-if="aberto" class="painel">
      <label for="ic-texto">Cole os códigos, um por linha ou separados por vírgula</label>
      <textarea
        id="ic-texto"
        v-model="texto"
        rows="4"
        placeholder="5611-2/01&#10;5611-2/03&#10;4711-3/02, 47.12-1, 56"
        :disabled="disabled || importando"
      ></textarea>
      <div class="rodape">
        <span class="muted contagem">
          {{ formatNumber(lidos.codigos.length) }} código{{ lidos.codigos.length === 1 ? '' : 's' }}
          <template v-if="lidos.invalidos.length"> · {{ lidos.invalidos.length }} inválido{{ lidos.invalidos.length > 1 ? 's' : '' }}: {{ lidos.invalidos.slice(0, 3).join(', ') }}</template>
        </span>
        <button
          type="button"
          class="btn btn-outline btn-sm"
          :disabled="disabled || importando || !lidos.codigos.length || demais"
          @click="importar"
        >
          {{ importando ? 'Conferindo…' : 'Incluir atividades' }}
        </button>
      </div>
      <span v-if="demais" class="error-text">No máximo {{ formatNumber(MAX_CODIGOS) }} códigos por vez.</span>
      <span v-if="resultado" class="muted resultado" role="status">{{ resultado }}</span>
    </div>
  </div>
</template>

<style scoped>
.importar {
  margin-top: 8px;
}
.link {
  border: none;
  background: none;
  padding: 2px 0;
  font: inherit;
  font-size: 13px;
  color: var(--ci-purple-dark);
  text-decoration: underline;
  cursor: pointer;
}
.link:disabled {
  cursor: default;
  opacity: 0.6;
}
.resultado {
  display: block;
  font-size: 12.5px;
  margin-top: 4px;
}
.painel {
  margin-top: 8px;
  padding: 12px;
  border: 1px solid var(--ci-border);
  border-radius: 8px;
  background: var(--ci-bg);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.painel label {
  font-size: 13px;
  font-weight: 500;
  color: var(--ci-text-2);
}
.painel textarea {
  width: 100%;
  padding: 9px 12px;
  border: 1px solid var(--ci-border);
  border-radius: 8px;
  font: inherit;
  font-size: 13.5px;
  resize: vertical;
}
.rodape {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.contagem {
  font-size: 12.5px;
}
</style>
