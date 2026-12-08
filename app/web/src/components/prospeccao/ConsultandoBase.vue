<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import ProgressBar from '../ui/ProgressBar.vue'

/**
 * Aviso de busca em andamento: cobre a tela enquanto a prévia é consultada,
 * com as etapas e um botão para cancelar. Só aparece depois de 250 ms, para
 * não piscar nas respostas rápidas.
 */
const props = withDefaults(defineProps<{ aberto: boolean; titulo?: string; atraso?: number }>(), {
  titulo: 'Consultando a base atualizada',
  atraso: 250
})
const emit = defineEmits<{ cancelar: [] }>()

const ETAPAS = ['Aplicando os filtros', 'Conferindo cadastro, contatos e dívida ativa', 'Ordenando os melhores resultados']

const visivel = ref(false)
const etapa = ref(0)
let timerMostrar: ReturnType<typeof setTimeout> | null = null
let timerEtapa: ReturnType<typeof setInterval> | null = null

function limpar() {
  if (timerMostrar) clearTimeout(timerMostrar)
  if (timerEtapa) clearInterval(timerEtapa)
  timerMostrar = null
  timerEtapa = null
}

watch(
  () => props.aberto,
  (aberto) => {
    limpar()
    if (!aberto) {
      visivel.value = false
      return
    }
    etapa.value = 0
    timerMostrar = setTimeout(() => {
      visivel.value = true
      timerEtapa = setInterval(() => {
        if (etapa.value < ETAPAS.length - 1) etapa.value++
      }, 1400)
    }, props.atraso)
  },
  { immediate: true }
)

onBeforeUnmount(limpar)
</script>

<template>
  <Teleport to="body">
    <div v-if="aberto && visivel" class="consultando-overlay">
      <div class="consultando" role="status" aria-live="polite">
        <div class="lupa" aria-hidden="true">⌕</div>
        <h3>{{ titulo }}</h3>
        <ProgressBar :valor="0" :mostrar-numeros="false" indeterminado />
        <ol class="etapas">
          <li v-for="(t, i) in ETAPAS" :key="t" :class="{ feita: i < etapa, atual: i === etapa }">{{ t }}</li>
        </ol>
        <button type="button" class="btn btn-outline btn-sm" @click="emit('cancelar')">Cancelar</button>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.consultando-overlay {
  position: fixed;
  inset: 0;
  z-index: 160;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(34, 20, 60, 0.38);
}
.consultando {
  width: 100%;
  max-width: 400px;
  padding: 24px;
  border-radius: 14px;
  background: var(--ci-surface);
  box-shadow: var(--shadow-lg);
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}
.lupa {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  color: var(--ci-purple-dark);
  background: var(--ci-purple-tint);
  animation: pulsa 1.4s ease-in-out infinite;
}
h3 {
  margin: 0;
  font-size: 16px;
}
.etapas {
  list-style: none;
  margin: 0;
  padding: 0;
  font-size: 13px;
  color: var(--ci-text-3);
  text-align: left;
  width: 100%;
}
.etapas li {
  padding: 3px 0 3px 22px;
  position: relative;
}
.etapas li::before {
  content: '○';
  position: absolute;
  left: 2px;
}
.etapas li.feita {
  color: var(--ci-green);
}
.etapas li.feita::before {
  content: '✓';
}
.etapas li.atual {
  color: var(--ci-text);
  font-weight: 500;
}
.etapas li.atual::before {
  content: '●';
  color: var(--ci-purple);
}
@keyframes pulsa {
  50% {
    transform: scale(1.08);
  }
}
@media (prefers-reduced-motion: reduce) {
  .lupa {
    animation: none;
  }
}
</style>
