// Translates the server-rendered and legacy deck pages in the browser. Messages
// are keyed by their English wording; `{0}` stands for a changing value.
(function () {
  'use strict'
  var LANGUAGES = {
    en: 'English', ar: 'العربية', az: 'Azərbaycanca', bg: 'Български', bn: 'বাংলা', cs: 'Čeština',
    da: 'Dansk', de: 'Deutsch', es: 'Español', fa: 'فارسی', fr: 'Français', he: 'עברית', hi: 'हिन्दी',
    hu: 'Magyar', id: 'Bahasa Indonesia', it: 'Italiano', ja: '日本語', kk: 'Қазақ тілі', ko: '한국어',
    ms: 'Bahasa Melayu', nb: 'Norsk bokmål', nl: 'Nederlands', pl: 'Polski',
    'pt-BR': 'Português (Brasil)', 'pt-PT': 'Português (Portugal)', ru: 'Русский', sv: 'Svenska',
    th: 'ไทย', tr: 'Türkçe', uk: 'Українська', uz: 'Oʻzbekcha', vi: 'Tiếng Việt',
    'zh-Hans': '简体中文', 'zh-Hant': '繁體中文'
  }
  var RTL = ['ar', 'fa', 'he']
  // Shared with the React app, so one choice covers both.
  var STORAGE_KEY = 'iptvtunerr.lang'
  var base = document.currentScript.src.replace(/i18n\.js(\?.*)?$/, 'i18n/')

  function match(tag) {
    var parts = String(tag || '').replace(/_/g, '-').split('-')
    var low = parts.shift().toLowerCase()
    parts = parts.map(function (p) { return p.toLowerCase() })
    if (low === 'zh') return parts.some(function (p) { return ['hant', 'tw', 'hk', 'mo'].indexOf(p) >= 0 }) ? 'zh-Hant' : 'zh-Hans'
    if (low === 'pt') return parts.indexOf('br') >= 0 ? 'pt-BR' : 'pt-PT'
    var code = { no: 'nb', 'in': 'id', iw: 'he' }[low] || low
    return LANGUAGES[code] ? code : null
  }

  function preferred() {
    var tags = [window.localStorage.getItem(STORAGE_KEY)].concat(navigator.languages || [])
    for (var i = 0; i < tags.length; i++) {
      var code = tags[i] && match(tags[i])
      if (code) return code
    }
    return 'en'
  }

  var exact = Object.create(null)
  var patterns = []

  function lookup(core) {
    if (core in exact) return exact[core]
    for (var i = 0; i < patterns.length; i++) {
      var found = patterns[i].re.exec(core)
      if (found) {
        var order = patterns[i].order
        return patterns[i].to.replace(/\{(\d+)\}/g, function (_, n) {
          var value = found[order.indexOf(n) + 1] || ''
          return exact[value] || value
        })
      }
    }
    return null
  }

  function translate(text) {
    var parts = /^(\s*)([\s\S]*?)(\s*)$/.exec(text)
    var core = parts[2].replace(/\s+/g, ' ')
    if (!core) return text
    var out = lookup(core)
    return out === null ? text : parts[1] + out + parts[3]
  }

  var ATTRIBUTES = ['title', 'placeholder', 'aria-label', 'alt']
  var SKIP = 'script, style, pre, code, textarea, [data-no-i18n]'
  // What was last written to a node, so our own changes are not translated again.
  var written = new WeakMap()

  function visitText(node) {
    var parent = node.parentElement
    if (!parent || parent.closest(SKIP) || written.get(node) === node.nodeValue) return
    var out = translate(node.nodeValue)
    if (out !== node.nodeValue) {
      written.set(node, out)
      node.nodeValue = out
    }
  }

  function visitElement(element) {
    if (element.closest('[data-no-i18n]')) return
    ATTRIBUTES.forEach(function (name) {
      var value = element.getAttribute(name)
      if (!value) return
      var out = translate(value)
      if (out !== value) element.setAttribute(name, out)
    })
  }

  function visit(root) {
    if (root.nodeType === Node.TEXT_NODE) return visitText(root)
    if (root.nodeType !== Node.ELEMENT_NODE) return
    visitElement(root)
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT)
    for (var node = walker.nextNode(); node; node = walker.nextNode()) {
      if (node.nodeType === Node.TEXT_NODE) visitText(node)
      else visitElement(node)
    }
  }

  function escapeRegExp(text) {
    return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  }

  function load(catalog) {
    Object.keys(catalog).forEach(function (english) {
      var pieces = english.split(/\{(\d+)\}/)
      if (pieces.length === 1) {
        exact[english] = catalog[english]
        return
      }
      var source = '', order = [], literal = 0
      pieces.forEach(function (piece, i) {
        if (i % 2) { source += '([\\s\\S]*?)'; order.push(piece) }
        else { source += escapeRegExp(piece); literal += piece.trim().length }
      })
      patterns.push({ re: new RegExp('^' + source + '$'), order: order, to: catalog[english], literal: literal })
    })
    patterns.sort(function (a, b) { return b.literal - a.literal })
  }

  function picker(current) {
    var select = document.createElement('select')
    select.setAttribute('data-no-i18n', '')
    select.setAttribute('aria-label', 'Language')
    select.style.cssText = 'position:fixed;inset-block-end:8px;inset-inline-end:8px;z-index:1000;max-width:11rem;padding:2px 4px;font:12px sans-serif'
    Object.keys(LANGUAGES).forEach(function (code) {
      select.add(new Option(LANGUAGES[code], code, false, code === current))
    })
    select.addEventListener('change', function () {
      window.localStorage.setItem(STORAGE_KEY, select.value)
      window.location.reload()
    })
    document.body.appendChild(select)
  }

  function start() {
    var current = preferred()
    picker(current)
    if (current === 'en') return
    fetch(base + current + '.json')
      .then(function (response) { return response.ok ? response.json() : Promise.reject(new Error(response.status)) })
      .then(function (catalog) {
        load(catalog)
        document.documentElement.lang = current
        document.documentElement.dir = RTL.indexOf(current) >= 0 ? 'rtl' : 'ltr'
        var confirmDialog = window.confirm, alertDialog = window.alert
        window.confirm = function (message) { return confirmDialog.call(window, translate(String(message))) }
        window.alert = function (message) { alertDialog.call(window, translate(String(message))) }
        document.title = translate(document.title)
        visit(document.body)
        new MutationObserver(function (changes) {
          changes.forEach(function (change) {
            if (change.type === 'childList') change.addedNodes.forEach(visit)
            else if (change.type === 'characterData') visitText(change.target)
            else visitElement(change.target)
          })
        }).observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRIBUTES })
      })
      .catch(function (error) { console.warn('translation unavailable', error) })
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start)
  else start()
})()
