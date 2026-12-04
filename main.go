package main

import (
	"context"
	"os"
	"os/signal"
	"time"

	"github.com/google/go-github/github"
	"golang.org/x/oauth2"

	"github.com/jessevdk/go-flags"

	log "github.com/sirupsen/logrus"
)

func githubGetUsername(ctx context.Context, client *github.Client) (string, error) {
	u, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return "", err
	}
	return u.GetLogin(), nil
}

func githubGetAllStarred(ctx context.Context, client *github.Client, user string) ([]*github.StarredRepository, error) {
	opt := &github.ActivityListStarredOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	repos := make([]*github.StarredRepository, 0, 16)
	for {
		r, response, err := client.Activity.ListStarred(ctx, user, opt)
		if err != nil {
			return nil, err
		}

		repos = append(repos, r...)

		if response.NextPage == 0 {
			break
		}
		opt.Page = response.NextPage
	}

	return repos, nil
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
	GiteaUrl       string `long:"gitea-url" description:"Base URL of Gitea instance" env:"GITEA_URL" required:"true"`
	GiteaPat       string `long:"gitea-pat" description:"Personal Access Token to Gitea" env:"GITEA_PAT" value-name:"PAT" required:"true"`
	StarredSince   date   `long:"starred-since" description:"Only consider repositories starred after this date" env:"STARRED_SINCE" value-name:"YYYY-MM-DD"`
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

	githubTokenSource := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: opts.GithubPat})
	githubHttpClient := oauth2.NewClient(context.Background(), githubTokenSource)
	githubClient := github.NewClient(githubHttpClient)

	if opts.GithubUsername == "" {
		log.Info("Discovering GitHub username")
		u, err := githubGetUsername(context.Background(), githubClient)
		if err != nil {
			log.Fatal(err)
		}
		opts.GithubUsername = u
	}

	log.Infof("Looking for %s' starred repositories", opts.GithubUsername)
	if !opts.StarredSince.Time.IsZero() {
		log.Infof("... on or after %s", opts.StarredSince.Time.Format(time.DateOnly))
	}

	ctx, ctrlCContextClose := signal.NotifyContext(context.Background(), os.Interrupt)

	r, err := githubGetAllStarred(ctx, githubClient, opts.GithubUsername)
	if err != nil {
		log.Fatal(err)
	}

	ctrlCContextClose()

	for _, v := range r {
		t := v.StarredAt.Local()
		if t.After(opts.StarredSince.Time) {
			log.Println(*v.Repository.FullName, v.StarredAt.Local().String())
		}
	}
}
