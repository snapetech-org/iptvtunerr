---
id: localization
type: reference
status: stable
tags: [web, localization]
---

# Web interface translations

English plus 33 languages, machine-drafted. Messages are keyed by their English wording.

- React app: `t('Text {0}', value)` from `web/src/i18n.ts`, catalogs in `web/src/locales/`. Rebuild and commit `internal/webui/static/dist` after changing either.
- Login, legacy deck and tuner `/ui/` pages: `internal/uii18n/translate.js` translates the page in the browser from `internal/uii18n/locales/`. A new message needs an entry in each catalog.
- One choice (`iptvtunerr.lang` in the browser) covers both.
