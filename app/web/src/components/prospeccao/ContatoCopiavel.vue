<script setup lang="ts">
import { ref } from 'vue'
import { copiarTexto } from '../leads/util'
import { origemFichaLabels, tipoEmailFichaLabels, type ContatoFicha } from './ficha'

/**
 * Uma linha de contato: clicar copia (telefone só com dígitos, e-mail como
 * veio). Mostra o tipo, a origem (cadastral ou enriquecido), se é o
 * recomendado e o tipo do e-mail (empresa ou pessoal).
 */
const props = defineProps<{ contato: ContatoFicha; compacto?: boolean }>()

const copiado = ref(false)
let timer: ReturnType<typeof setTimeout> | null = null

async function copiar() {
  const ok = await copiarTexto(props.contato.valor)
  if (!ok) return
  copiado.value = true
  if (timer) clearTimeout(timer)
  timer = setTimeout(() => (copiado.value = false), 1600)
}
</script>

<template>
  <button
    type="button"
    class="contato-copiavel"
    :class="{ invalido: contato.invalido, compacto, copiado }"
    :title="`Copiar ${contato.exibicao}`"
    :aria-label="`Copiar ${contato.rotulo.toLowerCase()} ${contato.exibicao}`"
    @click="copiar"
  >
    <span class="linha">
      <span class="icone" aria-hidden="true">{{ contato.canal === 'email' ? '✉' : contato.whatsapp ? '◉' : '☎' }}</span>
      <span class="valor">{{ contato.exibicao }}</span>
      <span class="acao" aria-live="polite">{{ copiado ? 'Copiado' : 'Copiar' }}</span>
    </span>
    <span class="tags">
      <span v-if="contato.tipoEmail" class="tag tipo">{{ tipoEmailFichaLabels[contato.tipoEmail] }}</span>
      <span v-else class="tag tipo">{{ contato.rotulo }}</span>
      <span v-if="contato.recomendado" class="tag recomendado" title="Indicado pelo provedor como o melhor contato">Recomendado</span>
      <span v-if="contato.naoPerturbe" class="tag alerta" title="Número em cadastro de bloqueio de telemarketing">Não perturbe</span>
      <span v-if="contato.compartilhado" class="tag alerta" title="Mesmo número em várias empresas: provável contador">Compartilhado</span>
      <span class="tag origem" :class="contato.origem">{{ origemFichaLabels[contato.origem] }}</span>
      <span v-if="contato.pessoa" class="pessoa">{{ contato.pessoa }}</span>
    </span>
  </button>
</template>

<style scoped>
.contato-copiavel {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 4px;
  width: 100%;
  padding: 7px 10px;
  border: 1px solid var(--ci-border);
  border-radius: 8px;
  background: var(--ci-surface);
  font: inherit;
  font-size: 13.5px;
  color: var(--ci-text);
  text-align: left;
  cursor: pointer;
  min-width: 0;
  transition:
    border-color 0.12s,
    background 0.12s;
}
.contato-copiavel:hover,
.contato-copiavel:focus-visible {
  border-color: var(--ci-purple);
  background: var(--ci-purple-tint);
}
.contato-copiavel.copiado {
  border-color: var(--ci-green);
  background: var(--ci-green-tint);
}
.contato-copiavel.compacto {
  padding: 6px 9px;
  font-size: 13px;
}
.linha {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.invalido .valor {
  text-decoration: line-through;
  color: var(--ci-text-3);
}
.icone {
  width: 16px;
  text-align: center;
  color: var(--ci-text-3);
  flex-shrink: 0;
}
.valor {
  flex: 1 1 auto;
  min-width: 0;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  padding-left: 24px;
}
.pessoa {
  color: var(--ci-text-3);
  font-size: 12px;
}
.tag {
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 999px;
  white-space: nowrap;
  background: var(--ci-bg);
  color: var(--ci-text-2);
  border: 1px solid var(--ci-border);
}
.tag.origem.enriquecido {
  background: var(--ci-purple-tint);
  color: var(--ci-purple-dark);
  border-color: transparent;
}
.tag.recomendado {
  background: var(--ci-green-tint);
  color: var(--ci-green);
  border-color: transparent;
}
.tag.alerta {
  background: var(--ci-amber-tint);
  color: var(--ci-amber);
  border-color: transparent;
}
.acao {
  flex-shrink: 0;
  font-size: 11.5px;
  color: var(--ci-text-3);
}
.copiado .acao {
  color: var(--ci-green);
  font-weight: 600;
}
@media print {
  .acao {
    display: none;
  }
  .contato-copiavel {
    border: none;
    padding: 2px 0;
  }
}
</style>
