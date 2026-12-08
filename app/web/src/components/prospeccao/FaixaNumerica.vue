<script setup lang="ts">
/**
 * Par "mínimo / máximo" (capital, dívida, habitantes). Campo vazio = sem
 * limite; a mensagem de erro vem de `validarFormulario`.
 */
const props = withDefaults(
  defineProps<{
    id: string
    rotulo: string
    /** Unidade à frente do número: "R$". */
    prefixo?: string
    passo?: number
    erro?: string
    disabled?: boolean
  }>(),
  { prefixo: '', passo: 1, erro: '', disabled: false }
)
const min = defineModel<number | null>('min', { required: true })
const max = defineModel<number | null>('max', { required: true })

function numeroOuNulo(v: string): number | null {
  if (v.trim() === '') return null
  const n = Number(v)
  return Number.isFinite(n) ? n : null
}

const rotuloMin = () => `${props.rotulo}: mínimo`
const rotuloMax = () => `${props.rotulo}: máximo`
</script>

<template>
  <div class="field faixa" :class="{ invalida: !!erro }">
    <label :for="`${id}-min`">{{ rotulo }}</label>
    <div class="par">
      <span v-if="prefixo" class="prefixo" aria-hidden="true">{{ prefixo }}</span>
      <input
        :id="`${id}-min`"
        type="number"
        inputmode="numeric"
        min="0"
        :step="passo"
        :value="min ?? ''"
        placeholder="Mínimo"
        :aria-label="rotuloMin()"
        :aria-invalid="!!erro"
        :disabled="disabled"
        @input="min = numeroOuNulo(($event.target as HTMLInputElement).value)"
      />
      <span class="ate" aria-hidden="true">até</span>
      <input
        :id="`${id}-max`"
        type="number"
        inputmode="numeric"
        min="0"
        :step="passo"
        :value="max ?? ''"
        placeholder="Máximo"
        :aria-label="rotuloMax()"
        :aria-invalid="!!erro"
        :disabled="disabled"
        @input="max = numeroOuNulo(($event.target as HTMLInputElement).value)"
      />
    </div>
    <span v-if="erro" class="error-text" role="alert">{{ erro }}</span>
  </div>
</template>

<style scoped>
.par {
  display: flex;
  align-items: center;
  gap: 8px;
}
.par input {
  flex: 1;
  min-width: 0;
}
.prefixo,
.ate {
  font-size: 13px;
  color: var(--ci-text-3);
  white-space: nowrap;
}
.invalida input {
  border-color: var(--ci-red);
}
.error-text {
  font-size: 12.5px;
}
</style>
