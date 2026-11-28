---
title: Weather
description: Show the current outdoor conditions on the frame from a keyless source or one of four keyed ones.
---

The frame can show the current weather for your location beside the clock: the outdoor
temperature and an icon for the sky. By default it reads from Open-Meteo, which needs no account
— fill in your latitude and longitude and it works. Four other sources are available when you
want district-level data or a service you already trust; see
[Weather data sources](/manual/weather-providers/).
Set it up under **Settings → Weather**. These are current conditions, not a forecast.

![The Weather settings: data source, credentials, location, poll and retry intervals, and units](../../../assets/screenshots/weather.png)

## What it shows

On the frame, weather is the **outside** reading: the current temperature and an icon for the
sky, such as clear, cloudy, or rain. [The kiosk display](/manual/kiosk/) shows where it sits.

If you also have an outside temperature [sensor](/manual/sensors/), its reading takes priority,
and weather fills in only when no sensor reading is current. The sky icon always comes from
weather.

## Setting it up

- **Data source.** Open-Meteo by default, which needs no key. The other four ask for a key, a
  city code, or a district code instead; see
  [Weather data sources](/manual/weather-providers/) for what each one needs and for the error
  codes you may run into.
- **Latitude** and **Longitude.** Your location as decimal coordinates, for example `51.5074`
  and `-0.1278`. Required for Open-Meteo, QWeather, and OpenWeatherMap; Amap takes a district
  code or a place name instead, and sojson takes a city code. To find your coordinates, look
  them up on [latlong.net](https://www.latlong.net) or right-click your spot in a maps app.
  Left at `0, 0`, weather stays off.
- **Units.** `metric` for degrees Celsius, `imperial` for Fahrenheit, or `standard` for Kelvin.
  This sets how the temperature reads on the frame. Sources that only speak Celsius are
  converted on the frame, not on your phone.

:::note[Restart required]
Changing the data source, its credentials, the location, or the units takes effect after the
frame restarts. Poll and retry intervals apply the moment you save.
:::

## How often it updates

- **Poll interval.** How often the frame fetches fresh conditions. The default is ten minutes,
  which sits well within the free tier's limits.
- **Retry interval.** The first delay after a failed fetch. It backs off up to the poll
  interval, so a brief outage does not hammer the service.

Both apply the moment you save.

Every setting on this page maps to a key in the [configuration reference](/reference/configuration/).
