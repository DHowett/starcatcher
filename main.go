package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"sync"
	"time"

	gt "gitea.dev/sdk"
	"github.com/google/go-github/github"

	"github.com/jessevdk/go-flags"

	log "github.com/sirupsen/logrus"
)

func mapFunc[S ~[]V, K comparable, V any](s S, f func(v V) K) map[K]V {
	m := make(map[K]V, len(s))
	for _, v := range s {
		m[f(v)] = v
	}
	return m
}

type date struct {
	time.Time
}

func (d *date) UnmarshalFlag(value string) (err error) {
	d.Time, err = time.Parse(time.DateOnly, value)
	return
}

var opts struct {
	Config func(s string) error `long:"config" short:"c" description:"path to a config.ini" no-ini:"true"`

	GithubPat      string `long:"github-pat" description:"Personal Access Token to GitHub" env:"GITHUB_PAT" value-name:"PAT" required:"true"`
	GithubUsername string `long:"github-user" description:"User whose stars to mirror (if omitted, we will use the PAT to figure it out)" env:"GITHUB_USER" value-name:"USER" required:"false"`

	StarredSince date `long:"starred-since" description:"Only consider repositories starred after this date" env:"STARRED_SINCE" value-name:"YYYY-MM-DD"`

	GiteaUrl           string `long:"gitea-url" description:"Base URL of Gitea instance" env:"GITEA_URL" required:"true"`
	GiteaPat           string `long:"gitea-pat" description:"Personal Access Token to Gitea" env:"GITEA_PAT" value-name:"PAT" required:"true"`
	GiteaDestNamespace string `long:"dest-namespace" description:"Which namespace to mirror into; leave empty to match the source namespace" env:"GITEA_DEST_NAMESPACE"`
}

func main() {
	p := flags.NewParser(&opts, flags.Default)
	opts.Config = func(path string) error {
		ini := flags.NewIniParser(p)
		return ini.ParseFile(path)
	}

	_, err := p.Parse()
	if err != nil {
		if flags.WroteHelp(err) {
			os.Exit(0)
		}
		os.Exit(1)
	}

	giteaClient, err := gt.NewClient(opts.GiteaUrl, gt.SetToken(opts.GiteaPat))
	if err != nil {
		log.Fatal(err)
	}

	githubClient, err := newGithubClientWithToken(opts.GithubPat)
	if err != nil {
		log.Fatal(err)
	}

	ctx, ctrlCContextClose := signal.NotifyContext(context.Background(), os.Interrupt)

	if opts.GithubUsername == "" {
		log.Info("Discovering GitHub username")
		u, err := githubGetUsername(ctx, githubClient)
		if err != nil {
			log.Fatal(err)
		}
		opts.GithubUsername = u
	}

	log.Infof("Looking for %s' starred repositories", opts.GithubUsername)
	if !opts.StarredSince.Time.IsZero() {
		log.Infof("... on or after %s", opts.StarredSince.Time.Format(time.DateOnly))
	}

	var githubStars []*github.StarredRepository
	var giteaRepos []*gt.Repository

	var wg sync.WaitGroup

	done := make(chan bool)
	wg.Go(func() {
		r, err := githubGetAllStarred(ctx, githubClient, opts.GithubUsername)
		if err != nil {
			log.Fatal(err)
		}
		githubStars = r
	})

	wg.Go(func() {
		r, err := giteaGetAllMirrors(ctx, giteaClient, opts.GiteaDestNamespace)
		if err != nil {
			log.Fatal(err)
		}
		giteaRepos = r
	})

	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-ctx.Done():
		log.Warn("bailing out")
		os.Exit(1)
	case <-done:
	}

	ctrlCContextClose()

	githubStars = slices.DeleteFunc(githubStars, func(v *github.StarredRepository) bool {
		t := v.StarredAt.Local()
		return t.Before(opts.StarredSince.Time)
	})

	slices.SortFunc(githubStars, func(a, b *github.StarredRepository) int {
		// Order descending
		return b.StarredAt.Local().Compare(a.StarredAt.Local())
	})

	giteaRepoSet := mapFunc(giteaRepos, func(r *gt.Repository) string {
		return r.FullName
	})

	giteaMirrorSet := mapFunc(giteaRepos, func(r *gt.Repository) string {
		return r.OriginalURL
	})

	for _, v := range githubStars {
		fn := v.Repository.GetFullName()
		logger := log.WithField("src", fn)

		if m, ok := giteaMirrorSet[v.Repository.GetCloneURL()]; ok {
			logger.WithFields(log.Fields{
				"match": "clone_url",
				"dest":  m.FullName,
			}).Print("repo found")
			continue
		}

		destNamespace, destName := v.Repository.GetOwner().GetLogin(), v.Repository.GetName()
		if opts.GiteaDestNamespace != "" {
			destName = fmt.Sprintf("%s-%s", destNamespace, destName)
			destNamespace = opts.GiteaDestNamespace
		}

		n := fmt.Sprintf("%s/%s", destNamespace, destName)
		logger = logger.WithField("dest", n)

		if _, ok := giteaRepoSet[n]; ok {
			logger.WithField("match", "name").Print("repo found")
		} else {
			logger.Warn("repo needs mirroring")
		}
	}
}
