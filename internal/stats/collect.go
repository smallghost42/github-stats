package stats

import (
	"container/heap"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/smallghost42/github-stats/internal/gitcli"
	"github.com/smallghost42/github-stats/internal/httpclient"
)

const basicInfoQuery = `query {
  viewer {
    login
    name
    followers {
      totalCount
    }
    contributionsCollection {
      contributionYears
    }
  }
}`

const yearQuery = `query ($from: DateTime, $to: DateTime) {
  viewer {
    contributionsCollection(from: $from, to: $to) {
      totalRepositoryContributions
      totalIssueContributions
      totalCommitContributions
      totalPullRequestContributions
      totalPullRequestReviewContributions
      commitContributionsByRepository(maxRepositories: 100) {
        repository {
          nameWithOwner
          stargazerCount
          forkCount
          isPrivate
          languages(
              first: 100,
              orderBy: { direction: DESC, field: SIZE }
          ) {
            edges {
              size
              node {
                name
                color
              }
            }
          }
        }
      }
    }
  }
}`

// Collector gathers statistics from the GitHub API.
type Collector struct {
	Client     *httpclient.Client
	Log        *slog.Logger
	MaxRetries uint64

	gitLines func(ctx context.Context, login, token, repo string, emails []string) (uint32, error)

	user   string
	emails []string
}

func NewCollector(client *httpclient.Client, log *slog.Logger, maxRetries uint64) *Collector {
	return &Collector{
		Client:     client,
		Log:        log,
		MaxRetries: maxRetries,
		gitLines:   gitcli.LinesChanged,
	}
}

type basicInfo struct {
	user      string
	name      *string
	followers uint32
	emails    []string
	years     []uint32
}

type repoState struct {
	repositories []Repository
	seen         map[string]bool
}

