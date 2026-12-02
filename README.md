# Starcatcher

Mirrors a user's GitHub stars to a Gitea instance.

## Usage

```
starcatcher --github-pat abcdef \
            --github-user You \
            --gitea-instance https://git.example.com \
            --gitea-pat abcdef \
            --starred-since 2026-01-01
```

Or, use the config file. Or the env vars. It's all the same to me.

By default, mirrors all of `User`'s starred repositories into new namespaces with a layout matching the original.

It can be configured to mirror all starred repos into one namespace with names of the format `owner-originalrepo`.
