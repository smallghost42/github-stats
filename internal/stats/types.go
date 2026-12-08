package stats

// Language is one language entry as returned by the GitHub API.
type Language struct {
	Name  string  `json:"name"`
	Size  uint32  `json:"size"`
	Color *string `json:"color"`
}

// Repository is one repository contribution entry.
type Repository struct {
	Name         string     `json:"name"`
	Stars        uint32     `json:"stars"`
	Forks        uint32     `json:"forks"`
	Languages    []Language `json:"languages"`
	LinesChanged uint32     `json:"lines_changed"`
	Views        uint32     `json:"views"`
	Private      bool       `json:"private"`
}

// Statistics is the JSON document produced by --json-output-file and consumed
// by --json-input-file.
type Statistics struct {
	Repositories        []Repository `json:"repositories"`
	User                string       `json:"user"`
	Name                string       `json:"name"`
	Emails              []string     `json:"emails"`
	RepoContributions   uint32       `json:"repo_contributions"`
	IssueContributions  uint32       `json:"issue_contributions"`
	CommitContributions uint32       `json:"commit_contributions"`
	PRContributions     uint32       `json:"pr_contributions"`
	ReviewContributions uint32       `json:"review_contributions"`
	Followers           uint32       `json:"followers"`
}
