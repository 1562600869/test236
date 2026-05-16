package repository

import (
	"database/sql"
	"github-contribution-tracker/internal/model"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateProject(p *model.Project) error {
	now := time.Now()
	query := `INSERT INTO projects (name, github_url, description, stars, forks, created_at) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, p.Name, p.GitHubURL, p.Description, p.Stars, p.Forks, model.FormatTime(now))
	if err != nil {
		return err
	}
	p.ID, _ = result.LastInsertId()
	p.CreatedAt = now
	return nil
}

func (r *Repository) GetProjectByID(id int64) (*model.Project, error) {
	query := `SELECT id, name, github_url, description, stars, forks, last_synced_at, created_at FROM projects WHERE id = ?`
	var p model.Project
	var lastSyncedAt, createdAt string
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.GitHubURL, &p.Description, &p.Stars, &p.Forks, &lastSyncedAt, &createdAt)
	if err != nil {
		return nil, err
	}
	p.LastSyncedAt = model.ParseTime(lastSyncedAt)
	p.CreatedAt = model.ParseTime(createdAt)
	return &p, nil
}

func (r *Repository) GetAllProjects() ([]model.Project, error) {
	query := `SELECT id, name, github_url, description, stars, forks, last_synced_at, created_at FROM projects ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []model.Project
	for rows.Next() {
		var p model.Project
		var lastSyncedAt, createdAt string
		err := rows.Scan(&p.ID, &p.Name, &p.GitHubURL, &p.Description, &p.Stars, &p.Forks, &lastSyncedAt, &createdAt)
		if err != nil {
			return nil, err
		}
		p.LastSyncedAt = model.ParseTime(lastSyncedAt)
		p.CreatedAt = model.ParseTime(createdAt)
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *Repository) UpdateProject(p *model.Project) error {
	query := `UPDATE projects SET name = ?, github_url = ?, description = ?, stars = ?, forks = ?, last_synced_at = ? WHERE id = ?`
	_, err := r.db.Exec(query, p.Name, p.GitHubURL, p.Description, p.Stars, p.Forks, model.FormatTime(p.LastSyncedAt), p.ID)
	return err
}

func (r *Repository) UpsertContributor(c *model.Contributor) error {
	query := `INSERT INTO contributors (login, avatar_url, total_commits, total_projects, first_contribution_at, last_contribution_at) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(login) DO UPDATE SET avatar_url = excluded.avatar_url, total_commits = excluded.total_commits, total_projects = excluded.total_projects, first_contribution_at = excluded.first_contribution_at, last_contribution_at = excluded.last_contribution_at`
	result, err := r.db.Exec(query, c.Login, c.AvatarURL, c.TotalCommits, c.TotalProjects, model.FormatTime(c.FirstContributionAt), model.FormatTime(c.LastContributionAt))
	if err != nil {
		return err
	}
	if c.ID == 0 {
		c.ID, _ = result.LastInsertId()
	}
	return nil
}

func (r *Repository) GetContributorByLogin(login string) (*model.Contributor, error) {
	query := `SELECT id, login, avatar_url, total_commits, total_projects, first_contribution_at, last_contribution_at FROM contributors WHERE login = ?`
	var c model.Contributor
	var firstAt, lastAt string
	err := r.db.QueryRow(query, login).Scan(&c.ID, &c.Login, &c.AvatarURL, &c.TotalCommits, &c.TotalProjects, &firstAt, &lastAt)
	if err != nil {
		return nil, err
	}
	c.FirstContributionAt = model.ParseTime(firstAt)
	c.LastContributionAt = model.ParseTime(lastAt)
	return &c, nil
}

func (r *Repository) GetAllContributors() ([]model.Contributor, error) {
	query := `SELECT id, login, avatar_url, total_commits, total_projects, first_contribution_at, last_contribution_at FROM contributors ORDER BY total_commits DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contributors []model.Contributor
	for rows.Next() {
		var c model.Contributor
		var firstAt, lastAt string
		err := rows.Scan(&c.ID, &c.Login, &c.AvatarURL, &c.TotalCommits, &c.TotalProjects, &firstAt, &lastAt)
		if err != nil {
			return nil, err
		}
		c.FirstContributionAt = model.ParseTime(firstAt)
		c.LastContributionAt = model.ParseTime(lastAt)
		contributors = append(contributors, c)
	}
	return contributors, nil
}

func (r *Repository) UpsertContribution(c *model.Contribution) error {
	query := `INSERT INTO contributions (contributor_id, project_id, commits, date) VALUES (?, ?, ?, ?) ON CONFLICT(contributor_id, project_id, date) DO UPDATE SET commits = excluded.commits`
	result, err := r.db.Exec(query, c.ContributorID, c.ProjectID, c.Commits, model.FormatTime(c.Date))
	if err != nil {
		return err
	}
	if c.ID == 0 {
		c.ID, _ = result.LastInsertId()
	}
	return nil
}

func (r *Repository) GetContributionsByContributor(contributorID int64) ([]model.Contribution, error) {
	query := `SELECT id, contributor_id, project_id, commits, date FROM contributions WHERE contributor_id = ? ORDER BY date DESC`
	rows, err := r.db.Query(query, contributorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contributions []model.Contribution
	for rows.Next() {
		var c model.Contribution
		var date string
		err := rows.Scan(&c.ID, &c.ContributorID, &c.ProjectID, &c.Commits, &date)
		if err != nil {
			return nil, err
		}
		c.Date = model.ParseTime(date)
		contributions = append(contributions, c)
	}
	return contributions, nil
}

func (r *Repository) GetLeaderboard(timeRange string) ([]model.Contributor, error) {
	var query string
	now := time.Now()

	switch timeRange {
	case "month":
		startDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		query = `SELECT c.id, c.login, c.avatar_url, SUM(co.commits) as total_commits, COUNT(DISTINCT co.project_id) as total_projects, MIN(co.date) as first_contribution_at, MAX(co.date) as last_contribution_at FROM contributors c JOIN contributions co ON c.id = co.contributor_id WHERE co.date >= ? GROUP BY c.id ORDER BY total_commits DESC`
		rows, err := r.db.Query(query, model.FormatTime(startDate))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanContributorsWithStats(rows)
	case "quarter":
		quarterStart := time.Date(now.Year(), ((now.Month()-1)/3)*3+1, 1, 0, 0, 0, 0, now.Location())
		query = `SELECT c.id, c.login, c.avatar_url, SUM(co.commits) as total_commits, COUNT(DISTINCT co.project_id) as total_projects, MIN(co.date) as first_contribution_at, MAX(co.date) as last_contribution_at FROM contributors c JOIN contributions co ON c.id = co.contributor_id WHERE co.date >= ? GROUP BY c.id ORDER BY total_commits DESC`
		rows, err := r.db.Query(query, model.FormatTime(quarterStart))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanContributorsWithStats(rows)
	case "year":
		yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		query = `SELECT c.id, c.login, c.avatar_url, SUM(co.commits) as total_commits, COUNT(DISTINCT co.project_id) as total_projects, MIN(co.date) as first_contribution_at, MAX(co.date) as last_contribution_at FROM contributors c JOIN contributions co ON c.id = co.contributor_id WHERE co.date >= ? GROUP BY c.id ORDER BY total_commits DESC`
		rows, err := r.db.Query(query, model.FormatTime(yearStart))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanContributorsWithStats(rows)
	default:
		query = `SELECT id, login, avatar_url, total_commits, total_projects, first_contribution_at, last_contribution_at FROM contributors ORDER BY total_commits DESC`
		rows, err := r.db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var contributors []model.Contributor
		for rows.Next() {
			var c model.Contributor
			var firstAt, lastAt string
			err := rows.Scan(&c.ID, &c.Login, &c.AvatarURL, &c.TotalCommits, &c.TotalProjects, &firstAt, &lastAt)
			if err != nil {
				return nil, err
			}
			c.FirstContributionAt = model.ParseTime(firstAt)
			c.LastContributionAt = model.ParseTime(lastAt)
			contributors = append(contributors, c)
		}
		return contributors, nil
	}
}

func scanContributorsWithStats(rows *sql.Rows) ([]model.Contributor, error) {
	var contributors []model.Contributor
	for rows.Next() {
		var c model.Contributor
		var firstAt, lastAt string
		err := rows.Scan(&c.ID, &c.Login, &c.AvatarURL, &c.TotalCommits, &c.TotalProjects, &firstAt, &lastAt)
		if err != nil {
			return nil, err
		}
		c.FirstContributionAt = model.ParseTime(firstAt)
		c.LastContributionAt = model.ParseTime(lastAt)
		contributors = append(contributors, c)
	}
	return contributors, nil
}

func (r *Repository) GetAllAchievements() ([]model.Achievement, error) {
	query := `SELECT id, name, description, icon, condition_type FROM achievements`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var achievements []model.Achievement
	for rows.Next() {
		var a model.Achievement
		err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.Icon, &a.ConditionType)
		if err != nil {
			return nil, err
		}
		achievements = append(achievements, a)
	}
	return achievements, nil
}

func (r *Repository) GetContributorAchievements(contributorID int64) ([]model.Achievement, error) {
	query := `SELECT a.id, a.name, a.description, a.icon, a.condition_type, ca.unlocked_at FROM achievements a JOIN contributor_achievements ca ON a.id = ca.achievement_id WHERE ca.contributor_id = ?`
	rows, err := r.db.Query(query, contributorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var achievements []model.Achievement
	for rows.Next() {
		var a model.Achievement
		var unlockedAt string
		err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.Icon, &a.ConditionType, &unlockedAt)
		if err != nil {
			return nil, err
		}
		a.UnlockedAt = model.ParseTime(unlockedAt)
		achievements = append(achievements, a)
	}
	return achievements, nil
}

func (r *Repository) AddContributorAchievement(contributorID int64, achievementID string) error {
	query := `INSERT OR IGNORE INTO contributor_achievements (contributor_id, achievement_id, unlocked_at) VALUES (?, ?, ?)`
	_, err := r.db.Exec(query, contributorID, achievementID, model.FormatTime(time.Now()))
	return err
}

func (r *Repository) UpsertDependency(d *model.Dependency) error {
	query := `INSERT OR IGNORE INTO dependencies (from_project_id, to_project_id, dependency_type) VALUES (?, ?, ?)`
	result, err := r.db.Exec(query, d.FromProjectID, d.ToProjectID, d.DependencyType)
	if err != nil {
		return err
	}
	if d.ID == 0 {
		d.ID, _ = result.LastInsertId()
	}
	return nil
}

func (r *Repository) GetAllDependencies() ([]model.Dependency, error) {
	query := `SELECT d.id, d.from_project_id, d.to_project_id, d.dependency_type, p1.name, p2.name FROM dependencies d JOIN projects p1 ON d.from_project_id = p1.id JOIN projects p2 ON d.to_project_id = p2.id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dependencies []model.Dependency
	for rows.Next() {
		var d model.Dependency
		err := rows.Scan(&d.ID, &d.FromProjectID, &d.ToProjectID, &d.DependencyType, &d.FromProjectName, &d.ToProjectName)
		if err != nil {
			return nil, err
		}
		dependencies = append(dependencies, d)
	}
	return dependencies, nil
}

func (r *Repository) UpdateContributorStats(contributorID int64) error {
	query := `UPDATE contributors SET total_commits = (SELECT SUM(commits) FROM contributions WHERE contributor_id = ?), total_projects = (SELECT COUNT(DISTINCT project_id) FROM contributions WHERE contributor_id = ?), first_contribution_at = (SELECT MIN(date) FROM contributions WHERE contributor_id = ?), last_contribution_at = (SELECT MAX(date) FROM contributions WHERE contributor_id = ?) WHERE id = ?`
	_, err := r.db.Exec(query, contributorID, contributorID, contributorID, contributorID, contributorID)
	return err
}
