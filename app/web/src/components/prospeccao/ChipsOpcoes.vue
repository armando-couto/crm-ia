<script setup lang="ts" generic="T extends string">
/**
 * Escolha múltipla em chips (porte, regime tributário): cada chip liga e
 * desliga; nenhum marcado = não filtra.
 */
const props = defineProps<{
  modelValue: T[]
  opcoes: { valor: T; rotulo: string; dica?: string }[]
  nome: string
  disabled?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [valores: T[]] }>()

function alternar(v: T) {
  const atual = props.modelValue
  emit('update:modelValue', atual.includes(v) ? atual.filter((x) => x !== v) : [...atual, v])
}
</script>

<template>
  <div class="opcoes" role="group" :aria-label="nome">
    <button
      v-for="o in opcoes"
      :key="o.valor"
      type="button"
      class="chip"
      :class="{ active: modelValue.includes(o.valor) }"
      :aria-pressed="modelValue.includes(o.valor)"
      :title="o.dica"
      :disabled="disabled"
      @click="alternar(o.valor)"
    >
      {{ o.rotulo }}
    </button>
  </div>
</template>

<style scoped>
.opcoes {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
</style>
