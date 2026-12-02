import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { Button, Input, Card, Badge, Select } from '../components/ui/controls'
import PageShell from '../components/PageShell'
import { useI18n } from '../lib/i18n'
import { toast } from '../lib/ui'
import { Webhook, Save, Send, Loader2 } from 'lucide-react'

// 用户级新邮件 Webhook：只影响当前账号收到的邮件。
// 系统级 Webhook 由管理员在后台配置，两级可同时生效。
export default function WebhookSettings() {
  const { t } = useI18n()
  const [s, setS] = useState<any>(null)
  const [secret, setSecret] = useState('')
  const [busy, setBusy] = useState('')
  const [msg, setMsg] = useState('')

  async function load() {
    try { setS(await api.userWebhook()) } catch (e: any) { setMsg(e.message) }
  }
  useEffect(() => { load() }, [])

  function field(k: string, v: any) { setS((prev: any) => ({ ...prev, [k]: v })) }

  async function save() {
    setBusy('save'); setMsg('')
    try {
      const body: any = {
        enabled: !!s.enabled,
        provider: s.provider || 'feishu',
        url: s.url || '',
      }
      if (secret) body.secret = secret
      const out = await api.userWebhookSave(body)
      setS(out); setSecret('')
      toast(t('webhook.saved'), { type: 'success' })
    } catch (e: any) { setMsg(e.message) } finally { setBusy('') }
  }

  async function test() {
    setBusy('test'); setMsg('')
    try {
      const r: any = await api.userWebhookTest({
        provider: s.provider || 'feishu',
        url: s.url || '',
        secret: secret || '',
      })
      setMsg(r.ok ? t('webhook.testOk') : (r.error || t('webhook.testFail')))
    } catch (e: any) { setMsg(e.message) } finally { setBusy('') }
  }

  const provider = s?.provider || 'feishu'
  const placeholder = provider === 'feishu'
    ? 'https://open.feishu.cn/open-apis/bot/v2/hook/...'
    : provider === 'dingtalk'
      ? 'https://oapi.dingtalk.com/robot/send?access_token=...'
      : provider === 'wecom'
        ? 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...'
        : 'https://example.com/webhook'

  return (
    <PageShell title={t('webhook.title')} icon={Webhook} maxWidth="max-w-2xl">
      <p className="text-sm text-muted-foreground">{t('webhook.desc')}</p>
      {!s ? <p className="text-sm text-muted-foreground">{t('common.loading')}</p> : (
        <Card className="p-4 space-y-3">
          <div className="flex items-center gap-2">
            <Webhook size={16} />
            <b className="text-sm">{t('webhook.personal')}</b>
            {s.enabled ? <Badge className="text-success">{t('common.enabled')}</Badge> : <Badge className="text-warning">{t('common.disabled')}</Badge>}
          </div>
          <p className="text-xs text-muted-foreground">{t('webhook.sysHint')}</p>

          <label className="flex items-start gap-2 text-sm">
            <input type="checkbox" className="mt-0.5" checked={!!s.enabled}
              onChange={e => field('enabled', e.target.checked)} />
            <span className="text-muted-foreground">{t('webhook.enable')}</span>
          </label>

          <div className="grid sm:grid-cols-[160px_1fr] gap-3">
            <Field label={t('webhook.provider')}>
              <Select value={provider} onChange={e => field('provider', e.target.value)}>
                <option value="feishu">{t('settings.webhookProviderFeishu')}</option>
                <option value="dingtalk">{t('settings.webhookProviderDingtalk')}</option>
                <option value="wecom">{t('settings.webhookProviderWecom')}</option>
                <option value="custom">{t('settings.webhookProviderCustom')}</option>
              </Select>
            </Field>
            <Field label={t('webhook.url')} hint={t('webhook.urlHint')}>
              <Input placeholder={placeholder} value={s.url || ''} onChange={e => field('url', e.target.value)} />
            </Field>
          </div>

          <Field label={t('webhook.secret')} hint={t('webhook.secretHint')}>
            <Input type="password"
              placeholder={s.secret_set ? t('webhook.secretKeep') : t('webhook.secretOptional')}
              value={secret} onChange={e => setSecret(e.target.value)} />
          </Field>

          <div className="flex flex-wrap items-center gap-2">
            <Button size="sm" variant="outline" type="button" onClick={test} disabled={busy === 'test'}>
              {busy === 'test' ? <Loader2 className="animate-spin" /> : <Send />}{t('webhook.test')}
            </Button>
            <Button size="sm" type="button" onClick={save} disabled={busy === 'save'}>
              {busy === 'save' ? <Loader2 className="animate-spin" /> : <Save />}{t('common.save')}
            </Button>
            {msg && <span className="text-xs text-muted-foreground break-all">{msg}</span>}
          </div>
        </Card>
      )}
    </PageShell>
  )
}

function Field({ label, hint, children }: { label: any; hint?: any; children: any }) {
  return (
    <label className="block space-y-1">
      <span className="text-sm font-medium">{label}</span>
      {children}
      {hint && <span className="block text-xs text-muted-foreground">{hint}</span>}
    </label>
  )
}
