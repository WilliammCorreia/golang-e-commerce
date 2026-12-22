# E-commerce en ligne de commande

Projet Go (M2) : une plateforme d'achat en ligne utilisable depuis le terminal.

- une **API HTTP** (`net/http`, sans framework) avec une base **SQLite** (`database/sql`) ;
- une **application client** et une **application administrateur**, deux CLI séparées construites avec Charm (bubbletea, bubbles, huh, lipgloss) ;
- un accès **SSH** aux deux applications.

## Prérequis

- Docker et Docker Compose
- Go 1.27.4 (facultatif, pour l'éditeur : tout peut se lancer dans le conteneur)

## Lancer en développement

```bash
docker compose up -d --build   # démarre le conteneur Go
docker compose exec go sh      # ouvre un shell dedans
```

Puis, dans le conteneur :

```sh
go run ./cmd/seed     # données de démonstration (base vide uniquement)
go run ./cmd/server   # API
go run ./cmd/client   # application client
go run ./cmd/admin    # application administrateur
go run ./cmd/ssh      # accès SSH aux deux applications (port 2222)
go test ./...         # tests
```

Pour arrêter : `docker compose down`.

## Accès SSH

Avec l'API et `go run ./cmd/ssh` lancés dans le conteneur, depuis ta machine :

```bash
ssh -p 2222 localhost         # application client
ssh -p 2222 admin@localhost   # application administrateur
```

## Données de démonstration

`go run ./cmd/seed` remplit une base vide (le seed s'arrête si des comptes
existent déjà) avec un catalogue, des comptes et des commandes :

| Compte | Mot de passe | Rôle |
|---|---|---|
| `admin@boutique.fr` | `AdminBoutique2026!` | administrateur |
| `alice@example.com` | `AliceBoutique2026!` | une commande payée, une annulée |
| `bruno@example.com` | `BrunoBoutique2026!` | un panier rempli, une commande en attente |
| `charlie@example.com` | `CharlieBoutique2026!` | compte non confirmé, code `ABC123` |

Produits du catalogue : `PDT-CLAVIE`, `PDT-SOURIS`, `PDT-ECRAN1`,
`PDT-CASQUE`, `PDT-THE001` et `PDT-CAHIER`. Pour repartir de zéro, supprime
`ecommerce.db` puis relance le seed.

## Déploiement sur un serveur (VPS)

Sur le VPS, avec Docker installé et le dépôt cloné :

```sh
docker compose -f compose.prod.yaml up -d --build
```

Ensuite, depuis n'importe quel ordinateur, avec les comptes des données de
démonstration ci-dessous :

- `ssh -p 2222 admin@<adresse-du-vps>` pour l'administration ;
- `ssh -p 2222 client@<adresse-du-vps>` pour la boutique.

## Organisation du code

```
cmd/
  server/     point d'entrée de l'API
  client/     point d'entrée de l'application client
  admin/      point d'entrée de l'application administrateur
  ssh/        serveur SSH (wish) qui sert les deux applications
  seed/       données de démonstration (développement)
internal/
  api/        routeur, handlers, middleware d'authentification
  apiclient/  client HTTP utilisé par les deux applications
  ids/        identifiants métier (PDT-, BSK-, CMD-) et codes aléatoires
  mailer/     envoi des codes (écrits dans les logs en développement)
  model/      types métier partagés
  password/   hashage, et comparaison des mots de passes
  store/      accès à la base SQLite
  tui/        interfaces Charm
```

## Équipe

- WilliammCorreia : comptes, serveur, gestion des utilsateurs, SSH, Docker et déploiement
- VincentG-C : catalogue, panier, gestion des produits
- yasyasbdr : paiement, commandes, gestion des commandes, base des interfaces
