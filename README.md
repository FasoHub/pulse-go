# FasoHub Pulse for Laravel Go (`pulse-go`)

> Observabilité temps réel, métriques applicatives et diagnostic pour Laravel Go — port idiomatique de `laravel/pulse`.

[![Priorité](https://img.shields.io/badge/priorit%C3%A9-P2-blue)](https://github.com/FasoHub/ecosystem)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-green.svg)](LICENSE)

## À propos

`pulse-go` fait partie de l’écosystème [FasoHub](https://github.com/FasoHub/ecosystem). Il porte les fonctionnalités de `laravel/pulse` vers **Laravel Go**.

- Dépôt Rust frère : [`FasoHub/pulse-rs`](https://github.com/FasoHub/pulse-rs)
- Roadmap globale : [`FasoHub/ecosystem`](https://github.com/FasoHub/ecosystem)
- Suivi de parité : [`docs/parity.md`](docs/parity.md)

## Installation

```bash
go get github.com/fasohub/pulse-go
```

## Compatibilité

| `pulse-go` | Laravel Go | Référence Laravel PHP |
|---|---|---|
| `0.1.x` (en préparation) | `0.4.x` | `11.x`, `12.x` (`laravel/pulse`) |

## Développement local

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Contribuer & Sécurité

Consulte [CONTRIBUTING.md](CONTRIBUTING.md) et [SECURITY.md](SECURITY.md).

## Licence

Distribué sous licence [MIT](LICENSE).
