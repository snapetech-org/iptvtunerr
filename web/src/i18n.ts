// Messages are keyed by their English wording. `loadLanguage` runs before the
// rest of the app is imported, so module-level labels are translated too.

export const LANGUAGES: Record<string, string> = {
  en: 'English', ar: 'العربية', az: 'Azərbaycanca', bg: 'Български', bn: 'বাংলা', cs: 'Čeština',
  da: 'Dansk', de: 'Deutsch', es: 'Español', fa: 'فارسی', fr: 'Français', he: 'עברית', hi: 'हिन्दी',
  hu: 'Magyar', id: 'Bahasa Indonesia', it: 'Italiano', ja: '日本語', kk: 'Қазақ тілі', ko: '한국어',
  ms: 'Bahasa Melayu', nb: 'Norsk bokmål', nl: 'Nederlands', pl: 'Polski',
  'pt-BR': 'Português (Brasil)', 'pt-PT': 'Português (Portugal)', ru: 'Русский', sv: 'Svenska',
  th: 'ไทย', tr: 'Türkçe', uk: 'Українська', uz: 'Oʻzbekcha', vi: 'Tiếng Việt',
  'zh-Hans': '简体中文', 'zh-Hant': '繁體中文',
}
const RTL = new Set(['ar', 'fa', 'he'])
const STORAGE_KEY = 'iptvtunerr.lang'
const catalogs = import.meta.glob<Record<string, string>>('./locales/*.json', { import: 'default' })

let catalog: Record<string, string> = {}
let current = 'en'

export function matchLanguage(tag: string): string | null {
  const [base = '', ...rest] = tag.replace(/_/g, '-').split('-')
  const low = base.toLowerCase()
  const parts = rest.map(p => p.toLowerCase())
  if (low === 'zh') return parts.some(p => ['hant', 'tw', 'hk', 'mo'].includes(p)) ? 'zh-Hant' : 'zh-Hans'
  if (low === 'pt') return parts.includes('br') ? 'pt-BR' : 'pt-PT'
  const code = ({ no: 'nb', in: 'id', iw: 'he' } as Record<string, string>)[low] ?? low
  return code in LANGUAGES ? code : null
}

function preferred(): string {
  const saved = window.localStorage.getItem(STORAGE_KEY)
  for (const tag of [saved, ...window.navigator.languages]) {
    const code = tag ? matchLanguage(tag) : null
    if (code) return code
  }
  return 'en'
}

export async function loadLanguage(): Promise<void> {
  current = preferred()
  const load = catalogs[`./locales/${current}.json`]
  catalog = load ? await load() : {}
  document.documentElement.lang = current
  document.documentElement.dir = direction()
}

export function language(): string {
  return current
}

export function direction(): 'ltr' | 'rtl' {
  return RTL.has(current) ? 'rtl' : 'ltr'
}

export function setLanguage(code: string): void {
  window.localStorage.setItem(STORAGE_KEY, code)
  window.location.reload()
}

export function t(english: string, ...args: unknown[]): string {
  const template = catalog[english] ?? english
  return args.length ? template.replace(/\{(\d+)\}/g, (_, i) => String(args[Number(i)] ?? '')) : template
}
