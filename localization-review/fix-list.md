# Localization fix list

Audit of 2026-12-28. This was the list of what to fix.

## Status, 2026-12-29

Machine fixes by `gpt-6-luna` were applied: 143 translations changed. 0 listed items were judged correct as they stand (mostly names and loanwords) and left alone. Variables and alphabets were checked by script; no native speaker has reviewed the wording. The findings below are the original audit.

## How this was checked

- **Scripted checks, every string:** 55,077 translations across 33 locales.
- **Model review, sample only:** `gpt-6-luna` read 1,320 translations (2.4% of the total). Strings outside the sample have not been reviewed for meaning.
- Findings are machine judgements. Confirm each before changing it.
- `fix-list.json` beside this file lists every item.

## Summary

| Check | Translations | Distinct strings |
| --- | ---: | ---: |
| Missing | 131 | 33 |
| Model review: high | 2 | |
| Model review: medium | 10 | |

## Model review findings

| Severity | Locale | Key | English | Now | Problem | Suggested |
| --- | --- | --- | --- | --- | --- | --- |
| high | hu | `encode activity` | `encode activity` | `Nem sikerült kódolni a tevékenységadatokat` | Adds a failure meaning absent from the source and changes the label into a sentence. | `Kódolási tevékenység` |
| high | nb | `Schedule refresh failed` | `Schedule refresh failed` | `Kunne ikke oppdatere kampoversikten` | “Kampoversikten” means the match overview, not a schedule. | `Oppdatering av planen mislyktes` |
| medium | ar | `Bug position (top-left, top-right, bottom-left, bottom-right…` | `Bug position (top-left, top-right, bottom-left, bottom-right)` | `موضع الشعار (أعلى اليسار، أعلى اليمين، أسفل اليسار، أسفل اليمين)` | “Bug” is translated as “logo,” changing the setting’s meaning. | `موضع علامة البث (أعلى اليسار، أعلى اليمين، أسفل اليسار، أسفل اليمين)` |
| medium | az | `Bug position (top-left, top-right, bottom-left, bottom-right…` | `Bug position (top-left, top-right, bottom-left, bottom-right)` | `Nişanın mövqeyi (yuxarı sol, yuxarı sağ, aşağı sol, aşağı sağ)` | “Bug” is rendered as “badge/insignia,” which is not the overlay indicator here. | `Üst-üstə düşən göstəricinin mövqeyi (yuxarı sol, yuxarı sağ, aşağı sol, aşağı sağ)` |
| medium | bg | `Bug position (top-left, top-right, bottom-left, bottom-right…` | `Bug position (top-left, top-right, bottom-left, bottom-right)` | `Позиция на логото (горе вляво, горе вдясно, долу вляво, долу вдясно)` | “Bug” is translated as “logo,” changing the setting’s meaning. | `Позиция на екранния индикатор (горе вляво, горе вдясно, долу вляво, долу вдясно)` |
| medium | fa | `Category curation, ordering, backups, virtual channels.` | `Category curation, ordering, backups, virtual channels.` | `گزینش و مرتب‌سازی دسته‌ها، کانال‌های پشتیبان و کانال‌های مجازی.` | “Backup channels” is added, changing the meaning of “backups.” | `گزینش و مرتب‌سازی دسته‌ها، پشتیبان‌گیری و کانال‌های مجازی.` |
| medium | fr | `Bug image URL` | `Bug image URL` | `URL de l’image incrustée` | “Image incrustée” means an overlaid image; “Bug” here refers to the channel logo. | `URL de l’image du logo` |
| medium | fr | `Exact backups` | `Exact backups` | `Chaînes de secours identiques` | The translation says identical fallback streams, while “backups” refers to backup copies. | `Sauvegardes exactes` |
| medium | nl | `Tuner base` | `Tuner base` | `Tunerbasis` | “Tunerbasis” means a tuner foundation or base, rather than its base address or URL. | `Basisadres van de tuner` |
| medium | pt-BR | `Tuner base` | `Tuner base` | `Base do sintonizador` | “Base do sintonizador” can mean the tuner’s physical base, not its base address. | `Endereço base do sintonizador` |
| medium | pt-PT | `Tuner base` | `Tuner base` | `Base do sintonizador` | “Base do sintonizador” can mean the tuner’s physical base, not its base address. | `Endereço base do sintonizador` |
| medium | zh-Hant | `Schedule conflict` | `Schedule conflict` | `賽程衝突` | 「賽程」usually means a sports schedule, not a tuner recording schedule. | `排程衝突` |

