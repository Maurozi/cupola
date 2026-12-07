import { createRouter, createWebHistory } from 'vue-router'
import GarageWorkspaceView from '@/views/GarageWorkspaceView.vue'
import TankDetailView from '@/views/TankDetailView.vue'
import CalendarView from '@/views/CalendarView.vue'
import AdminCalendarView from '@/views/AdminCalendarView.vue'
import AuthCallbackView from '@/views/AuthCallbackView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/garage' },
    { path: '/garage', name: 'garage', component: GarageWorkspaceView, props: { mode: 'grid' } },
    { path: '/tier-board', name: 'tier-board', component: GarageWorkspaceView, props: { mode: 'board' } },
    { path: '/tank/:tankId', name: 'tank-detail', component: TankDetailView },
    { path: '/calendar', name: 'calendar', component: CalendarView },
    { path: '/admin/calendar', name: 'admin-calendar', component: AdminCalendarView },
    { path: '/auth/callback', name: 'auth-callback', component: AuthCallbackView }
  ]
})

export default router
