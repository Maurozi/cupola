<template>
  <section class="grid grid-cols-1 lg:grid-cols-2 gap-4">
    <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-4 space-y-2">
      <h3 class="text-sm font-semibold text-white">Combat profile radar</h3>
      <div class="h-72 relative">
        <canvas ref="radarCanvas"></canvas>
      </div>
    </div>

    <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-4 space-y-2">
      <h3 class="text-sm font-semibold text-white">Damage and XP output</h3>
      <div class="h-72 relative">
        <canvas ref="outputCanvas"></canvas>
      </div>
    </div>

    <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-4 space-y-2">
      <h3 class="text-sm font-semibold text-white">Efficiency ratios</h3>
      <div class="h-72 relative">
        <canvas ref="ratesCanvas"></canvas>
      </div>
    </div>

    <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-4 space-y-2">
      <h3 class="text-sm font-semibold text-white">Battles by vehicle tier (I – XI)</h3>
      <div class="h-72 relative">
        <canvas ref="tierDistCanvas"></canvas>
      </div>
    </div>
  </section>
</template>

<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import Chart from 'chart.js/auto'

const props = defineProps({
  a: { type: Object, required: true },
  b: { type: Object, required: true }
})

const radarCanvas = ref(null)
const outputCanvas = ref(null)
const ratesCanvas = ref(null)
const tierDistCanvas = ref(null)

let charts = []

function destroyCharts() {
  charts.forEach((ch) => ch?.destroy())
  charts = []
}

function norm(val, max) {
  return Math.min(100, Math.round((val / max) * 100))
}

async function renderCharts() {
  await nextTick()
  destroyCharts()
  if (!radarCanvas.value || !outputCanvas.value || !ratesCanvas.value || !tierDistCanvas.value) return

  Chart.defaults.color = '#a1a1aa'
  Chart.defaults.font.family = "'Inter', sans-serif"

  const colorA = { bg: 'rgba(239, 68, 68, 0.25)', border: '#ef4444', solid: '#ef4444' }
  const colorB = { bg: 'rgba(59, 130, 246, 0.25)', border: '#3b82f6', solid: '#3b82f6' }
  const a = props.a
  const b = props.b

  charts.push(
    new Chart(radarCanvas.value, {
      type: 'radar',
      data: {
        labels: ['WTR Rating', 'Win Rate', 'Avg Damage', 'Survival', 'Hit Ratio', 'Avg XP'],
        datasets: [
          {
            label: a.nickname,
            data: [
              norm(a.globalRating, 12000),
              norm(a.winRate, 70),
              norm(a.avgDamage, 3500),
              norm(a.survivalRate, 55),
              norm(a.hitRatio, 85),
              norm(a.avgXp, 1200)
            ],
            backgroundColor: colorA.bg,
            borderColor: colorA.border,
            pointBackgroundColor: colorA.solid,
            borderWidth: 2
          },
          {
            label: b.nickname,
            data: [
              norm(b.globalRating, 12000),
              norm(b.winRate, 70),
              norm(b.avgDamage, 3500),
              norm(b.survivalRate, 55),
              norm(b.hitRatio, 85),
              norm(b.avgXp, 1200)
            ],
            backgroundColor: colorB.bg,
            borderColor: colorB.border,
            pointBackgroundColor: colorB.solid,
            borderWidth: 2
          }
        ]
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        scales: {
          r: {
            min: 0,
            max: 100,
            ticks: { display: false },
            grid: { color: 'rgba(255,255,255,0.08)' },
            angleLines: { color: 'rgba(255,255,255,0.08)' },
            pointLabels: { color: '#d4d4d8', font: { size: 11 } }
          }
        },
        plugins: {
          legend: { position: 'bottom', labels: { usePointStyle: true, boxWidth: 8 } }
        }
      }
    })
  )

  charts.push(
    new Chart(outputCanvas.value, {
      type: 'bar',
      data: {
        labels: ['Avg Damage', 'Avg XP', 'Max XP'],
        datasets: [
          { label: a.nickname, data: [a.avgDamage, a.avgXp, a.maxXp], backgroundColor: colorA.solid, borderRadius: 6 },
          { label: b.nickname, data: [b.avgDamage, b.avgXp, b.maxXp], backgroundColor: colorB.solid, borderRadius: 6 }
        ]
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        scales: {
          x: { grid: { display: false } },
          y: { grid: { color: 'rgba(255,255,255,0.06)' }, beginAtZero: true }
        },
        plugins: {
          legend: { position: 'bottom', labels: { usePointStyle: true, boxWidth: 8 } }
        }
      }
    })
  )

  charts.push(
    new Chart(ratesCanvas.value, {
      type: 'bar',
      data: {
        labels: ['Win Rate (%)', 'Survival Rate (%)', 'Hit Ratio (%)'],
        datasets: [
          {
            label: a.nickname,
            data: [Number(a.winRate.toFixed(2)), Number(a.survivalRate.toFixed(2)), Number(a.hitRatio.toFixed(2))],
            backgroundColor: colorA.solid,
            borderRadius: 6
          },
          {
            label: b.nickname,
            data: [Number(b.winRate.toFixed(2)), Number(b.survivalRate.toFixed(2)), Number(b.hitRatio.toFixed(2))],
            backgroundColor: colorB.solid,
            borderRadius: 6
          }
        ]
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        scales: {
          x: { grid: { display: false } },
          y: { grid: { color: 'rgba(255,255,255,0.06)' }, beginAtZero: true, max: 100 }
        },
        plugins: {
          legend: { position: 'bottom', labels: { usePointStyle: true, boxWidth: 8 } }
        }
      }
    })
  )

  charts.push(
    new Chart(tierDistCanvas.value, {
      type: 'bar',
      data: {
        labels: ['I', 'II', 'III', 'IV', 'V', 'VI', 'VII', 'VIII', 'IX', 'X', 'XI'],
        datasets: [
          { label: a.nickname, data: a.tierBattles, backgroundColor: colorA.solid, borderRadius: 4 },
          { label: b.nickname, data: b.tierBattles, backgroundColor: colorB.solid, borderRadius: 4 }
        ]
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        scales: {
          x: { grid: { display: false } },
          y: { grid: { color: 'rgba(255,255,255,0.06)' }, beginAtZero: true }
        },
        plugins: {
          legend: { position: 'bottom', labels: { usePointStyle: true, boxWidth: 8 } }
        }
      }
    })
  )
}

onMounted(renderCharts)
watch(() => [props.a, props.b], renderCharts, { deep: true })
onBeforeUnmount(destroyCharts)
</script>
