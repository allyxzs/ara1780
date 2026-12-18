# ARA 1780 — Planejador de Sessões do Treinador

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1780 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1780 logo">

> Blocos de sessão, carga e restrições num quadro só — planejados antes de chegar ao campo.

Local e privado: roda só em `127.0.0.1:17800`, apenas biblioteca padrão, zero dependências, sem telemetria, nada sai da sua máquina. A interface e esta documentação são trilíngues — inglês principal, com português e espanhol (seletor na página, preferência salva localmente).

## O que faz

- Carga da sessão em unidades arbitrárias (minutos × intensidade) por bloco e no total.
- Conferência de tempo contra os minutos disponíveis, com alerta de estouro.
- Alertas de salto de intensidade para rampas e respiros serem planejados, não improvisados.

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

## Como rodar

```console
./bin/ara1780 serve
./bin/ara1780 analyze exemplo/sessao.json
./bin/ara1780 grafico assets/grafico.svg
```

Depois abra http://127.0.0.1:17800 — inglês por padrão, seletor EN/PT/ES no topo.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1780","porta":17800}` · `GET /api/demo` → resultado da demo · `POST /api/analyze` com o JSON de `exemplo/sessao.json` → cartões, linhas e códigos de alerta.

## Testes

`make check` roda a suíte de testes (núcleo, API HTTP, dicionários trilíngues da página e links dos READMEs), confere `assets/grafico.svg` byte a byte contra o comando `grafico` e roda a demo e o comando principal no arquivo de exemplo.

## Privacidade

Sem contas, sem nuvem, sem requisições externas. Sua entrada fica na página/CLI nesta máquina; a única preferência salva é o idioma da interface em `localStorage`.

## Limites honestos

As unidades de carga são uma heurística simples de planejamento (estilo RPE de sessão), não uma medição fisiológica. Adapte aos seus atletas, faixa etária e orientação médica; este planejador não substitui treinadores nem profissionais de saúde qualificados.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
