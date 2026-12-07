<template>
  <main class="w-full px-4 sm:px-6 lg:px-8 py-6 space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
      <div>
        <h1 class="font-large-header text-2xl font-semibold text-white">Calendar admin</h1>
        <p class="text-xs text-zinc-400 mt-1">
          Create, review, approve, or cancel calendar entries. Confirmed entries appear on the public calendar and .ics feed.
        </p>
      </div>
      <router-link
        to="/calendar"
        class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 self-start inline-flex items-center gap-1.5"
      >
        <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
        </svg>
        <span>Back to calendar</span>
      </router-link>
    </div>

    <!-- Optional Admin API Key fallback if WG account is not allow-listed -->
    <div class="rounded-xl bg-[#111113] p-4 flex flex-col sm:flex-row sm:items-center gap-3">
      <div class="flex-1">
        <p class="text-xs font-medium text-zinc-300">
          Auth:
          <span v-if="isAuthenticated" class="text-emerald-400">
            Signed in as {{ session.nickname }} (ID: {{ session.accountId }}, {{ session.realm?.toUpperCase() }})
          </span>
          <span v-else class="text-zinc-400">Not signed in with Wargaming</span>
        </p>
      </div>
      <div class="flex items-center gap-2">
        <input
          v-model="adminKey"
          type="password"
          placeholder="Optional X-Admin-Key"
          class="px-3 py-1.5 rounded-lg text-xs bg-[#18181c] text-zinc-200 focus:outline-none"
        />
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
          @click="loadEntries"
        >
          Load queue
        </button>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
      <!-- Create / Edit Form -->
      <form
        class="lg:col-span-5 rounded-xl bg-[#111113] p-5 space-y-3.5 self-start"
        @submit.prevent="submitForm"
      >
        <div class="flex items-center justify-between">
          <h2 class="text-sm font-semibold text-white">
            {{ editingId ? `Edit entry #${editingId}` : 'New calendar entry' }}
          </h2>
          <button
            v-if="editingId"
            type="button"
            class="text-xs text-zinc-400 hover:text-white"
            @click="resetForm"
          >
            Cancel edit
          </button>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Type</label>
            <select v-model="form.type" class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white">
              <option value="event">Event</option>
              <option value="market">Market or sale</option>
              <option value="drop">Twitch drop</option>
            </select>
          </div>
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Subtype (optional)</label>
            <input
              v-model="form.subtype"
              type="text"
              placeholder="e.g. frontline, armory, twitch_drops"
              class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
            />
          </div>
        </div>

        <div>
          <label class="block text-[11px] text-zinc-400 mb-1">Title</label>
          <input
            v-model="form.title"
            required
            type="text"
            placeholder="e.g. Frontline: Episode 4"
            class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
          />
        </div>

        <div>
          <label class="block text-[11px] text-zinc-400 mb-1">Summary</label>
          <textarea
            v-model="form.summary"
            rows="3"
            placeholder="Short description of mechanics, discounts, or drop requirements"
            class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
          ></textarea>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Starts (local)</label>
            <input
              v-model="form.startsLocal"
              required
              type="datetime-local"
              class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
            />
          </div>
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Ends (local)</label>
            <input
              v-model="form.endsLocal"
              required
              type="datetime-local"
              class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Status</label>
            <select v-model="form.status" class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white">
              <option value="confirmed">Confirmed</option>
              <option value="draft">Draft</option>
              <option value="cancelled">Cancelled</option>
            </select>
          </div>
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Confidence</label>
            <select v-model="form.confidence" class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white">
              <option value="official">Official</option>
              <option value="announced">Announced</option>
              <option value="rumored">Rumored</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block text-[11px] text-zinc-400 mb-1">Rewards (comma-separated)</label>
          <input
            v-model="form.rewardsText"
            type="text"
            placeholder="e.g. Bonds, 2D Style, 3x +50% Credits"
            class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Source name</label>
            <input
              v-model="form.sourceName"
              type="text"
              placeholder="World of Tanks Portal"
              class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
            />
          </div>
          <div>
            <label class="block text-[11px] text-zinc-400 mb-1">Source URL</label>
            <input
              v-model="form.sourceUrl"
              type="url"
              placeholder="https://worldoftanks.eu/en/news/"
              class="w-full px-2.5 py-2 rounded-lg text-xs bg-[#18181c] text-white"
            />
          </div>
        </div>

        <button
          type="submit"
          :disabled="saving"
          class="w-full py-2.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition disabled:opacity-50"
        >
          {{ saving ? 'Saving...' : editingId ? 'Save changes' : 'Create entry' }}
        </button>
      </form>

      <!-- Entries List / Review Queue -->
      <div class="lg:col-span-7 space-y-3">
        <div class="flex items-center justify-between gap-2">
          <div class="inline-flex rounded-lg bg-[#141417] p-0.5">
            <button
              v-for="s in ['all', 'draft', 'confirmed', 'cancelled']"
              :key="s"
              type="button"
              :class="
                statusFilter === s
                  ? 'px-2.5 py-1 rounded-md text-xs font-semibold bg-white text-[#0b0b0c] capitalize'
                  : 'px-2.5 py-1 rounded-md text-xs font-medium text-zinc-400 hover:text-white capitalize'
              "
              @click="statusFilter = s; loadEntries()"
            >
              {{ s }}
            </button>
          </div>
        </div>

        <div
          v-if="adminError"
          class="rounded-xl bg-rose-500/10 p-3 text-xs text-rose-300"
        >
          {{ adminError }}
        </div>

        <div v-if="entries.length === 0 && !adminError" class="rounded-xl bg-[#111113] p-6 text-xs text-zinc-400">
          No entries found for this filter.
        </div>

        <div
          v-for="entry in entries"
          :key="entry.id"
          class="rounded-xl bg-[#111113] p-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3"
        >
          <div class="min-w-0 space-y-1">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-[10px] font-semibold uppercase px-1.5 py-0.5 rounded bg-[#1a1a1f] text-zinc-300">
                {{ entry.type }}
              </span>
              <span
                class="text-[10px] font-semibold uppercase px-1.5 py-0.5 rounded"
                :class="
                  entry.status === 'confirmed'
                    ? 'bg-emerald-500/15 text-emerald-300'
                    : entry.status === 'draft'
                    ? 'bg-amber-500/15 text-amber-300'
                    : 'bg-rose-500/15 text-rose-300'
                "
              >
                {{ entry.status }}
              </span>
              <span class="text-[11px] text-zinc-500">#{{ entry.id }}</span>
            </div>
            <p class="text-sm font-semibold text-white truncate">{{ entry.title }}</p>
            <p class="text-[11px] text-zinc-400 tabular-nums inline-flex items-center gap-1">
              <span>{{ formatLocalDateTime(entry.startsAt) }}</span>
              <svg class="w-3 h-3 text-zinc-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
              </svg>
              <span>{{ formatLocalDateTime(entry.endsAt) }}</span>
            </p>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <button
              v-if="entry.status === 'draft'"
              type="button"
              class="px-2.5 py-1.5 rounded-lg text-xs font-semibold bg-emerald-500/20 hover:bg-emerald-500/30 text-emerald-300 transition"
              @click="quickApprove(entry)"
            >
              Approve
            </button>
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-[#18181c] hover:bg-[#222228] text-zinc-200 transition"
              @click="startEdit(entry)"
            >
              Edit
            </button>
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 transition"
              @click="removeEntry(entry.id)"
            >
              Delete
            </button>
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useApi } from '@/composables/useApi'
import { useAuth } from '@/composables/useAuth'
import { formatLocalDateTime } from '@/composables/useCalendar'
import { useToast } from '@/composables/useToast'

const api = useApi()
const { session, isAuthenticated } = useAuth()
const { showToast } = useToast()

const adminKey = ref('')
const statusFilter = ref('all')
const entries = ref([])
const adminError = ref('')
const saving = ref(false)
const editingId = ref(null)

const form = reactive({
  type: 'event',
  subtype: '',
  title: '',
  summary: '',
  startsLocal: '',
  endsLocal: '',
  status: 'confirmed',
  confidence: 'official',
  rewardsText: '',
  sourceName: '',
  sourceUrl: ''
})

function authHeaders() {
  return {
    accessToken: session.value?.accessToken || '',
    accountId: session.value?.accountId || 0,
    realm: session.value?.realm || '',
    adminKey: adminKey.value.trim()
  }
}

function toLocalInputValue(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function resetForm() {
  editingId.value = null
  form.type = 'event'
  form.subtype = ''
  form.title = ''
  form.summary = ''
  form.startsLocal = ''
  form.endsLocal = ''
  form.status = 'confirmed'
  form.confidence = 'official'
  form.rewardsText = ''
  form.sourceName = ''
  form.sourceUrl = ''
}

function startEdit(entry) {
  editingId.value = entry.id
  form.type = entry.type
  form.subtype = entry.subtype || ''
  form.title = entry.title
  form.summary = entry.summary || ''
  form.startsLocal = toLocalInputValue(entry.startsAt)
  form.endsLocal = toLocalInputValue(entry.endsAt)
  form.status = entry.status
  form.confidence = entry.confidence
  form.rewardsText = (entry.rewards || []).map((r) => r.label).join(', ')
  form.sourceName = entry.sourceName || ''
  form.sourceUrl = entry.sourceUrl || ''
}

function buildPayload() {
  const rewards = form.rewardsText
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
    .map((label) => ({ label }))

  return {
    type: form.type,
    subtype: form.subtype,
    title: form.title,
    summary: form.summary,
    startsAt: new Date(form.startsLocal).toISOString(),
    endsAt: new Date(form.endsLocal).toISOString(),
    status: form.status,
    confidence: form.confidence,
    realms: ['eu'],
    rewards,
    sourceName: form.sourceName,
    sourceUrl: form.sourceUrl
  }
}

async function loadEntries() {
  adminError.value = ''
  try {
    const res = await api.getAdminCalendarEntries({ status: statusFilter.value }, authHeaders())
    entries.value = Array.isArray(res.entries) ? res.entries : []
  } catch (err) {
    adminError.value = err.message || 'Unable to load admin queue'
    entries.value = []
  }
}

async function submitForm() {
  saving.value = true
  try {
    const payload = buildPayload()
    if (editingId.value) {
      await api.updateAdminCalendarEntry(editingId.value, payload, authHeaders())
      showToast('Calendar entry updated')
    } else {
      await api.createAdminCalendarEntry(payload, authHeaders())
      showToast('Calendar entry created')
    }
    resetForm()
    await loadEntries()
  } catch (err) {
    showToast(err.message || 'Failed to save entry')
  } finally {
    saving.value = false
  }
}

async function quickApprove(entry) {
  try {
    await api.updateAdminCalendarEntry(
      entry.id,
      { ...entry, status: 'confirmed' },
      authHeaders()
    )
    showToast(`Approved "${entry.title}"`)
    await loadEntries()
  } catch (err) {
    showToast(err.message || 'Failed to approve entry')
  }
}

async function removeEntry(id) {
  try {
    await api.deleteAdminCalendarEntry(id, authHeaders())
    showToast('Entry deleted')
    await loadEntries()
  } catch (err) {
    showToast(err.message || 'Failed to delete entry')
  }
}

onMounted(loadEntries)
</script>
