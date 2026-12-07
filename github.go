package main

import (
	"context"
	"time"

	"github.com/google/go-github/github"
	"golang.org/x/oauth2"
)

func newGithubClientWithToken(token string) (*github.Client, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	h := oauth2.NewClient(context.Background(), ts)
	return github.NewClient(h), nil
}

func githubGetUsername(ctx context.Context, client *github.Client) (string, error) {
	u, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return "", err
	}
	return u.GetLogin(), nil
}

func githubGetAllStarred(ctx context.Context, client *github.Client, user string, starredAfterDate time.Time) ([]*github.StarredRepository, error) {
	opt := &github.ActivityListStarredOptions{
		ListOptions: github.ListOptions{PerPage: 20},
		Sort:        "created",
		Direction:   "desc",
	}

	repos := make([]*github.StarredRepository, 0, 16)
	for {
		r, response, err := client.Activity.ListStarred(ctx, user, opt)
		if err != nil {
			return nil, err
		}

		if r[len(r)-1].StarredAt.Time.Before(starredAfterDate) {
			// last repo on this page is out of range, so we're done
			response.NextPage = 0
			last := lowerBoundFunc(r, func(repo *github.StarredRepository) bool {
				// this list is sorted descending, so we need to structure the predicate such that it returnsm true for the first half
				return repo.StarredAt.Time.After(starredAfterDate)
			})
			r = r[:last]
		}

		repos = append(repos, r...)

		if response.NextPage == 0 {
			break
		}
		opt.Page = response.NextPage
	}

	return repos, nil
}
