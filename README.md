# Starcatcher

Mirrors your GitHub stars to a Gitea instance.

## Installation

```bash
go install howett.net/starcatcher@latest
```

## Usage

```
starcatcher [OPTIONS]

Application Options:
  -c, --config=                     path to a config.ini
      --github-pat=PAT              Personal Access Token to GitHub [$GITHUB_PAT]
      --github-user=USER            User whose stars to mirror (if omitted, we will use the PAT to figure it out) [$GITHUB_USER]
      --starred-since=YYYY-MM-DD    Only consider repositories starred after this date [$STARRED_SINCE]
      --gitea-url=                  Base URL of Gitea instance [$GITEA_URL]
      --gitea-pat=PAT               Personal Access Token to Gitea [$GITEA_PAT]
      --dest-namespace=             Which namespace to mirror into; leave empty to match the source namespace [$GITEA_DEST_NAMESPACE]
  -n, --dry-run                     Do not write to the actual destination forge
```

Or, use the config file. Or the env vars. It's all the same to me.

By default, mirrors all of `User`'s starred repositories into new namespaces with a layout matching the original.

It can be configured to mirror all starred repos into one namespace with names of the format `owner-originalrepo`.

### config.ini

```ini
[Application Options]
; Personal Access Token to GitHub
GithubPat = 
GithubUser = 

; Base URL of Gitea instance and PAT
GiteaUrl = 
GiteaPat = 

; Which namespace should hold all mirrored repos; leave empty to create a new namespace per mirror
;DestNamespace = 

; Only consider repositories starred after this date
;StarredSince =
```
