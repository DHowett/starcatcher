package main

import (
	"context"

	"github.com/google/go-github/github"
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
