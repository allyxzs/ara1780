# ARA 1780 — Planificador de Sesiones del Entrenador

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1780 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1780 logo">

> Bloques de sesión, carga y restricciones en una pizarra — planificados antes de llegar al campo.

Local y privado: corre solo en `127.0.0.1:17800`, solo biblioteca estándar, cero dependencias, sin telemetría, nada sale de tu máquina. La interfaz y esta documentación son trilingües — inglés principal, con portugués y español (selector en la página, preferencia guardada localmente).

## Qué hace

- Carga de la sesión en unidades arbitrarias (minutos × intensidad) por bloque y en total.
- Control de tiempo contra los minutos disponibles, con alerta de exceso.
- Alertas de salto de intensidad para planificar rampas y respiros, no improvisarlos.

![ARA 1780 print](assets/print.png)

![ARA 1780 chart](assets/grafico.svg)

## Demo

```console
$ ./bin/ara1780 demo
ARA 1780 — Coach Session Planner (demo, fixed offline data)
total_min: 77 min
total_load: 488 AU
avg_intensity: 6.3 / 10
blocks: 5
- Warm-up | 12 min | 4 / 10 | 48 AU
- Rondo | 15 min | 6 / 10 | 90 AU
- Small-sided game | 24 min | 8 / 10 | 192 AU
- Finishing | 18 min | 7 / 10 | 126 AU
- Cool-down | 8 min | 4 / 10 | 32 AU
```

## Cómo ejecutarlo

```console
./bin/ara1780 serve
./bin/ara1780 analyze exemplo/sessao.json
./bin/ara1780 grafico assets/grafico.svg
```

Luego abre http://127.0.0.1:17800 — inglés por defecto, selector EN/PT/ES en el encabezado.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1780","porta":17800}` · `GET /api/demo` → resultado de la demo · `POST /api/analyze` con el JSON de `exemplo/sessao.json` → tarjetas, filas y códigos de alerta.

## Pruebas

`make check` ejecuta la suite de pruebas (núcleo, API HTTP, diccionarios trilingües de la página y enlaces de los README), verifica `assets/grafico.svg` byte a byte contra el comando `grafico` y corre la demo y el comando principal sobre el archivo de ejemplo.

## Privacidad

Sin cuentas, sin nube, sin peticiones externas. Tu entrada queda en la página/CLI de esta máquina; la única preferencia guardada es el idioma de la interfaz en `localStorage`.

## Límites honestos

Las unidades de carga son una heurística simple de planificación (estilo RPE de sesión), no una medición fisiológica. Adáptala a tus atletas, edad y orientación médica; este planificador no reemplaza a entrenadores ni profesionales de salud cualificados.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
