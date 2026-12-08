<script setup lang="ts">
import { ref } from 'vue'
import { api } from '../../api'
import { formatNumber } from '../../format'
import type { MunicipioProximo } from '../../types-prospeccao'

/**
 * "Usar meu local": pede a posição ao navegador e pergunta ao serviço qual
 * cidade fica mais perto (`/prospeccao/municipios/proximo`). A posição vai
 * arredondada (cerca de 100 m) e não fica guardada.
 */
defineProps<{ disabled?: boolean }>()
const emit = defineEmits<{ escolher: [municipio: MunicipioProximo] }>()

const buscando = ref(false)
const mensagem = ref('')
const erro = ref('')

function posicao(): Promise<GeolocationPosition> {
  return new Promise((resolve, reject) =>
    navigator.geolocation.getCurrentPosition(resolve, reject, { enableHighAccuracy: false, timeout: 15000, maximumAge: 600000 })
  )
}

function mensagemGeo(e: unknown): string {
  const codigo = (e as GeolocationPositionError | null)?.code
  if (codigo === 1) return 'O navegador não deu permissão de localização. Libere nas configurações do site para usar o seu local.'
  if (codigo === 3) return 'A localização demorou demais. Tente de novo.'
  return 'Não foi possível descobrir a sua localização.'
}

async function usar() {
  mensagem.value = ''
  erro.value = ''
  if (typeof navigator === 'undefined' || !navigator.geolocation) {
    erro.value = 'Este navegador não informa a localização.'
    return
  }
  buscando.value = true
  try {
    let pos: GeolocationPosition
    try {
      pos = await posicao()
    } catch (e) {
      erro.value = mensagemGeo(e)
      return
    }
    const lat = pos.coords.latitude.toFixed(3)
    const lon = pos.coords.longitude.toFixed(3)
    const m = await api.get<MunicipioProximo>(`/prospeccao/municipios/proximo?lat=${lat}&lon=${lon}`)
    if (!m?.codigo) {
      erro.value = 'Nenhuma cidade encontrada perto de você.'
      return
    }
    emit('escolher', m)
    const distancia = m.distancia_km >= 1 ? ` (a ${formatNumber(Math.round(m.distancia_km))} km)` : ''
    mensagem.value = `${m.nome}/${m.uf} escolhida${distancia}.`
  } catch (e: any) {
    erro.value = e?.message || 'não foi possível encontrar a cidade mais próxima'
  } finally {
    buscando.value = false
  }
}
</script>

<template>
  <span class="meu-local">
    <button type="button" class="btn btn-outline btn-sm" :disabled="disabled || buscando" @click="usar">
      <span aria-hidden="true">⌖</span> {{ buscando ? 'Localizando…' : 'Usar meu local' }}
    </button>
    <span v-if="mensagem" class="muted aviso" role="status">{{ mensagem }}</span>
    <span v-if="erro" class="error-text aviso" role="alert">{{ erro }}</span>
  </span>
</template>

<style scoped>
.meu-local {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.aviso {
  font-size: 12.5px;
}
</style>