func (c *Collector) Collect(ctx context.Context) (Statistics, error) {
	info, err := c.basicInfo(ctx)
	if err != nil {
		return Statistics{}, err
	}
	c.user = info.user
	c.emails = info.emails

	name := info.user
	if info.name != nil {
		name = *info.name
	}
	result := Statistics{
		User:      info.user,
		Name:      name,
		Emails:    info.emails,
		Followers: info.followers,
	}
	state := &repoState{
		repositories: make([]Repository, 0),
		seen:         make(map[string]bool),
	}
	for _, year := range info.years {
		if err := c.getReposByYear(ctx, &result, state, int(year), 0, 12); err != nil {
			return result, err
		}
	}

	sort.Slice(state.repositories, func(i, j int) bool {
		a, b := state.repositories[i], state.repositories[j]
		if a.Views == b.Views {
			return uint64(a.Stars)+uint64(a.Forks) > uint64(b.Stars)+uint64(b.Forks)
		}
		return a.Views > b.Views
	})
	result.Repositories = state.repositories

	if err := c.resolveLines(ctx, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *Collector) basicInfo(ctx context.Context) (basicInfo, error) {
	c.Log.Info("Getting contribution years...")
	status, body, err := c.Client.GraphQL(ctx, basicInfoQuery, nil)
	if err != nil {
		return basicInfo{}, err
	}
	if status != 200 {
		c.Log.Error("Failed to get contribution years", "status", status)
		return basicInfo{}, fmt.Errorf("failed to get contribution years (status %d)", status)
	}

	var response struct {
		Data struct {
			Viewer struct {
				Login     string  `json:"login"`
				Name      *string `json:"name"`
				Followers struct {
					TotalCount uint32 `json:"totalCount"`
				} `json:"followers"`
				ContributionsCollection struct {
					ContributionYears []uint32 `json:"contributionYears"`
				} `json:"contributionsCollection"`
			} `json:"viewer"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return basicInfo{}, err
	}
	viewer := response.Data.Viewer

	c.Log.Info("Getting contributor emails...")
	emailStatus, emailBody, err := c.Client.RESTPath(ctx, "/user/emails")
	if err != nil {
		return basicInfo{}, err
	}
	var emails []string
	if emailStatus == 200 {
		var parsed []struct {
			Email string `json:"email"`
		}
		if err := json.Unmarshal(emailBody, &parsed); err != nil {
			return basicInfo{}, err
		}
		for _, entry := range parsed {
			emails = append(emails, entry.Email)
		}
	} else {
		c.Log.Error("Failed to get user emails. Token may be missing `user:email` permission.")
	}
	if len(emails) == 0 {
		emails = []string{fmt.Sprintf("%s@users.noreply.github.com", viewer.Login)}
	}

	return basicInfo{
		user:      viewer.Login,
		name:      viewer.Name,
		followers: viewer.Followers.TotalCount,
		emails:    emails,
		years:     viewer.ContributionsCollection.ContributionYears,
	}, nil
}

func (c *Collector) getReposByYear(ctx context.Context, result *Statistics, state *repoState, year, startMonth, months int) error {
	c.Log.Info("Getting months of data",
		"months", months,
		"start_month", startMonth+1,
		"year", year,
	)

	from := fmt.Sprintf("%d-%02d-01T00:00:00Z", year, startMonth+1)
	toYear := year + (startMonth+months)/12
	toMonth := (startMonth+months)%12 + 1
	to := fmt.Sprintf("%d-%02d-01T00:00:00Z", toYear, toMonth)

	status, body, err := c.Client.GraphQL(ctx, yearQuery, map[string]string{"from": from, "to": to})
	if err != nil {
		return err
	}
	if status != 200 {
		c.Log.Error("Failed to get data", "year", year, "status", status)
		return fmt.Errorf("failed to get data from %d (status %d)", year, status)
	}

	var response struct {
		Data struct {
			Viewer struct {
				ContributionsCollection struct {
					TotalRepositoryContributions        uint32 `json:"totalRepositoryContributions"`
					TotalIssueContributions             uint32 `json:"totalIssueContributions"`
					TotalCommitContributions            uint32 `json:"totalCommitContributions"`
					TotalPullRequestContributions       uint32 `json:"totalPullRequestContributions"`
					TotalPullRequestReviewContributions uint32 `json:"totalPullRequestReviewContributions"`
					CommitContributionsByRepository     []struct {
						Repository struct {
							NameWithOwner  string `json:"nameWithOwner"`
							StargazerCount uint32 `json:"stargazerCount"`
							ForkCount      uint32 `json:"forkCount"`
							IsPrivate      bool   `json:"isPrivate"`
							Languages      *struct {
								Edges *[]struct {
									Size uint32 `json:"size"`
									Node struct {
										Name  string  `json:"name"`
										Color *string `json:"color"`
									} `json:"node"`
								} `json:"edges"`
							} `json:"languages"`
						} `json:"repository"`
					} `json:"commitContributionsByRepository"`
				} `json:"contributionsCollection"`
			} `json:"viewer"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return err
	}
	collection := response.Data.Viewer.ContributionsCollection
	c.Log.Info("Parsed repositories for year",
		"repositories", len(collection.CommitContributionsByRepository),
		"year", year,
	)

	const limit = 100
	if len(collection.CommitContributionsByRepository) >= limit {
		for _, factor := range []int{2, 3} {
			if months%factor == 0 {
				for i := 0; i < factor; i++ {
					if err := c.getReposByYear(ctx, result, state, year, startMonth+(months/factor)*i, months/factor); err != nil {
						return err
					}
				}
				return nil
			}
		}
		c.Log.Warn("More repositories than the API limit returned. Some data may be omitted.",
			"limit", limit,
			"start_month", startMonth+1,
			"year", year,
		)
	}

	result.RepoContributions += collection.TotalRepositoryContributions
	result.IssueContributions += collection.TotalIssueContributions
	result.CommitContributions += collection.TotalCommitContributions
	result.PRContributions += collection.TotalPullRequestContributions
	result.ReviewContributions += collection.TotalPullRequestReviewContributions

	for _, entry := range collection.CommitContributionsByRepository {
		raw := entry.Repository
		if state.seen[raw.NameWithOwner] {
			c.Log.Debug("Skipping repository (seen)", "repo", raw.NameWithOwner)
			continue
		}

		repository := Repository{
			Name:    raw.NameWithOwner,
			Stars:   raw.StargazerCount,
			Forks:   raw.ForkCount,
			Private: raw.IsPrivate,
		}
		if raw.Languages != nil && raw.Languages.Edges != nil {
			edges := *raw.Languages.Edges
			languages := make([]Language, len(edges))
			for i, edge := range edges {
				languages[i] = Language{
					Name:  edge.Node.Name,
					Size:  edge.Size,
					Color: edge.Node.Color,
				}
			}
			repository.Languages = languages
		}

		c.Log.Info("Getting views...", "repo", raw.NameWithOwner)
		viewsStatus, viewsBody, err := c.Client.RESTPath(ctx, fmt.Sprintf("/repos/%s/traffic/views", raw.NameWithOwner))
		if err != nil {
			return err
		}
		if viewsStatus == 200 {
			var views struct {
				Count uint32 `json:"count"`
			}
			if err := json.Unmarshal(viewsBody, &views); err != nil {
				return err
			}
			repository.Views = views.Count
		} else {
			c.Log.Info("Failed to get views", "repo", raw.NameWithOwner, "status", viewsStatus)
		}

		if _, err := c.fillLinesViaAPI(ctx, &repository); err != nil {
			return err
		}

		state.seen[raw.NameWithOwner] = true
		state.repositories = append(state.repositories, repository)
	}
	return nil
}

// fillLinesViaAPI returns the HTTP status; a 200 with an unparsable body is
// treated as an empty result, matching the previous behavior.
func (c *Collector) fillLinesViaAPI(ctx context.Context, repository *Repository) (int, error) {
	status, body, err := c.Client.RESTPath(ctx, fmt.Sprintf("/repos/%s/stats/contributors", repository.Name))
	if err != nil {
		return 0, err
	}
	if status != 200 {
		return status, nil
	}

	repository.LinesChanged = 0
	var authors []struct {
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		Weeks []struct {
			A uint32 `json:"a"`
			D uint32 `json:"d"`
		} `json:"weeks"`
	}
	if err := json.Unmarshal(body, &authors); err != nil {
		c.Log.Info("Skipping lines changed due to invalid response",
			"user", c.user,
			"repo", repository.Name,
		)
		return status, nil
	}
	for _, author := range authors {
		if author.Author.Login != c.user {
			continue
		}
		for _, week := range author.Weeks {
			repository.LinesChanged += week.A
			repository.LinesChanged += week.D
		}
	}
	c.Log.Info("Got lines changed",
		"lines", repository.LinesChanged,
		"user", c.user,
		"repo", repository.Name,
	)
	return status, nil
}

type lineItem struct {
	repository *Repository
	delay      int64
	timestamp  int64
	retries    uint64
}

type lineQueue []*lineItem

func (q lineQueue) Len() int           { return len(q) }
func (q lineQueue) Less(i, j int) bool { return q[i].timestamp < q[j].timestamp }
func (q lineQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *lineQueue) Push(x any)        { *q = append(*q, x.(*lineItem)) }
func (q *lineQueue) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*q = old[:n-1]
	return item
}

func (c *Collector) resolveLines(ctx context.Context, result *Statistics) error {
	queue := make(lineQueue, 0, len(result.Repositories))
	now := time.Now().Unix()
	for i := range result.Repositories {
		repository := &result.Repositories[i]
		if repository.LinesChanged > 0 {
			continue
		}
		queue = append(queue, &lineItem{
			repository: repository,
			timestamp:  now,
		})
	}
	heap.Init(&queue)

	for queue.Len() > 0 {
		item := heap.Pop(&queue).(*lineItem)
		now := time.Now().Unix()
		if item.timestamp > now {
			delay := item.timestamp - now
			c.Log.Debug("Sleeping", "seconds", delay, "waiting_repos", queue.Len()+1)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(delay) * time.Second):
			}
		}

		status, err := c.fillLinesViaAPI(ctx, item.repository)
		if err != nil {
			return err
		}
		switch status {
		case 200:
			// Done.
		case 202, 403, 429:
			item.timestamp = time.Now().Unix() + item.delay
			item.delay = rand.Int64N(5)
			item.retries++
			if item.retries <= c.MaxRetries {
				heap.Push(&queue, item)
				continue
			}
			c.Log.Info("Cloning to get lines changed", "repo", item.repository.Name)
			lines, err := c.gitLines(ctx, c.user, c.Client.Token(), item.repository.Name, c.emails)
			if err == gitcli.ErrNotInstalled {
				lines, err = 0, nil
			}
			if err != nil {
				return err
			}
			item.repository.LinesChanged = lines
			c.Log.Info("Got lines changed",
				"lines", lines,
				"user", c.user,
				"repo", item.repository.Name,
			)
		default:
			c.Log.Info("Failed to get contribution data", "repo", item.repository.Name, "status", status)
			c.Log.Error("Request failed", "status", status)
			return fmt.Errorf("request failed with status %d", status)
		}
	}
	return nil
}
