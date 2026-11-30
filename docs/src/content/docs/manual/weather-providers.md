---
title: Weather data sources
description: Choose between Open-Meteo, QWeather, Amap, sojson and OpenWeatherMap, and what each source needs to work.
---

The frame can read current conditions from five sources. Two of them need no account at all:
Open-Meteo, the default, which is why weather works out of the box, and sojson; the others trade a
free key for a source that covers mainland China at district level, or for a service you may already
pay for.

Pick one under **Settings → Weather → Data source**. The form shows only the fields that source
needs, and values you entered for another source are kept, so switching back and forth never
loses a key.

## At a glance

| Source           | Key                  | Location given as | Resolution | Free tier                    | Notes                                          |
| ---------------- | -------------------- | ----------------- | ---------- | ---------------------------- | ---------------------------------------------- |
| `openmeteo`      | none                 | `lat` / `lon`     | city       | free for non-commercial use  | **Default.** Works with no account.            |
| `qweather`       | host + key           | `lon,lat`         | district   | ≈1000 requests/day           | Must use your account's own API host.          |
| `amap`           | Web service key      | `adcode`          | district   | ≈5000 requests/month         | Returns a Chinese condition word, no icon code.|
| `sojson`         | none                 | `city_code`       | city       | none promised                | Third-party mirror over plain HTTP.            |
| `openweathermap` | key                  | `lat` / `lon`     | city       | 1000 requests/day            | The original source, kept for existing setups. |

All five end up as the same two readings the kiosk draws — a temperature in your chosen `units`
and one of the built-in sky icons — so the overlay looks identical whichever you pick.

## Open-Meteo (default)

No key, no quota, no account. Fill in **Latitude** and **Longitude** and weather starts on the
next poll. Open-Meteo blends global weather models, which is city-level accurate and plenty for
a frame that shows one icon and one number.

If the coordinates are left at `0, 0`, weather stays off rather than showing conditions for the
Gulf of Guinea.

## QWeather (和风天气)

QWeather serves every account from its own host name, so the shared public domains are rejected.
In the [QWeather console](https://console.qweather.com) copy the **API Host** shown for your
project and create an **API Key**, then fill in:

- **API Host** — for example `abcdef.re.qweatherapi.com`. Paste it with or without `https://`;
  the frame normalises it.
- **API Key** — sent as the `X-QW-Api-Key` header.
- **Latitude** / **Longitude** — QWeather is asked for `lon,lat` under the hood.

| Code | Meaning                                                            |
| ---- | ------------------------------------------------------------------ |
| 204  | No data for this location.                                         |
| 401  | Authentication failed: host and key do not match, or the key is off.|
| 402  | Quota exceeded, or the subscription is not active.                 |
| 403  | No permission for this endpoint: host and key from different accounts.|
| 404  | Unknown location.                                                  |
| 429  | Rate limit exceeded; raise the poll interval.                      |

The free subscription is for non-commercial use. Check the current terms before shipping a
product that depends on it.

## Amap (高德)

Amap needs a key of the **Web service** type. A JavaScript, Android, or iOS key looks fine in
the console but every request comes back with `10009` — this is the most common setup mistake.

In the [Amap console](https://console.amap.com) create an application, add a key, and choose
**Web服务** (Web service) as the platform. Then fill in:

- **API Key** — the Web service key.
- **District code or place name** — either the six-digit administrative code, for example
  `110000` for Beijing, or a name such as `南宁`. A name is resolved once through Amap's
  geocoding endpoint, so it costs one extra request and then behaves like a code. A URL that
  contains the code can be pasted as-is. Codes are listed in
  [Amap's district reference](https://lbs.amap.com/api/webservice/guide/api/district).

| infocode | Meaning                                                       |
| -------- | ------------------------------------------------------------- |
| 10001    | Invalid key.                                                  |
| 10003    | Daily quota for this key is used up.                          |
| 10009    | Wrong key type — create a **Web service** key.                |
| 10010    | IP restriction on the key.                                    |
| 10012    | Key not enabled for the weather service.                      |
| 10021    | Monthly quota used up; consider a longer poll interval.        |
| 10029    | Concurrency limit; raise the poll interval.                   |
| 20003    | Unknown adcode.                                               |

The personal free tier allows roughly 5000 requests a month. At the default ten-minute poll
that is about 4300 — close to the limit — so consider a 30-minute interval if weather is the
only thing using the key.

## sojson

A keyless community aggregator whose data comes from the China Meteorological Administration
feed. Fill in the **City code** only: the 101-prefixed code, for example `101010100` for
Beijing. If you do not know it, open the city on [weather.com.cn](http://www.weather.com.cn/)
and copy the number at the end of the address bar — pasting the whole URL works too, since the
frame extracts the code. Unlike Amap, sojson has no lookup endpoint, so a city name alone
cannot be resolved here.

Be aware of what you are relying on:

- it speaks **plain HTTP**, so the request and response are not encrypted;
- there is **no SLA and no documented quota** — the endpoint can change shape or disappear;
- the icons and wording can lag the official feed.

It is offered because it is the only keyless way to get mainland-China city data, but treat it
as a stop-gap. If it stops working, switch to `qweather` or `amap`.

## OpenWeatherMap

The source the frame shipped with. It still works exactly as before: fill in the API key and
coordinates, and nothing else changes. New setups do not need it, since Open-Meteo covers the
same ground without a key.

## Why not read 中国天气网 (weather.com.cn) directly

The China Weather website has **no public API**. The old trick of fetching
`weather.com.cn/data/{cityId}.html` now answers with a redirect to a 404 page, so scraping it
would break on any layout change — and would be against the site's terms.

- `sojson` is effectively a mirror of that feed, which is why it is documented as a compromise.
- For licensed, production-grade access, the proper route is
  [data.cma.cn](https://data.cma.cn) (China Meteorological Data Service Centre): register,
  request the dataset you need, and follow its attribution and redistribution terms. A
  commercial product needs a licence, so it is documented here as the long-term option rather
  than wired in as a default.

A new source is a small adapter: implement the fetcher interface in `internal/weather` and
register it under a name; the settings dropdown and validation pick it up from the registry.

## When a fetch fails

The frame keeps the last good reading on screen, so a brief outage does not blank the overlay.
If every fetch keeps failing for about an hour (six consecutive attempts at the default
interval), the reading is cleared rather than shown as if it were current. Failures are logged
with the provider's own error code so the cause is visible in the journal.

Polling every ten minutes is 144 requests a day per location, which is comfortable for every
source above. Poll and retry intervals apply immediately; changing the source, its credentials,
the location, or the units needs a restart.
