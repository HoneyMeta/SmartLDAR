import { createRouter, createWebHistory } from 'vue-router'
import { session, loadSession } from './store'
import { api, setUnauthorizedHandler } from './api'
import { t } from './i18n'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: () => import('./views/Login.vue'), meta: { public: true } },
    {
      path: '/',
      component: () => import('./layout/Shell.vue'),
      children: [
        { path: '', component: () => import('./views/Dashboard.vue'), meta: { title: t('工作台') } },
        { path: 'groups', component: () => import('./views/Groups.vue'), meta: { title: t('群组与标点') } },
        { path: 'groups/:id', component: () => import('./views/GroupDetail.vue'), meta: { title: t('群组') } },
        { path: 'plans', component: () => import('./views/Plans.vue'), meta: { title: t('检测计划') } },
        { path: 'tasks/:id', component: () => import('./views/TaskDetail.vue'), meta: { title: t('检测任务') } },
        { path: 'repairs', component: () => import('./views/Repairs.vue'), meta: { title: t('维修') } },
        { path: 'repairs/:id', component: () => import('./views/RepairDetail.vue'), meta: { title: t('维修任务') } },
        { path: 'leaks', component: () => import('./views/Leaks.vue'), meta: { title: t('泄漏分析') } },
        { path: 'qc', component: () => import('./views/QC.vue'), meta: { title: t('仪器检查与本底') } },
        { path: 'selfcheck', component: () => import('./views/SelfCheck.vue'), meta: { title: t('合规自查') } },
        { path: 'emission', component: () => import('./views/Emission.vue'), meta: { title: t('排放核算') } },
        { path: 'estimate', component: () => import('./views/Estimate.vue'), meta: { title: t('排放量试算') } },
        { path: 'reports', component: () => import('./views/Reports.vue'), meta: { title: t('报告与导出') } },
        { path: 'ai/drafts', component: () => import('./views/AIDrafts.vue'), meta: { title: t('AI 待批') } },
        { path: 'ai/workers', component: () => import('./views/AIWorkers.vue'), meta: { title: t('数字员工') } },
        { path: 'ai/kb', component: () => import('./views/KB.vue'), meta: { title: t('法规知识库') } },
        { path: 'admin/users', component: () => import('./views/Users.vue'), meta: { title: t('账号与角色') } },
        { path: 'admin/audit', component: () => import('./views/Audit.vue'), meta: { title: t('审计日志') } },
        { path: 'admin/settings', component: () => import('./views/Settings.vue'), meta: { title: t('系统设置') } },
        { path: 'admin/templates', component: () => import('./views/ReportTemplates.vue'), meta: { title: t('报告模板') } },
        { path: 'ext', component: () => import('./views/Ext.vue'), meta: { title: t('二开变更集') } },
        { path: 'ext/reports/:name?', component: () => import('./views/ExtReports.vue'), meta: { title: t('自定义报表') } },
        { path: 'packs', component: () => import('./views/Packs.vue'), meta: { title: t('标准与模板包') } },
        { path: 'account', component: () => import('./views/Account.vue'), meta: { title: t('我的账号') } },
        { path: 'e/:entity', component: () => import('./views/EntityList.vue'), meta: { title: '' } },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

setUnauthorizedHandler(() => {
  session.user = null
  if (router.currentRoute.value.path !== '/login') router.replace({ path: '/login', query: { next: router.currentRoute.value.fullPath } })
})

router.beforeEach(async (to) => {
  if (!session.health) session.health = await api.get('/api/health').catch(() => null)
  if (to.meta.public) return true
  if (!session.user) {
    try {
      await loadSession()
    } catch {
      return { path: '/login', query: { next: to.fullPath } }
    }
  }
  if (session.user?.must_change_password && to.path !== '/account') return { path: '/account', query: { first: '1' } }
  return true
})
