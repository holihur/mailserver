const BASE = import.meta.env.VITE_API || ''

function headers() {
  const t = localStorage.getItem('token')
  return { 'Content-Type': 'application/json', ...(t ? { Authorization: 'Bearer ' + t } : {}) }
}

async function req(path, opts = {}) {
  const r = await fetch(BASE + path, { ...opts, headers: headers() })
  if (r.status === 401) { localStorage.removeItem('token'); if (location.pathname !== '/login') location.href = '/login' }
  const data = await r.json().catch(() => ({}))
  if (!r.ok) throw new Error(data.error || '请求失败')
  return data
}

export const api = {
  site: () => req('/api/site'),
  version: () => req('/api/version'),
  changelog: () => req('/api/changelog'),
  register: (b) => req('/api/register', { method: 'POST', body: JSON.stringify(b) }),
  login: (b) => req('/api/login', { method: 'POST', body: JSON.stringify(b) }),
  loginTOTP: (b) => req('/api/login/totp', { method: 'POST', body: JSON.stringify(b) }),
  totp: () => req('/api/totp'),
  totpSetup: () => req('/api/totp/setup', { method: 'POST' }),
  totpEnable: (code) => req('/api/totp/enable', { method: 'POST', body: JSON.stringify({ code }) }),
  totpDisable: (code) => req('/api/totp/disable', { method: 'POST', body: JSON.stringify({ code }) }),
  gdprExport: () => req('/api/gdpr/export'),
  gdprDelete: (password) => req('/api/gdpr/delete', { method: 'POST', body: JSON.stringify({ password }) }),
  me: () => req('/api/me'),
  changePassword: (oldPw, newPw) => req('/api/me/password', { method: 'POST', body: JSON.stringify({ old: oldPw, new: newPw }) }),
  logins: () => req('/api/me/logins'),
  logoutAll: () => req('/api/me/logout-all', { method: 'POST' }),
  sessions: () => req('/api/me/sessions'),
  revokeSession: (jti) => req('/api/me/sessions/' + jti, { method: 'DELETE' }),
  list: (folder = 'inbox', q = '', page = 1, sort = 'newest', group = '') =>
    req(`/api/mails?folder=${folder}&q=${encodeURIComponent(q)}&page=${page}&sort=${sort}${group ? '&group=' + group : ''}`),
  recipients: () => req('/api/mails/recipients'),
  thread: (id) => req(`/api/mails/${id}/thread`),
  unread: () => req('/api/mails/unread'),
  proxyImage: async (u: string) => {
    const r = await fetch(`${BASE}/api/proxy/image?u=${encodeURIComponent(u)}`, { headers: headers() })
    if (!r.ok) throw new Error('image fetch failed')
    return URL.createObjectURL(await r.blob())
  },
  get: (id) => req(`/api/mails/${id}`),
  send: (b) => req('/api/mails', { method: 'POST', body: JSON.stringify(b) }),
  patch: (id, b) => req(`/api/mails/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  trash: (id) => req(`/api/mails/${id}`, { method: 'DELETE' }),
  undoSend: (id) => req(`/api/mails/${id}/undo`, { method: 'POST' }),
  retrySend: (id) => req(`/api/mails/${id}/retry`, { method: 'POST' }),
  batch: (ids, action, folder = '', extra = {}) => req('/api/mails/batch', { method: 'POST', body: JSON.stringify({ ids, action, folder, ...extra }) }),
  importMails: async (file: File, folder = 'inbox') => {
    const t = localStorage.getItem('token')
    const r = await fetch(`${BASE}/api/mails/import?folder=${encodeURIComponent(folder)}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/octet-stream', ...(t ? { Authorization: 'Bearer ' + t } : {}) },
      body: file,
    })
    const data = await r.json().catch(() => ({}))
    if (!r.ok) throw new Error(data.error || '导入失败')
    return data
  },
  emptyTrash: () => req('/api/mails/batch', { method: 'POST', body: JSON.stringify({ ids: [], action: 'empty' }) }),
  contacts: () => req('/api/contacts'),
  contactCreate: (b) => req('/api/contacts', { method: 'POST', body: JSON.stringify(b) }),
  contactPatch: (id, b) => req(`/api/contacts/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  contactDelete: (id) => req(`/api/contacts/${id}`, { method: 'DELETE' }),
  directory: () => req('/api/directory'),
  external: () => req('/api/external'),
  externalCreate: (b) => req('/api/external', { method: 'POST', body: JSON.stringify(b) }),
  externalPatch: (id, b) => req(`/api/external/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  externalDelete: (id) => req(`/api/external/${id}`, { method: 'DELETE' }),
  externalTest: (id) => req(`/api/external/${id}/test`, { method: 'POST' }),
  externalSync: (id, b) => req(`/api/external/${id}/sync`, { method: 'POST', body: JSON.stringify(b || {}) }),
  aiCatalog: () => req('/api/ai/catalog'),
  aiStatus: () => req('/api/ai/status'),
  aiProviders: () => req('/api/ai/providers'),
  aiProviderCreate: (b) => req('/api/ai/providers', { method: 'POST', body: JSON.stringify(b) }),
  aiProviderPatch: (id, b) => req(`/api/ai/providers/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  aiProviderDelete: (id) => req(`/api/ai/providers/${id}`, { method: 'DELETE' }),
  aiProviderTest: (id) => req(`/api/ai/providers/${id}/test`, { method: 'POST' }),
  userWebhook: () => req('/api/webhook'),
  userWebhookSave: (b) => req('/api/webhook', { method: 'PUT', body: JSON.stringify(b) }),
  userWebhookTest: (b) => req('/api/webhook/test', { method: 'POST', body: JSON.stringify(b || {}) }),
  adminAIProviders: () => req('/api/admin/ai-providers'),
  adminAIProviderCreate: (b) => req('/api/admin/ai-providers', { method: 'POST', body: JSON.stringify(b) }),
  adminAIProviderPatch: (id, b) => req(`/api/admin/ai-providers/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  adminAIProviderDelete: (id) => req(`/api/admin/ai-providers/${id}`, { method: 'DELETE' }),
  adminAIProviderTest: (id) => req(`/api/admin/ai-providers/${id}/test`, { method: 'POST' }),
  folders: () => req('/api/folders'),
  folderCreate: (name) => req('/api/folders', { method: 'POST', body: JSON.stringify({ name }) }),
  folderPatch: (id, name) => req(`/api/folders/${id}`, { method: 'PATCH', body: JSON.stringify({ name }) }),
  folderDelete: (id) => req(`/api/folders/${id}`, { method: 'DELETE' }),
  sieve: () => req('/api/sieve'),
  sieveSave: (b) => req('/api/sieve', { method: 'PUT', body: JSON.stringify(b) }),
  sieveDelete: (id) => req(`/api/sieve/${id}`, { method: 'DELETE' }),
  sieveActivate: (id) => req(`/api/sieve/${id}/activate`, { method: 'POST' }),
  sieveCheck: (script) => req('/api/sieve/check', { method: 'POST', body: JSON.stringify({ script }) }),
  rules: () => req('/api/rules'),
  ruleCreate: (b) => req('/api/rules', { method: 'POST', body: JSON.stringify(b) }),
  rulePatch: (id, b) => req(`/api/rules/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  ruleDelete: (id) => req(`/api/rules/${id}`, { method: 'DELETE' }),
  ruleTest: (b) => req('/api/rules/test', { method: 'POST', body: JSON.stringify(b) }),
  ruleApply: (id, b) => req(`/api/rules/${id}/apply`, { method: 'POST', body: JSON.stringify(b) }),
  adminRules: () => req('/api/admin/rules'),
  adminRuleCreate: (b) => req('/api/admin/rules', { method: 'POST', body: JSON.stringify(b) }),
  adminRulePatch: (id, b) => req(`/api/admin/rules/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  adminRuleDelete: (id) => req(`/api/admin/rules/${id}`, { method: 'DELETE' }),
  adminRuleTest: (b) => req('/api/admin/rules/test', { method: 'POST', body: JSON.stringify(b) }),
  adminRuleApply: (id, b) => req(`/api/admin/rules/${id}/apply`, { method: 'POST', body: JSON.stringify(b) }),
  adminRoutes: () => req('/api/admin/routes'),
  adminRouteCreate: (b) => req('/api/admin/routes', { method: 'POST', body: JSON.stringify(b) }),
  adminRoutePatch: (id, b) => req(`/api/admin/routes/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  adminRouteDelete: (id) => req(`/api/admin/routes/${id}`, { method: 'DELETE' }),
  adminRouteTest: (domain) => req('/api/admin/routes/test', { method: 'POST', body: JSON.stringify({ domain }) }),
  adminAliases: () => req('/api/admin/aliases'),
  adminAliasCreate: (b) => req('/api/admin/aliases', { method: 'POST', body: JSON.stringify(b) }),
  adminAliasPatch: (id, b) => req(`/api/admin/aliases/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  adminAliasDelete: (id) => req(`/api/admin/aliases/${id}`, { method: 'DELETE' }),
  outbox: () => req('/api/outbox'),
  scheduled: () => req('/api/scheduled'),
  scheduledPatch: (id, b) => req(`/api/scheduled/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  scheduledDelete: (id) => req(`/api/scheduled/${id}`, { method: 'DELETE' }),
  tokens: () => req('/api/tokens'),
  tokenCreate: (name, cidrs = '', scopes = '') => req('/api/tokens', { method: 'POST', body: JSON.stringify({ name, allowed_cidrs: cidrs, scopes }) }),
  tokenPatch: (id, b) => req(`/api/tokens/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  tokenDelete: (id) => req(`/api/tokens/${id}`, { method: 'DELETE' }),
  dkimGet: () => req('/api/dkim'),
  dkimPublish: (b) => req('/api/dkim', { method: 'POST', body: JSON.stringify(b) }),
  dnsList: () => req('/api/domains'),
  dnsCreate: (b) => req('/api/domains', { method: 'POST', body: JSON.stringify(b) }),
  dnsGet: (id) => req(`/api/domains/${id}`),
  dnsDelete: (id) => req(`/api/domains/${id}`, { method: 'DELETE' }),
  dnsRecCreate: (id, b) => req(`/api/domains/${id}/records`, { method: 'POST', body: JSON.stringify(b) }),
  dnsRecDelete: (id, rid) => req(`/api/domains/${id}/records/${rid}`, { method: 'DELETE' }),
  dnsZone: async (id) => { const r = await fetch((import.meta.env.VITE_API || '') + `/api/domains/${id}/zone`, { headers: localStorage.getItem('token') ? { Authorization: 'Bearer ' + localStorage.getItem('token') } : {} }); return r.text() },
  adminOverview: () => req('/api/admin/overview'),
  adminHealth: () => req('/api/admin/health'),
  auditLogs: () => req('/api/admin/audit'),
  deliverability: () => req('/api/admin/deliverability'),
  adminDomainCheck: (domain) => req('/api/admin/domain-check?domain=' + encodeURIComponent(domain)),
  publishDeliverability: (domainId) => req('/api/admin/deliverability/publish', { method: 'POST', body: JSON.stringify({ domain_id: domainId }) }),
  dnssec: () => req('/api/admin/dnssec'),
  adminAbout: () => req('/api/admin/about'),
  adminUpdateCheck: () => req('/api/admin/update/check'),
  adminUpdate: () => req('/api/admin/update', { method: 'POST' }),
  providers: () => req('/api/admin/providers'),
  providerCreate: (b) => req('/api/admin/providers', { method: 'POST', body: JSON.stringify(b) }),
  providerDelete: (id) => req(`/api/admin/providers/${id}`, { method: 'DELETE' }),
  providerTest: (id) => req(`/api/admin/providers/${id}/test`, { method: 'POST' }),
  providerDomains: (id) => req(`/api/admin/providers/${id}/domains`),
  providerApply: (id, b) => req(`/api/admin/providers/${id}/apply`, { method: 'POST', body: JSON.stringify(b) }),
  settingsGet: () => req('/api/admin/settings'),
  relayTest: () => req('/api/admin/relay/test', { method: 'POST' }),
  settingsPatch: (b) => req('/api/admin/settings', { method: 'PATCH', body: JSON.stringify(b) }),
  webhookTest: (b) => req('/api/admin/webhook/test', { method: 'POST', body: JSON.stringify(b || {}) }),
  tlsGet: () => req('/api/admin/tls'),
  tlsManual: (b) => req('/api/admin/tls/manual', { method: 'POST', body: JSON.stringify(b) }),
  tlsDelete: () => req('/api/admin/tls', { method: 'DELETE' }),
  tlsAcme: (b) => req('/api/admin/tls/acme', { method: 'POST', body: JSON.stringify(b) }),
  dkimGenerate: (b) => req('/api/admin/dkim/generate', { method: 'POST', body: JSON.stringify(b) }),
  dkimUpload: (b) => req('/api/admin/dkim/upload', { method: 'POST', body: JSON.stringify(b) }),
  adminUsers: () => req('/api/admin/users'),
  adminUserCreate: (b) => req('/api/admin/users', { method: 'POST', body: JSON.stringify(b) }),
  adminUserPatch: (id, b) => req(`/api/admin/users/${id}`, { method: 'PATCH', body: JSON.stringify(b) }),
  adminUserDelete: (id) => req(`/api/admin/users/${id}`, { method: 'DELETE' }),
  backups: () => req('/api/admin/backups'),
  backupCreate: () => req('/api/admin/backups', { method: 'POST' }),
  backupDelete: (name) => req('/api/admin/backups?name=' + encodeURIComponent(name), { method: 'DELETE' }),
  backupRestore: (name) => req('/api/admin/backups/restore', { method: 'POST', body: JSON.stringify({ name, confirm: 'RESTORE' }) }),
  backupDownload: async (name: string) => {
    const r = await fetch(`${BASE}/api/admin/backups?action=download&name=${encodeURIComponent(name)}`, { headers: headers() })
    if (!r.ok) throw new Error('failed')
    const blob = await r.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url; a.download = name; a.click()
    URL.revokeObjectURL(url)
  },
}