## Missing

No translation; users see english.

By locale: nl 15, de 15, id 11, fr 10, da 9, sv 8, nb 7, pl 6, ms 6, cs 6, uz 5, it 5, tr 3, pt-PT 3, pt-BR 3, hu 3, bn 3, az 3, hi 2, es 2, vi 1, ru 1, ko 1, ja 1, fa 1, bg 1

| Catalog | Key | English | Locales |
| --- | --- | --- | --- |
| `server-ui` | `ready / not_ready)` | `ready / not_ready)` | cs, da, de, hu, id, it, ms, nb +7 |
| `server-ui` | `Logo` | `Logo` | cs, da, de, fr, id, it, ms, nb +4 |
| `server-ui` | `Port` | `Port` | az, cs, da, de, fr, hu, id, ms +4 |
| `server-ui` | `Banner` | `Banner` | az, cs, da, de, es, id, it, nb +3 |
| `server-ui` | `Port {0} · v{1}` | `Port {0} · v{1}` | az, cs, da, de, fr, id, ms, nb +3 |
| `server-ui` | `ok / loading)` | `ok / loading)` | cs, de, fa, hu, id, ja, ru, tr +1 |
| `server-ui` | `Auto` | `Auto` | da, fr, it, ms, nb, pl, sv |
| `server-ui` | `Manual` | `Manual` | es, id, ms, pt-BR, pt-PT |
| `server-ui` | `Start (UTC)` | `Start (UTC)` | da, nb, nl, sv |
| `server-ui` | `Version` | `Version` | da, de, fr, sv |
| `server-ui` | `Ghost Hunter` | `Ghost Hunter` | bn, de, nl |
| `server-ui` | `HDHR Discover` | `HDHR Discover` | bg, nl, sv |
| `server-ui` | `Position` | `Position` | de, fr, sv |
| `server-ui` | `Routing` | `Routing` | da, de, pl |
| `server-ui` | `Detail` | `Detail` | de, nl |
| `server-ui` | `Migration` | `Migration` | de, fr |
| `server-ui` | `Mode` | `Mode` | fr, id |
| `server-ui` | `Runtime` | `Runtime` | id, nl |
| `server-ui` | `Set it to the URL your media server will use, for example ht…` | `Set it to the URL your media server will use, for example http://192.168.1.10:5004.` | bn, hi |
| `server-ui` | `Tuner + transport` | `Tuner + transport` | id, nl |
| `server-ui` | `Use a full URL such as http://192.168.1.10:5004.` | `Use a full URL such as http://192.168.1.10:5004.` | bn, hi |
| `server-ui` | `Workflow` | `Workflow` | de, nl |
| `server-ui` | `Workflow · {0}` | `Workflow · {0}` | de, nl |
| `server-ui` | `Workflows` | `Workflows` | de, nl |
| `server-ui` | `Context` | `Context` | nl |
| `server-ui` | `Deck URL` | `Deck URL` | ko |
| `server-ui` | `Incidents` | `Incidents` | fr |
| `server-ui` | `Live M3U` | `Live M3U` | nl |
| `server-ui` | `Mode: {0}` | `Mode: {0}` | id |
| `server-ui` | `Password` | `Password` | it |
| `server-ui` | `Programmes` | `Programmes` | fr |
| `server-ui` | `Recorder` | `Recorder` | nl |
| `server-ui` | `{0}s auto` | `{0}s auto` | pt-PT |
