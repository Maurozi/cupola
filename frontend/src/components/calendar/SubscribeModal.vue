<template>
  <div
    v-if="open"
    role="dialog"
    aria-modal="true"
    aria-label="Subscribe to calendar"
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/65"
    @click.self="$emit('close')"
  >
    <div class="w-full max-w-lg rounded-2xl bg-[#111113] p-6 space-y-4">
      <div class="flex items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-semibold text-white">Subscribe to calendar</h2>
          <p class="text-xs text-zinc-400 mt-1">
            Stay synced in Google Calendar, Outlook, or Apple Calendar using your current filters.
          </p>
        </div>
        <button
          type="button"
          class="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-[#1c1c21] transition"
          @click="$emit('close')"
        >
          &times;
        </button>
      </div>

      <div class="space-y-1.5">
        <label class="text-xs font-semibold text-zinc-400">iCalendar (.ics) feed URL</label>
        <div class="flex items-center gap-2">
          <input
            type="text"
            readonly
            :value="feedUrl"
            class="flex-1 h-7 px-2.5 rounded-lg text-[11px] bg-[#18181c] text-zinc-200 focus:outline-none"
          />
          <button
            type="button"
            class="h-7 px-2.5 rounded-lg text-[11px] font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition shrink-0 inline-flex items-center"
            @click="copyUrl"
          >
            {{ copied ? 'Copied' : 'Copy' }}
          </button>
        </div>
      </div>

      <ul class="text-xs text-zinc-400 space-y-1.5 list-disc pl-4">
        <li><strong class="text-zinc-200">Google Calendar:</strong> Other calendars (+) &rarr; From URL &rarr; paste link.</li>
        <li><strong class="text-zinc-200">Apple Calendar:</strong> File &rarr; New Calendar Subscription &rarr; paste link.</li>
        <li><strong class="text-zinc-200">Outlook:</strong> Add calendar &rarr; Subscribe from web &rarr; paste link.</li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useApi } from '@/composables/useApi'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  selectedType: { type: String, default: 'all' }
})

const emit = defineEmits(['close'])

const api = useApi()
const { showToast } = useToast()
const copied = ref(false)

function onKeydown(e) {
  if (e.key === 'Escape' && props.open) {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

const feedUrl = computed(() =>
  api.buildCalendarFeedUrl({ type: props.selectedType, realm: 'eu' })
)

async function copyUrl() {
  try {
    await navigator.clipboard.writeText(feedUrl.value)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch {
    showToast('Unable to copy automatically — copy the URL manually')
  }
}
</script>
