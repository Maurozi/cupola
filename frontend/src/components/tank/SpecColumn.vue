<template>
  <div v-if="rows.length > 0" class="min-w-0">
    <h4 class="stat-spec-column-title">{{ title }}</h4>
    <div class="space-y-0.5">
      <div
        v-for="row in rows"
        :key="row.label"
        class="stat-spec-row"
        :class="{ indent: row.indent }"
      >
        <span class="stat-spec-label">{{ row.label }}</span>
        <span class="stat-spec-dots" aria-hidden="true"></span>
        <span class="stat-spec-value">{{ row.value }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  title: { type: String, required: true },
  rows: { type: Array, default: () => [] }
})
</script>
