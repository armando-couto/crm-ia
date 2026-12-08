<script setup lang="ts">
/**
 * Trecho recolhível dentro de um bloco do formulário ("Localização
 * específica", "Pesquisar empresa específica"): mostra quantos filtros dele
 * estão em uso mesmo fechado.
 */
defineProps<{ titulo: string; emUso?: number; dica?: string }>()
const aberta = defineModel<boolean>('aberta', { default: false })
</script>

<template>
  <div class="secao" :class="{ aberta }">
    <button type="button" class="secao-head" :aria-expanded="aberta" @click="aberta = !aberta">
      <span class="seta" :class="{ aberta }" aria-hidden="true">›</span>
      <span class="titulo">{{ titulo }}</span>
      <span v-if="emUso" class="badge blue">{{ emUso }} em uso</span>
      <span v-if="dica && !aberta" class="dica muted">{{ dica }}</span>
    </button>
    <div v-if="aberta" class="secao-corpo">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.secao {
  margin-top: 12px;
  border-top: 1px dashed var(--ci-border);
  padding-top: 10px;
}
.secao-head {
  border: none;
  background: none;
  padding: 4px 0;
  font: inherit;
  font-size: 13.5px;
  color: var(--ci-purple-dark);
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  text-align: left;
  width: 100%;
}
.titulo {
  font-weight: 600;
}
.dica {
  font-size: 12.5px;
  font-weight: 400;
}
.seta {
  display: inline-block;
  transition: transform 0.15s;
  font-size: 16px;
  line-height: 1;
}
.seta.aberta {
  transform: rotate(90deg);
}
.secao-corpo {
  margin-top: 10px;
}
</style>
