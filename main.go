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

type date struct {
	time.Time
}

func (d *date) UnmarshalFlag(value string) (err error) {
	d.Time, err = time.Parse(time.DateOnly, value)
	return
}

type mockDestination struct{}

func (m mockDestination) HasNamespace(ctx context.Context, ns string) bool {
	_, _ = ctx, ns
	return false
}

func (m mockDestination) CreateNamespace(ctx context.Context, ns string) error {
	_ = ctx
	log.WithField("namespace", ns).Info("DRY-RUN: Would create namespace")
	return nil
}

func (m mockDestination) SetRepoDescription(ctx context.Context, ns string, name string, description string) error {
	_ = ctx
	l := log.WithField("repo", fmt.Sprintf("%s/%s", ns, name))
	l.Infof("DRY-RUN: would update description: %s", ns, description)
	return nil
}

func (m mockDestination) CreateMirrorRepo(ctx context.Context, ns string, name string, cloneUrl string, sourceToken string, description string) error {
	_ = ctx
	_ = sourceToken
	l := log.WithField("repo", fmt.Sprintf("%s/%s", ns, name))
	l.Infof("DRY-RUN: will mirror %s", cloneUrl)
	l.Infof("DRY-RUN: -> description: %s", description)
	return nil
}

var opts struct {
	Config func(s string) error `long:"config" short:"c" description:"path to a config.ini" no-ini:"true"`

	GithubPat      string `long:"github-pat" description:"Personal Access Token to GitHub" env:"GITHUB_PAT" value-name:"PAT" required:"true"`
	GithubUsername string `long:"github-user" description:"User whose stars to mirror (if omitted, we will use the PAT to figure it out)" env:"GITHUB_USER" value-name:"USER" required:"false"`

	StarredSince date `long:"starred-since" description:"Only consider repositories starred after this date" env:"STARRED_SINCE" value-name:"YYYY-MM-DD"`

	GiteaUrl           string `long:"gitea-url" description:"Base URL of Gitea instance" env:"GITEA_URL" required:"true"`
	GiteaPat           string `long:"gitea-pat" description:"Personal Access Token to Gitea" env:"GITEA_PAT" value-name:"PAT" required:"true"`
	GiteaDestNamespace string `long:"dest-namespace" description:"Which namespace to mirror into; leave empty to match the source namespace" env:"GITEA_DEST_NAMESPACE"`

	Debug  bool `short:"D" description:"Enable more verbose logging"`
	DryRun bool `short:"n" long:"dry-run" description:"Do not write to the actual destination forge"`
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

	if opts.Debug {
		log.SetLevel(log.DebugLevel)
	}

	ctx, ctrlCContextClose := signal.NotifyContext(context.Background(), os.Interrupt)

	ret := run(ctx)

	ctrlCContextClose()

	os.Exit(ret)
}

func run(ctx context.Context) int {
	giteaClient, err := gt.NewClient(opts.GiteaUrl, gt.SetToken(opts.GiteaPat))
	if err != nil {
		log.Fatal(err)
	}

	var dest Destination
	dest = mockDestination{}
	if !opts.DryRun {
		dest = &giteaDestination{giteaClient}
	}

	githubClient, err := newGithubClientWithToken(opts.GithubPat)
	if err != nil {
		log.Fatal(err)
	}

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
		r, err := githubGetAllStarred(ctx, githubClient, opts.GithubUsername, opts.StarredSince.Time)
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
		return 1
	case <-done:
	}

	// Filter out all before the star date, sort
	githubStars = slices.DeleteFunc(githubStars, func(v *github.StarredRepository) bool {
		t := v.StarredAt.Local()
		return t.Before(opts.StarredSince.Time)
	})

	slices.SortFunc(githubStars, func(a, b *github.StarredRepository) int {
		// Order descending
		return b.StarredAt.Local().Compare(a.StarredAt.Local())
	})

	p := &Planner{}
	p.AddSourceRepositories(githubStars)
	p.AddDestinationRepositories(giteaRepos)

	plan, err := p.Plan(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Infof("will mirror %d repositories and repair %d", len(plan.NewMirrors), len(plan.Repairs))

	Apply(ctx, plan, dest)

	return 0
}
